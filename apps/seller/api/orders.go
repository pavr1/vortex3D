package main

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"vortex3d/seller/be"
)

// limiter is a small in-memory sliding-window limiter per client key (anti-spam for POST /orders).
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
	now    func() time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: map[string][]time.Time{}, now: time.Now}
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cut := now.Add(-l.window)
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	if len(l.hits) > 10000 { // bound memory: drop idle keys
		for k, v := range l.hits {
			if len(v) == 0 || v[len(v)-1].Before(cut) {
				delete(l.hits, k)
			}
		}
	}
	return true
}

// clientIP: only nginx can reach the api, and it overwrites X-Forwarded-For with the real address.
func clientIP(r *http.Request) string {
	if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
		return strings.TrimSpace(strings.Split(xf, ",")[0])
	}
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

type orderRequest struct {
	be.OrderInput
	Website string `json:"website"` // honeypot: real customers never see or fill this field
}

// orders handles POST /api/v1/orders. Prices are always computed on the server.
// There is intentionally no GET for orders.
func (a *api) orders(w http.ResponseWriter, r *http.Request) {
	if !a.orderLimit.allow(clientIP(r)) || !a.orderGlobal.allow("all") {
		w.Header().Set("Retry-After", "600")
		writeErr(w, http.StatusTooManyRequests, "Recibimos muchos pedidos desde tu conexión. Esperá unos minutos o escribinos al 8844-3317.")
		return
	}
	var in orderRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if strings.TrimSpace(in.Website) != "" {
		// A bot filled the hidden field: pretend it worked, store nothing.
		writeJSON(w, http.StatusCreated, map[string]any{"code": "VX-000000-000", "lines": []any{}})
		return
	}
	sum, err := a.store.CreateOrder(r.Context(), in.OrderInput)
	if err != nil {
		var ve *be.ValidationError
		if errors.As(err, &ve) {
			writeErr(w, http.StatusUnprocessableEntity, ve.Msg)
			return
		}
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sum)
}
