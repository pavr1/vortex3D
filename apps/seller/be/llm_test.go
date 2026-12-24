package be

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAnthropicClientRequestAndResponse(t *testing.T) {
	var got map[string]any
	var hdr http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr = r.Header.Clone()
		if r.URL.Path != "/v1/messages" || r.Method != "POST" {
			t.Errorf("bad route %s %s", r.Method, r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &got)
		io.WriteString(w, `{"content":[{"type":"thinking","thinking":"x","signature":"sig"},{"type":"tool_use","id":"toolu_1","name":"quote","input":{"items":[]}}],"stop_reason":"tool_use","usage":{"input_tokens":11,"output_tokens":7}}`)
	}))
	defer srv.Close()
	c := NewAnthropicClient("test-key-not-real")
	c.BaseURL = srv.URL
	tools := []ToolDef{{Name: "quote", Description: "d", InputSchema: obj(map[string]any{})}}
	resp, err := c.Complete(context.Background(), LLMRequest{Model: "claude-haiku-5-5", System: "sys", MaxTokens: 400, Tools: tools,
		Messages: []Message{{Role: "user", Content: []Block{{Type: "text", Text: "hola"}}}}, NoMoreTools: true})
	if err != nil {
		t.Fatal(err)
	}
	if hdr.Get("x-api-key") != "test-key-not-real" || hdr.Get("anthropic-version") != "2026-10-21" || hdr.Get("content-type") != "application/json" {
		t.Fatalf("headers: %v", hdr)
	}
	if got["model"] != "claude-haiku-5-5" || got["max_tokens"].(float64) != 400 {
		t.Fatalf("body: %v", got)
	}
	if _, bad := got["temperature"]; bad {
		t.Fatal("sampling parameters are not allowed on this API version")
	}
	if got["tool_choice"].(map[string]any)["type"] != "none" || got["thinking"].(map[string]any)["type"] != "disabled" {
		t.Fatalf("tool_choice/thinking: %v", got)
	}
	sys := got["system"].([]any)[0].(map[string]any)
	if sys["text"] != "sys" || sys["cache_control"] == nil {
		t.Fatalf("system block: %v", sys)
	}
	if resp.StopReason != "tool_use" || resp.Usage.InputTokens != 11 || resp.Usage.OutputTokens != 7 {
		t.Fatalf("resp: %+v", resp)
	}
	// unknown blocks (thinking) survive a round trip unchanged
	back, _ := json.Marshal(resp.Content[0])
	if !strings.Contains(string(back), `"signature":"sig"`) {
		t.Fatalf("raw block lost: %s", back)
	}
	// a tool_result we build is shaped as the docs require
	tr, _ := json.Marshal(Block{Type: "tool_result", ToolUseID: "toolu_1", Content: "{}", IsError: true})
	if string(tr) != `{"type":"tool_result","tool_use_id":"toolu_1","content":"{}","is_error":true}` {
		t.Fatalf("tool_result: %s", tr)
	}
}

func TestAnthropicClientRetriesOnce(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) == 1 {
			w.WriteHeader(529)
			io.WriteString(w, `{"error":{"message":"overloaded"}}`)
			return
		}
		io.WriteString(w, `{"content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{}}`)
	}))
	defer srv.Close()
	c := NewAnthropicClient("k")
	c.BaseURL = srv.URL
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := c.Complete(ctx, LLMRequest{Model: "m", MaxTokens: 10}); err != nil || n != 2 {
		t.Fatalf("retry: err=%v calls=%d", err, n)
	}
}

func TestAnthropicClientErrorsHideRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		io.WriteString(w, `{"error":{"message":"bad request"}}`)
	}))
	defer srv.Close()
	c := NewAnthropicClient("k")
	c.BaseURL = srv.URL
	_, err := c.Complete(context.Background(), LLMRequest{Model: "m", MaxTokens: 10,
		Messages: []Message{{Role: "user", Content: []Block{{Type: "text", Text: "secreto del cliente"}}}}})
	ae, ok := err.(*APIError)
	if !ok || ae.Status != 400 || strings.Contains(err.Error(), "secreto") {
		t.Fatalf("%v", err)
	}
}

func TestNoAPIKey(t *testing.T) {
	if _, err := NewAnthropicClient("").Complete(context.Background(), LLMRequest{}); err != ErrNoAPIKey {
		t.Fatalf("got %v", err)
	}
}
