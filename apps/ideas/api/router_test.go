package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vortex3d/ideas/be"
)

const testKey = "clave-de-prueba-0123456789"

// fakeStore guarda las ideas en memoria y aplica las mismas validaciones que be.Store.
type fakeStore struct {
	items  []be.Idea
	nextID int64
}

func (f *fakeStore) Ping(context.Context) error { return nil }

func (f *fakeStore) List(_ context.Context, status string) ([]be.Idea, error) {
	if status != "" && !be.ValidStatus(status) {
		return nil, &be.InvalidError{Msg: "Estado inválido."}
	}
	var out []be.Idea
	for _, it := range f.items {
		if status == "" || it.Status == status {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeStore) Create(_ context.Context, text string) (be.Idea, error) {
	text, err := be.CleanText(text)
	if err != nil {
		return be.Idea{}, err
	}
	f.nextID++
	now := time.Now().UTC()
	it := be.Idea{ID: f.nextID, Text: text, Status: be.StatusPending, CreatedAt: now, UpdatedAt: now}
	f.items = append(f.items, it)
	return it, nil
}

func (f *fakeStore) Update(_ context.Context, id int64, text, status *string) (be.Idea, error) {
	if text == nil && status == nil {
		return be.Idea{}, &be.InvalidError{Msg: "No hay nada que cambiar."}
	}
	for i := range f.items {
		if f.items[i].ID != id {
			continue
		}
		if text != nil {
			t, err := be.CleanText(*text)
			if err != nil {
				return be.Idea{}, err
			}
			f.items[i].Text = t
		}
		if status != nil {
			if !be.ValidStatus(*status) {
				return be.Idea{}, &be.InvalidError{Msg: "Estado inválido."}
			}
			f.items[i].Status = *status
		}
		return f.items[i], nil
	}
	return be.Idea{}, be.ErrNotFound
}

func (f *fakeStore) Delete(_ context.Context, id int64) error {
	for i := range f.items {
		if f.items[i].ID == id {
			f.items = append(f.items[:i], f.items[i+1:]...)
			return nil
		}
	}
	return be.ErrNotFound
}

func call(t *testing.T, h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(clientHeader, testKey)
	for k, v := range hdr {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func newTestRouter() (http.Handler, *fakeStore) {
	fs := &fakeStore{}
	return newRouter(fs, testKey, []string{"localhost:8081"}), fs
}

func TestGuard(t *testing.T) {
	h, _ := newTestRouter()
	if rec := call(t, h, "GET", "/api/admin/ideas", "", map[string]string{clientHeader: ""}); rec.Code != 403 {
		t.Errorf("sin clave debe ser 403, got %d", rec.Code)
	}
	if rec := call(t, h, "GET", "/api/admin/ideas", "", map[string]string{clientHeader: "otra-clave-0123456789"}); rec.Code != 403 {
		t.Errorf("clave incorrecta debe ser 403, got %d", rec.Code)
	}
	if rec := call(t, h, "GET", "/api/admin/ideas", "", map[string]string{"Origin": "https://malo.example"}); rec.Code != 403 {
		t.Errorf("origen no permitido debe ser 403, got %d", rec.Code)
	}
	if rec := call(t, h, "GET", "/api/admin/ideas", "", map[string]string{"Origin": "http://localhost:8081"}); rec.Code != 200 {
		t.Errorf("origen permitido debe ser 200, got %d", rec.Code)
	}
	// /healthz no necesita clave
	if rec := call(t, h, "GET", "/healthz", "", map[string]string{clientHeader: ""}); rec.Code != 200 {
		t.Errorf("healthz debe ser 200, got %d", rec.Code)
	}
}

func TestListEmptyIsArray(t *testing.T) {
	h, _ := newTestRouter()
	rec := call(t, h, "GET", "/api/admin/ideas", "", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Fatalf("lista vacía debe ser items:[] — %d %s", rec.Code, rec.Body.String())
	}
}

func TestCRUD(t *testing.T) {
	h, _ := newTestRouter()

	rec := call(t, h, "POST", "/api/admin/ideas", `{"text":"  mi idea "}`, nil)
	if rec.Code != 201 {
		t.Fatalf("crear: %d %s", rec.Code, rec.Body)
	}
	var it be.Idea
	json.Unmarshal(rec.Body.Bytes(), &it)
	if it.ID != 1 || it.Text != "mi idea" || it.Status != "pending" {
		t.Fatalf("idea creada mal: %+v", it)
	}

	rec = call(t, h, "PATCH", "/api/admin/ideas/1", `{"status":"implemented"}`, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"implemented"`) {
		t.Fatalf("cambiar estado: %d %s", rec.Code, rec.Body)
	}
	rec = call(t, h, "GET", "/api/admin/ideas?status=implemented", "", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"mi idea"`) {
		t.Fatalf("listar con filtro: %d %s", rec.Code, rec.Body)
	}
	rec = call(t, h, "GET", "/api/admin/ideas?status=cancelled", "", nil)
	if !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Fatalf("filtro cancelled debe estar vacío: %s", rec.Body)
	}

	if rec = call(t, h, "DELETE", "/api/admin/ideas/1", "", nil); rec.Code != 204 {
		t.Fatalf("borrar: %d", rec.Code)
	}
	if rec = call(t, h, "DELETE", "/api/admin/ideas/1", "", nil); rec.Code != 404 {
		t.Fatalf("borrar de nuevo debe ser 404, got %d", rec.Code)
	}
}

func TestErrors(t *testing.T) {
	h, _ := newTestRouter()
	call(t, h, "POST", "/api/admin/ideas", `{"text":"x"}`, nil)

	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"texto vacío", "POST", "/api/admin/ideas", `{"text":"   "}`, 422},
		{"texto muy largo", "POST", "/api/admin/ideas", `{"text":"` + strings.Repeat("a", be.MaxTextLen+1) + `"}`, 422},
		{"json roto", "POST", "/api/admin/ideas", `{"text":`, 400},
		{"campo desconocido", "POST", "/api/admin/ideas", `{"text":"x","admin":true}`, 400},
		{"estado inválido", "PATCH", "/api/admin/ideas/1", `{"status":"hecha"}`, 422},
		{"patch sin cambios", "PATCH", "/api/admin/ideas/1", `{}`, 422},
		{"patch id inexistente", "PATCH", "/api/admin/ideas/99", `{"status":"cancelled"}`, 404},
		{"id no numérico", "PATCH", "/api/admin/ideas/abc", `{"status":"cancelled"}`, 400},
		{"id cero", "DELETE", "/api/admin/ideas/0", "", 400},
		{"filtro inválido", "GET", "/api/admin/ideas?status=nope", "", 422},
		{"método no permitido", "PUT", "/api/admin/ideas/1", `{}`, 405},
		{"cuerpo gigante", "POST", "/api/admin/ideas", `{"text":"` + strings.Repeat("a", 70<<10) + `"}`, 400},
	}
	for _, c := range cases {
		if rec := call(t, h, c.method, c.path, c.body, nil); rec.Code != c.want {
			t.Errorf("%s: esperaba %d, got %d (%s)", c.name, c.want, rec.Code, strings.TrimSpace(rec.Body.String()))
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	h, _ := newTestRouter()
	rec := call(t, h, "GET", "/api/admin/ideas", "", nil)
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("faltan cabeceras de seguridad: %v", rec.Header())
	}
}
