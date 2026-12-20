package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	StorageDir    string
	AdminUser     string
	AdminPassword string
	MaxFileBytes  int64
	CookieSecure  bool
}

type App struct {
	pool    *pgxpool.Pool
	store   storage
	cfg     Config
	limiter loginLimiter
	applyMu sync.Mutex
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any, max int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, max)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeErr(w, 413, "request is too large")
		} else {
			writeErr(w, 400, "invalid JSON")
		}
		return false
	}
	return true
}

func (a *App) router() http.Handler {
	mux := http.NewServeMux()
	adm := a.requireAdmin

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := a.pool.Ping(r.Context()); err != nil {
			http.Error(w, "db", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	// public
	mux.HandleFunc("GET /api/catalog", a.catalog)
	mux.HandleFunc("GET /api/catalog/models/{id}", a.catalogModel)

	// auth
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("POST /api/auth/logout", a.logout)
	mux.HandleFunc("GET /api/auth/me", a.me)

	// admin: sync
	mux.HandleFunc("POST /api/sync/plan", adm(a.planHandler))
	mux.HandleFunc("PUT /api/sync/blobs/{sha256}", adm(a.putBlob))
	mux.HandleFunc("POST /api/sync/apply", adm(a.applyHandler))
	mux.HandleFunc("POST /api/admin/sources/read", adm(a.readSourceHandler))

	// admin: data
	mux.HandleFunc("GET /api/admin/tree", adm(a.tree))
	mux.HandleFunc("PATCH /api/admin/categories/{id}", adm(a.patchEnabled("category")))
	mux.HandleFunc("PATCH /api/admin/models/{id}", adm(a.patchEnabled("model")))
	mux.HandleFunc("GET /api/admin/licenses", adm(a.listLicenses))
	mux.HandleFunc("POST /api/admin/licenses", adm(a.createLicense))
	mux.HandleFunc("PUT /api/admin/licenses/{code}", adm(a.updateLicense))
	mux.HandleFunc("GET /api/admin/settings", adm(a.getSettings))
	mux.HandleFunc("PUT /api/admin/settings", adm(a.putSettings))
	mux.HandleFunc("GET /api/files/stl/{modelId}", adm(a.downloadSTL))

	return chain(mux, recoverer, logger, security, csrf)
}

func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- { // first listed = outermost
		h = mws[i](h)
	}
	return h
}

// csrf: besides the SameSite=Strict cookie, every state-changing request must carry a custom header,
// which a cross-site form or image request cannot add.
func csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if r.Header.Get("X-Requested-With") != "vortex" {
				writeErr(w, 403, "missing X-Requested-With header")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic: %v", v)
				writeErr(w, 500, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(t).Round(time.Millisecond))
	})
}
