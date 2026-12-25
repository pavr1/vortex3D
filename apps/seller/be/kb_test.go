package be

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func testData() KBData {
	return KBData{
		Settings: map[string]json.RawMessage{
			"free_shipping_min":      json.RawMessage(`10000`),
			"made_to_order_min_days": json.RawMessage(`4`),
			"whatsapp":               json.RawMessage(`"50688443317"`),
		},
		Tiers:    map[string][]Tier{"llaveros": {{1, 3000}, {2, 2500}, {4, 2000}}},
		LeadDays: map[string]int{"litofanias": 4, "llaveros": 0},
		Prices:   map[string]int{"vtx-02-001": 15900, "vtx-02-002": 17000, "vtx-02-003": 19500, "vtx-02-004": 23500, "vtx-02-005": 22500, "vtx-02-006": 19500},
	}
}

func TestMoney(t *testing.T) {
	for in, want := range map[int]string{0: "₡0", 950: "₡950", 10000: "₡10,000", 1234567: "₡1,234,567"} {
		if got := Money(in); got != want {
			t.Errorf("Money(%d) = %s, want %s", in, got, want)
		}
	}
}

func TestRenderMarkers(t *testing.T) {
	d := testData()
	got, err := RenderMarkers("Envío gratis desde {{free_shipping_min}}. Tel {{contact_phone}}. {{lead_days:litofanias}} días, mínimo {{min_lead_days}}. {{price:vtx-02-001}}. {{tier:llaveros}}", d)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"₡10,000", "8844-3317", "4 días", "mínimo 4", "₡15,900", "1 unidad: ₡3,000; desde 2 unidades: ₡2,500 c/u; desde 4 unidades: ₡2,000 c/u"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "{{") {
		t.Errorf("marker left: %s", got)
	}
	// changing the data changes the text (nothing is hard-coded)
	d.Settings["free_shipping_min"] = json.RawMessage(`12000`)
	got, _ = RenderMarkers("{{free_shipping_min}}", d)
	if got != "₡12,000" {
		t.Errorf("got %s", got)
	}
}

func TestRenderMarkersErrors(t *testing.T) {
	d := testData()
	for _, text := range []string{"{{nope}}", "{{price:vtx-99-999}}", "{{tier:desconocida}}", "{{lead_days:xx}}"} {
		if _, err := RenderMarkers(text, d); err == nil {
			t.Errorf("expected an error for %s", text)
		}
	}
	delete(d.Settings, "free_shipping_min")
	if _, err := RenderMarkers("{{free_shipping_min}}", d); err == nil {
		t.Error("missing setting must fail")
	}
}

func words(n int) string { return strings.TrimSpace(strings.Repeat("palabra ", n)) }

func TestBuildChunksSizes(t *testing.T) {
	doc := "# Título\n\n## Corta uno\n" + words(20) + "\n\n## Corta dos\n" + words(20) +
		"\n\n## Larga\n" + words(150) + "\n\n" + words(150) + "\n\n" + words(150) + "\n"
	cs := BuildChunks("doc", doc)
	if len(cs) < 3 {
		t.Fatalf("expected the long section split, got %d chunks", len(cs))
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if estTokens(c.Content) > chunkMaxTokens+30 { // +title line
			t.Errorf("chunk %q too large: %d tokens", c.Section, estTokens(c.Content))
		}
		if seen[c.Section] {
			t.Errorf("duplicate section %q", c.Section)
		}
		seen[c.Section] = true
		if !strings.HasPrefix(c.Content, "Título - ") {
			t.Errorf("chunk must start with the title: %q", c.Content[:20])
		}
	}
	if !strings.Contains(cs[0].Section, "Corta uno / Corta dos") {
		t.Errorf("short sections should merge, got %q", cs[0].Section)
	}
}

type memKB struct {
	dim    int
	chunks map[string]string // key -> hash
	text   map[string]string
	ups    int
}

func newMemKB() *memKB {
	return &memKB{dim: EmbedDim, chunks: map[string]string{}, text: map[string]string{}}
}
func (m *memKB) KBDim(context.Context) (int, error) { return m.dim, nil }
func (m *memKB) KBHashes(context.Context) (map[string]string, error) {
	out := map[string]string{}
	for k, v := range m.chunks {
		out[k] = v
	}
	return out, nil
}
func (m *memKB) KBUpsert(_ context.Context, c Chunk, h string, v []float32) error {
	m.chunks[ChunkKey(c.SourceKey, c.Section)] = h
	m.text[ChunkKey(c.SourceKey, c.Section)] = c.Content
	m.ups++
	return nil
}
func (m *memKB) KBDelete(_ context.Context, keys []string) error {
	for _, k := range keys {
		delete(m.chunks, k)
	}
	return nil
}

type memSrc struct{ d KBData }

func (s *memSrc) LoadKBData(context.Context) (KBData, error) { return s.d, nil }

