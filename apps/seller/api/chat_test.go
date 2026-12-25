package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"vortex3d/seller/be"
)

type fakeBot struct {
	calls int32
	err   error
}

func (f *fakeBot) Chat(_ context.Context, sid, msg string) (be.Reply, error) {
	atomic.AddInt32(&f.calls, 1)
	if f.err != nil {
		return be.Reply{}, f.err
	}
	return be.Reply{Text: "hola " + msg, Cards: []be.Card{}, TurnsLeft: 19}, nil
}

const testKey = "clave-de-prueba-123456"

func postChat(h http.Handler, ip, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/api/v1/chat", strings.NewReader(body))
	r.Header.Set(clientHeader, testKey)
	r.Header.Set("X-Forwarded-For", ip)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestChatWithoutKeyIs503(t *testing.T) {
	h := newRouter(nil, testKey, nil, nil) // no withChat: ANTHROPIC_API_KEY missing
	w := postChat(h, "203.0.113.1", `{"session_id":"sess-abcdef12","message":"hola"}`)
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "8844-3317") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestChatNeedsClientKey(t *testing.T) {
	h := newRouter(nil, testKey, nil, nil, withChat(&fakeBot{}))
	r := httptest.NewRequest("POST", "/api/v1/chat", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("chat must be behind the UI key: %d", w.Code)
	}
}

func TestChatOK(t *testing.T) {
	bot := &fakeBot{}
	h := newRouter(nil, testKey, nil, nil, withChat(bot))
	w := postChat(h, "203.0.113.2", `{"session_id":"sess-abcdef12","message":"mundo"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"reply":"hola mundo"`) || !strings.Contains(w.Body.String(), `"turns_left":19`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if postChat(h, "203.0.113.2", `not json`).Code != http.StatusBadRequest {
		t.Fatal("bad json must be 400")
	}
	big := `{"session_id":"sess-abcdef12","message":"` + strings.Repeat("a", 5000) + `"}`
	if postChat(h, "203.0.113.2", big).Code != http.StatusBadRequest {
		t.Fatal("an oversized body must be rejected")
	}
}

func TestChatErrorMapping(t *testing.T) {
	cases := map[error]int{
		be.ErrBadSession: 400, be.ErrBadMessage: 400, be.ErrTurnLimit: 429, be.ErrBusy: 429,
		be.ErrBudget: 503, be.ErrNoAPIKey: 503, errors.New("boom"): 502, &be.APIError{Status: 500}: 502,
	}
	for err, want := range cases {
		h := newRouter(nil, testKey, nil, nil, withChat(&fakeBot{err: err}))
		w := postChat(h, "203.0.113.3", `{"session_id":"sess-abcdef12","message":"x"}`)
		if w.Code != want {
			t.Errorf("%v: %d, want %d", err, w.Code, want)
		}
		if strings.Contains(w.Body.String(), "boom") {
			t.Errorf("internal errors must not leak: %s", w.Body)
		}
	}
}

func TestChatRateLimits(t *testing.T) {
	bot := &fakeBot{}
	h := newRouter(nil, testKey, nil, nil, withChat(bot))
	// per session: 12 in 10 minutes
	for i := 0; i < 12; i++ {
		if w := postChat(h, "198.51.100."+string(rune('1'+i%9)), `{"session_id":"sess-burst-001","message":"x"}`); w.Code != 200 {
			t.Fatalf("message %d: %d", i, w.Code)
		}
	}
	if w := postChat(h, "198.51.100.9", `{"session_id":"sess-burst-001","message":"x"}`); w.Code != http.StatusTooManyRequests {
		t.Fatalf("session limit: %d", w.Code)
	}
	// per IP: 40 per hour, whatever the session
	h2 := newRouter(nil, testKey, nil, nil, withChat(bot))
	for i := 0; i < 40; i++ {
		body := `{"session_id":"sess-` + strings.Repeat(string(rune('a'+i%26)), 4) + string(rune('0'+i/26)) + `-xyz","message":"x"}`
		if w := postChat(h2, "192.0.2.50", body); w.Code != 200 {
			t.Fatalf("ip message %d: %d", i, w.Code)
		}
	}
	if w := postChat(h2, "192.0.2.50", `{"session_id":"sess-other-0001","message":"x"}`); w.Code != http.StatusTooManyRequests {
		t.Fatalf("ip limit: %d", w.Code)
	}
	if w := postChat(h2, "192.0.2.51", `{"session_id":"sess-other-0002","message":"x"}`); w.Code != 200 {
		t.Fatalf("another IP must not be blocked: %d", w.Code)
	}
}
