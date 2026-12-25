package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// La protección debe responder 403 antes de tocar la base de datos.
func TestGuard(t *testing.T) {
	h := newRouter(nil, "clave-de-prueba-123456", []string{"vortex.local"}, nil)
	call := func(path, key, origin string) int {
		r := httptest.NewRequest("GET", path, nil)
		if key != "" {
			r.Header.Set(clientHeader, key)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := call("/api/v1/products", "", ""); c != http.StatusForbidden {
		t.Fatalf("sin cabecera: %d", c)
	}
	if c := call("/api/v1/products", "otra-clave-xxxxxxxx", ""); c != http.StatusForbidden {
		t.Fatalf("clave mala: %d", c)
	}
	if c := call("/api/v1/products", "clave-de-prueba-123456", "https://malo.example"); c != http.StatusForbidden {
		t.Fatalf("origen malo: %d", c)
	}
}

func TestLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.allow("a") || !l.allow("a") || l.allow("a") {
		t.Fatal("expected 2 allowed then blocked")
	}
	if !l.allow("b") {
		t.Fatal("other key must be independent")
	}
	now = now.Add(61 * time.Second)
	if !l.allow("a") {
		t.Fatal("window should have expired")
	}
}

// The honeypot and the rate limit answer before touching the database (store is nil here).
func TestOrdersHoneypotAndRateLimit(t *testing.T) {
	h := newRouter(nil, "clave-de-prueba-123456", nil, nil)
	post := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/v1/orders", strings.NewReader(body))
		r.Header.Set(clientHeader, "clave-de-prueba-123456")
		r.Header.Set("X-Forwarded-For", "203.0.113.9")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := post(`{"website":"http://spam"}`); w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), "VX-000000-000") {
		t.Fatalf("honeypot: %d %s", w.Code, w.Body)
	}
	if w := post(`not json`); w.Code != http.StatusBadRequest {
		t.Fatalf("bad json: %d", w.Code)
	}
	for i := 0; i < 3; i++ {
		post(`{"website":"x"}`)
	}
	if w := post(`{"website":"x"}`); w.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limit: %d", w.Code)
	}
	// no public GET of orders
	r := httptest.NewRequest("GET", "/api/v1/orders", nil)
	r.Header.Set(clientHeader, "clave-de-prueba-123456")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed && w.Code != http.StatusNotFound {
		t.Fatalf("GET orders must not exist: %d", w.Code)
	}
}