func writeDocs(t *testing.T, docs map[string]string) string {
	dir := t.TempDir()
	for n, c := range docs {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSyncKBIdempotentAndIncremental(t *testing.T) {
	dir := writeDocs(t, map[string]string{
		"envios.md":        "# Envíos\n\n## Gratis\nGratis desde {{free_shipping_min}}.\n",
		"pagos.md":         "# Pagos\n\n## SINPE\nSINPE al {{contact_phone}}.\n",
		"system-prompt.md": "Sos un asistente.",
		"_borrador.md":     "# no\n\n## no\nno\n",
	})
	st, src := newMemKB(), &memSrc{testData()}
	rep, err := SyncKB(context.Background(), dir, st, src, HashEmbedder{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Docs != 2 || rep.Added != 2 || st.ups != 2 {
		t.Fatalf("first sync: %+v ups=%d", rep, st.ups)
	}
	// second run: nothing re-embedded
	rep, _ = SyncKB(context.Background(), dir, st, src, HashEmbedder{})
	if rep.Unchanged != 2 || rep.Added+rep.Updated+rep.Deleted != 0 || st.ups != 2 {
		t.Fatalf("second sync must do nothing: %+v ups=%d", rep, st.ups)
	}
	// a price/setting change re-embeds only the chunk that uses it
	src.d.Settings["free_shipping_min"] = json.RawMessage(`15000`)
	rep, _ = SyncKB(context.Background(), dir, st, src, HashEmbedder{})
	if rep.Updated != 1 || rep.Unchanged != 1 || st.ups != 3 {
		t.Fatalf("data change: %+v ups=%d", rep, st.ups)
	}
	if !strings.Contains(st.text[ChunkKey("envios", "Gratis")], "₡15,000") {
		t.Fatalf("new value not stored: %q", st.text[ChunkKey("envios", "Gratis")])
	}
	// removing a document removes its chunks
	os.Remove(filepath.Join(dir, "pagos.md"))
	rep, _ = SyncKB(context.Background(), dir, st, src, HashEmbedder{})
	if rep.Deleted != 1 || len(st.chunks) != 1 {
		t.Fatalf("delete: %+v chunks=%d", rep, len(st.chunks))
	}
}

type otherEmbedder struct{ HashEmbedder }

func (otherEmbedder) Name() string { return "other-v1" }

func TestSyncKBReindexesOnEmbedderChange(t *testing.T) {
	dir := writeDocs(t, map[string]string{"a.md": "# A\n\n## B\ntexto\n"})
	st, src := newMemKB(), &memSrc{testData()}
	SyncKB(context.Background(), dir, st, src, HashEmbedder{})
	rep, err := SyncKB(context.Background(), dir, st, src, otherEmbedder{})
	if err != nil || rep.Updated != 1 {
		t.Fatalf("changing the embedder must re-embed: %+v %v", rep, err)
	}
}

func TestSyncKBDimensionMismatch(t *testing.T) {
	dir := writeDocs(t, map[string]string{"a.md": "# A\n\n## B\ntexto\n"})
	st := newMemKB()
	st.dim = 1536
	if _, err := SyncKB(context.Background(), dir, st, &memSrc{testData()}, HashEmbedder{}); err == nil {
		t.Fatal("a dimension mismatch must fail with a clear message")
	}
}

func TestSyncKBBadMarkerStops(t *testing.T) {
	dir := writeDocs(t, map[string]string{"a.md": "# A\n\n## B\n{{price:vtx-00-000}}\n"})
	st := newMemKB()
	if _, err := SyncKB(context.Background(), dir, st, &memSrc{testData()}, HashEmbedder{}); err == nil || st.ups != 0 {
		t.Fatalf("a bad marker must stop the sync before writing: %v ups=%d", err, st.ups)
	}
}

// The real documents must render with the test data, leave no marker, and contain only customer-safe text.
func TestRealKBDocuments(t *testing.T) {
	dir := filepath.Join("..", "kb")
	files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	if len(files) < 5 {
		t.Fatalf("expected the kb documents in %s", dir)
	}
	forbidden := regexp.MustCompile(`(?i)tarjeta|pasarela|cr[eé]dito|d[eé]bito|stripe|onvo|tilopay|pavra|margen|costos? de (producci|impresi|material)|\.stl|source_path|supuesto|ganancia`)
	money := regexp.MustCompile(`₡|\d{4,}`)
	for _, f := range files {
		base := filepath.Base(f)
		raw, _ := os.ReadFile(f)
		text := string(raw)
		if base == "system-prompt.md" {
			if strings.Contains(text, "{{") {
				t.Errorf("system prompt must not have markers")
			}
			if _, err := LoadSystemPrompt(dir); err != nil {
				t.Error(err)
			}
			continue
		}
		if m := forbidden.FindString(text); m != "" {
			t.Errorf("%s contains forbidden text %q", base, m)
		}
		// no hand-written amounts: every money figure must come from a marker
		if m := money.FindString(text); m != "" {
			t.Errorf("%s has a hand-written figure %q: use a {{marker}}", base, m)
		}
		out, err := RenderMarkers(text, testData())
		if err != nil {
			t.Errorf("%s: %v", base, err)
		}
		if strings.Contains(out, "{{") {
			t.Errorf("%s: marker left", base)
		}
		for _, c := range BuildChunks(strings.TrimSuffix(base, ".md"), out) {
			if estTokens(c.Content) > chunkMaxTokens+40 {
				t.Errorf("%s / %s: %d tokens", base, c.Section, estTokens(c.Content))
			}
		}
	}
}

func TestSystemPromptRules(t *testing.T) {
	p, err := LoadSystemPrompt(filepath.Join("..", "kb"))
	if err != nil {
		t.Fatal(err)
	}
	low := strings.ToLower(p)
	for _, must := range []string{"asistente de ia", "voseo", "quote", "sinpe", "descuentos", "escalate"} {
		if !strings.Contains(low, must) {
			t.Errorf("system prompt should mention %q", must)
		}
	}
	for _, bad := range []string{"tarjeta", "pasarela", "próximamente"} {
		if strings.Contains(low, bad) {
			t.Errorf("system prompt must not mention %q", bad)
		}
	}
}
