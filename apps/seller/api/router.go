package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"vortex3d/seller/be"
)

// Cabecera que solo manda el UI (nginx la agrega al reenviar /api). Sin ella, o con otra clave,
// la API responde 403. Si llega una cabecera Origin, además debe estar en ALLOWED_ORIGINS.
const clientHeader = "X-Vortex-Client"

type api struct {
	store       *be.Store
	media       *be.MediaCache
	orderLimit  *limiter // per client IP
	orderGlobal *limiter // whole shop, caps a distributed flood
	chat        chatBot  // nil when ANTHROPIC_API_KEY is not set: /chat answers 503
	chatLimits  chatLimits
	ordersDir   string   // donde se guardan los diseños de litofanía de cada pedido ("" = desactivado)
	adminToken  string   // clave de la página de administración ("" = desactivada)
	uploadLimit *limiter // subidas de diseños, por IP
	adminLimit  *limiter // intentos de administración, por IP
}

// routerOption customizes newRouter (the chat agent is optional).
type routerOption func(*api)

func withChat(c chatBot) routerOption { return func(a *api) { a.chat = c } }

// withDesigns activa la subida de diseños de litofanía (dir) y la administración (token).
func withDesigns(dir, token string) routerOption {
	return func(a *api) { a.ordersDir, a.adminToken = dir, token }
}

func newRouter(store *be.Store, key string, origins []string, media *be.MediaCache, opts ...routerOption) http.Handler {
	a := &api{store: store, media: media, orderLimit: newLimiter(5, time.Hour), orderGlobal: newLimiter(200, time.Hour), chatLimits: newChatLimits(), uploadLimit: newLimiter(40, time.Hour), adminLimit: newLimiter(120, time.Minute)}
	for _, o := range opts {
		o(a)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := store.Ping(r.Context()); err != nil {
			http.Error(w, "db", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok\nsyncer: " + feedStatus() + "\n"))
	})
	mux.HandleFunc("GET /api/v1/settings", a.settings)
	mux.HandleFunc("GET /api/v1/categories", a.categories)
	mux.HandleFunc("GET /api/v1/products", a.products)
	mux.HandleFunc("GET /api/v1/products/{code}", a.product)
	mux.HandleFunc("GET /api/v1/products/{code}/similar", a.similar)
	mux.HandleFunc("GET /api/v1/facets", a.facets)
	mux.HandleFunc("GET /api/v1/img/{code}", a.img)
	mux.HandleFunc("POST /api/v1/quote", a.quote)
	mux.HandleFunc("GET /api/v1/litho", a.litho)
	mux.HandleFunc("POST /api/v1/orders", a.orders)
	mux.HandleFunc("POST /api/v1/chat", a.chatHandler)
	mux.HandleFunc("POST /api/v1/orders/{code}/designs/{design}", a.designUpload)
	mux.HandleFunc("GET /api/v1/admin/orders", a.adminOnly(a.adminOrders))
	mux.HandleFunc("GET /api/v1/admin/orders/{code}/files/{line}/{name}", a.adminOnly(a.adminFile))
	mux.HandleFunc("GET /api/v1/admin/orders/{code}/zip", a.adminOnly(a.adminZip))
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
		if !strings.Contains(r.URL.Path, "/designs/") { // la subida de diseños pone su propio límite (fotos)
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		}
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
		log.Printf("%s %s %d %s", r.Method, r.URL.RequestURI(), sw.code, time.Since(t).Round(time.Millisecond))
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
	if errors.Is(err, be.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "no encontrado")
		return
	}
	log.Printf("error: %v", err)
	writeErr(w, http.StatusInternalServerError, "error interno")
}

func (a *api) settings(w http.ResponseWriter, r *http.Request) {
	s, err := a.store.Settings(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, s)
}

func (a *api) categories(w http.ResponseWriter, r *http.Request) {
	c, err := a.store.Categories(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": c})
}

func atoi(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func (a *api) products(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := be.Filter{
		Category: q.Get("category"), Q: q.Get("q"), Featured: q.Get("featured") == "1", HasImage: q.Get("image") == "1",
		Type: q.Get("type"), Tag: q.Get("tag"), Sort: q.Get("sort"), Limit: atoi(q.Get("limit"), 20), Offset: atoi(q.Get("offset"), 0),
	}
	items, total, err := a.store.Products(r.Context(), f)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "total": total, "limit": f.Limit, "offset": f.Offset})
}

func (a *api) product(w http.ResponseWriter, r *http.Request) {
	p, err := a.store.Product(r.Context(), r.PathValue("code"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, p)
}

func (a *api) similar(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.Similar(r.Context(), r.PathValue("code"), atoi(r.URL.Query().Get("limit"), 6))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (a *api) quote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Items []be.QuoteItem `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	q, err := a.store.Quote(r.Context(), in.Items)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, 200, q)
}

// litho entrega el menú del formulario de litofanías (marcos, tamaños y precios por caras).
func (a *api) litho(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]any{"code": be.LithoCode, "shapes": be.LithoShapes})
}

func (a *api) facets(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	types, tags, err := a.store.Facets(r.Context(), be.Filter{Q: qs.Get("q"), Category: qs.Get("category"), Type: qs.Get("type"), Tag: qs.Get("tag")})
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]any{"types": types, "tags": tags})
}

// img sirve la foto reducida de un modelo del Syncer (w=240|480|800), con caché en disco.
func (a *api) img(w http.ResponseWriter, r *http.Request) {
	if a.media == nil {
		http.NotFound(w, r)
		return
	}
	a.media.Serve(w, r, a.store, r.PathValue("code"), atoi(r.URL.Query().Get("w"), 480))
}
