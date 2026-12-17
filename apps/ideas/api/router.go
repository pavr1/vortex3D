package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"vortex3d/ideas/be"
)

// Cabecera que solo manda el UI (nginx la agrega al reenviar /api). Sin ella, o con otra clave,
// la API responde 403. Si llega una cabecera Origin, además debe estar en ALLOWED_ORIGINS.
const clientHeader = "X-Vortex-Client"

// ideaStore es lo que la API necesita de la capa be (se reemplaza por uno falso en las pruebas).
type ideaStore interface {
	Ping(ctx context.Context) error
	List(ctx context.Context, status string) ([]be.Idea, error)
	Create(ctx context.Context, text string) (be.Idea, error)
	Update(ctx context.Context, id int64, text, status *string) (be.Idea, error)
	Delete(ctx context.Context, id int64) error
}

type api struct{ store ideaStore }

func newRouter(store ideaStore, key string, origins []string) http.Handler {
	a := &api{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := store.Ping(r.Context()); err != nil {
			http.Error(w, "db", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /api/admin/ideas", a.list)
	mux.HandleFunc("POST /api/admin/ideas", a.create)
	mux.HandleFunc("PATCH /api/admin/ideas/{id}", a.update)
	mux.HandleFunc("DELETE /api/admin/ideas/{id}", a.remove)
	return chain(mux, recoverer, logger, security, guard(key, origins))
}

func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for _, m := range mws {
		h = m(h)
	}
	return h
}

// guard exige la clave del UI en todo /api/ y valida Origin si viene.
func guard(key string, origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				got := r.Header.Get(clientHeader)
				if subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
					writeErr(w, http.StatusForbidden, "acceso no permitido")
					return
				}
				if o := r.Header.Get("Origin"); o != "" && len(origins) > 0 && !originOK(o, origins) {
					writeErr(w, http.StatusForbidden, "origen no permitido")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func originOK(o string, allowed []string) bool {
	u, err := url.Parse(o)
	if err != nil {
		return false
	}
	for _, a := range allowed {
		if strings.EqualFold(o, a) || strings.EqualFold(u.Host, a) {
			return true
		}
	}
	return false
}

func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", "default-src 'none'")
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(c int) { s.code = c; s.ResponseWriter.WriteHeader(c) }

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: 200}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.code, time.Since(t).Round(time.Millisecond))
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic: %v", v)
				writeErr(w, http.StatusInternalServerError, "error interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func fail(w http.ResponseWriter, err error) {
	var ie *be.InvalidError
	switch {
	case errors.Is(err, be.ErrNotFound):
		writeErr(w, http.StatusNotFound, "no encontrado")
	case errors.As(err, &ie):
		writeErr(w, http.StatusUnprocessableEntity, ie.Msg)
	default:
		log.Printf("error: %v", err)
		writeErr(w, http.StatusInternalServerError, "error interno")
	}
}

// decode lee el cuerpo JSON rechazando campos desconocidos.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "JSON inválido")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeErr(w, http.StatusBadRequest, "id inválido")
		return 0, false
	}
	return id, true
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.List(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		fail(w, err)
		return
	}
	if items == nil {
		items = []be.Idea{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text string `json:"text"`
	}
	if !decode(w, r, &in) {
		return
	}
	it, err := a.store.Create(r.Context(), in.Text)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, it)
}

func (a *api) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Text   *string `json:"text"`
		Status *string `json:"status"`
	}
	if !decode(w, r, &in) {
		return
	}
	it, err := a.store.Update(r.Context(), id, in.Text, in.Status)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (a *api) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := a.store.Delete(r.Context(), id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
