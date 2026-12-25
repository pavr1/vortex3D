package be

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if err := RegisterDefaultTools(r, newFakeBackend(), "8844-3317"); err != nil {
		t.Fatal(err)
	}
	want := []string{"escalate", "get_model", "list_categories", "quote", "search_models", "search_policies"}
	if got := strings.Join(r.ToolNames(), ","); got != strings.Join(want, ",") {
		t.Fatalf("tools: %s", got)
	}
	if err := r.Register(Tool{Name: "quote", Description: "x", Schema: obj(nil), Run: nil}); err == nil {
		t.Fatal("duplicate or incomplete tool must fail")
	}
	// a new tool is one Register call (this is how phase 2 adds create_order)
	ok := Tool{Name: "order_status", Description: "d", Schema: obj(map[string]any{}), Run: func(context.Context, json.RawMessage) (ToolResult, error) { return ToolResult{}, nil }}
	if err := r.Register(ok); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Tool{Name: "Bad Name", Description: "d", Schema: obj(nil), Run: ok.Run}); err == nil {
		t.Fatal("bad names must fail")
	}
	for _, d := range r.Defs() {
		if d.InputSchema["type"] != "object" {
			t.Fatalf("%s: schema must be an object", d.Name)
		}
		if _, err := json.Marshal(d); err != nil {
			t.Fatal(err)
		}
	}
}

func run(t *testing.T, name, input string) (ToolResult, error) {
	t.Helper()
	r := NewRegistry()
	RegisterDefaultTools(r, newFakeBackend(), "8844-3317")
	tool, _ := r.Get(name)
	return tool.Run(context.Background(), json.RawMessage(input))
}

func TestToolValidation(t *testing.T) {
	bad := map[string][]string{
		"search_models":   {`{}`, `{"text":""}`, `{"text":"x","category":"../x"}`, `{"text":"x","extra":1}`, `not json`},
		"get_model":       {`{}`, `{"code":"1; DROP"}`, `{"code":"vtx-1-1"}`},
		"quote":           {`{}`, `{"items":[]}`, `{"items":[{"code":"vtx-01-001","qty":0}]}`, `{"items":[{"code":"vtx-01-001","qty":100}]}`},
		"search_policies": {`{}`, `{"topic":"   "}`},
		"escalate":        {`{}`, `{"reason":""}`},
		"list_categories": {`{"x":1}`},
	}
	for name, inputs := range bad {
		for _, in := range inputs {
			if _, err := run(t, name, in); err == nil {
				t.Errorf("%s(%s) should fail", name, in)
			}
		}
	}
	var many []string
	for i := 0; i < maxQuoteLines+1; i++ {
		many = append(many, `{"code":"vtx-01-005","qty":1}`)
	}
	if _, err := run(t, "quote", `{"items":[`+strings.Join(many, ",")+`]}`); err == nil {
		t.Error("too many quote lines must fail")
	}
}

func TestSearchLimitClamped(t *testing.T) {
	b := &limitBackend{fakeBackend: newFakeBackend()}
	r := NewRegistry()
	RegisterDefaultTools(r, b, "x")
	tool, _ := r.Get("search_models")
	for in, want := range map[string]int{`{"text":"a","limit":50}`: 8, `{"text":"a"}`: 5, `{"text":"a","limit":3}`: 3} {
		tool.Run(context.Background(), json.RawMessage(in))
		if b.limit != want {
			t.Errorf("%s: limit %d, want %d", in, b.limit, want)
		}
	}
}

type limitBackend struct {
	*fakeBackend
	limit int
}

func (l *limitBackend) SearchModels(ctx context.Context, t, c string, n int) ([]ChatModel, error) {
	l.limit = n
	return nil, nil
}

func TestEscalateGivesContact(t *testing.T) {
	res, err := run(t, "escalate", `{"reason":"quiere descuento"}`)
	if err != nil || !res.Escalate || !strings.Contains(WrapToolData(res.Data), "8844-3317") {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestWrapToolDataTruncatesSafely(t *testing.T) {
	s := WrapToolData(map[string]string{"x": strings.Repeat("ñ", 10000)})
	var v map[string]any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("truncated wrapper must be valid JSON: %v", err)
	}
	if len(s) > toolResultBytes+100 {
		t.Fatalf("too long: %d", len(s))
	}
}

func TestRerankPolicies(t *testing.T) {
	hits := []PolicyHit{
		{Content: "Envíos por Correos de Costa Rica", Score: 0.20},
		{Content: "Cómo se paga por SINPE Móvil", Score: 0.18},
		{Content: "Tamaños de llaveros", Score: 0.01},
	}
	out := RerankPolicies("¿cómo se paga?", hits, 2)
	if len(out) == 0 || !strings.Contains(out[0].Content, "paga") {
		t.Fatalf("exact words must win: %+v", out)
	}
	for _, h := range out {
		if h.Score < 0.12 {
			t.Fatalf("weak hits must be dropped: %+v", h)
		}
	}
}
