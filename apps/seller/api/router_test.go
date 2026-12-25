package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
