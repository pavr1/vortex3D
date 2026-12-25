package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	cookieName = "vx_syncer"
	sessionTTL = 12 * time.Hour
	maxFails   = 5
	lockFor    = 15 * time.Minute
)

// loginLimiter locks an IP out after maxFails failed logins.
type loginLimiter struct {
	mu sync.Mutex
	m  map[string]*attempt
}
type attempt struct {
	fails int
	until time.Time
}

func (l *loginLimiter) locked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.m[ip]
	return a != nil && time.Now().Before(a.until)
}
func (l *loginLimiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string]*attempt{}
	}
	a := l.m[ip]
	if a == nil || (!a.until.IsZero() && time.Now().After(a.until)) {
		a = &attempt{}
		l.m[ip] = a
	}
	if a.fails++; a.fails >= maxFails {
		a.until = time.Now().Add(lockFor)
		a.fails = 0
	}
}
func (l *loginLimiter) ok(ip string) {
	l.mu.Lock()
	delete(l.m, ip)
	l.mu.Unlock()
}

func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" { // set by nginx
		return ip
	}
	return r.RemoteAddr
}

func hashToken(t string) []byte { h := sha256.Sum256([]byte(t)); return h[:] }

// a valid bcrypt hash used to keep login timing equal when the user does not exist
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if a.limiter.locked(ip) {
		writeErr(w, 429, "too many failed attempts, try again later")
		return
	}
	var req struct{ Username, Password string }
	if !readJSON(w, r, &req, 1<<12) {
		return
	}
	var id int64
	var hash string
	err := a.pool.QueryRow(r.Context(), `SELECT id, password_hash FROM admin_user WHERE username=$1`, req.Username).Scan(&id, &hash)
	if err != nil {
		hash = string(dummyHash)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil || err != nil {
		a.limiter.fail(ip)
		writeErr(w, 401, "wrong username or password")
		return
	}
	a.limiter.ok(ip)
	raw := make([]byte, 32)
	rand.Read(raw)
	token := hex.EncodeToString(raw)
	exp := time.Now().Add(sessionTTL)
	if _, err := a.pool.Exec(r.Context(), `INSERT INTO session(token_hash, user_id, expires_at) VALUES ($1,$2,$3)`, hashToken(token), id, exp); err != nil {
		writeErr(w, 500, "could not create the session")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", Expires: exp, HttpOnly: true, Secure: a.cfg.CookieSecure, SameSite: http.SameSiteStrictMode})
	writeJSON(w, 200, map[string]string{"username": req.Username})
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		a.pool.Exec(r.Context(), `DELETE FROM session WHERE token_hash=$1`, hashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) username(r *http.Request) (string, bool) {
	// SOLO DESARROLLO / DEVELOPMENT ONLY: with AUTH_DISABLED=true every request counts as the dev admin.
	if a.cfg.AuthDisabled {
		return "dev", true
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return "", false
	}
	var name string
	err = a.pool.QueryRow(r.Context(), `SELECT u.username FROM session s JOIN admin_user u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at > now()`, hashToken(c.Value)).Scan(&name)
	return name, err == nil
}

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	name, ok := a.username(r)
	if !ok {
		writeErr(w, 401, "not logged in")
		return
	}
	writeJSON(w, 200, map[string]string{"username": name})
}

// requireAdmin protects everything that mutates or exposes private data.
func (a *App) requireAdmin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := a.username(r); !ok {
			writeErr(w, 401, "login required")
			return
		}
		h(w, r)
	}
}

// seedAdmin creates the first admin from the environment when there is none.
func (a *App) seedAdmin(ctx context.Context) error {
	var n int
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM admin_user`).Scan(&n); err != nil || n > 0 {
		return err
	}
	if len(a.cfg.AdminPassword) < 8 {
		log.Fatal("no admin user yet: set ADMIN_PASSWORD (at least 8 characters)")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(a.cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = a.pool.Exec(ctx, `INSERT INTO admin_user(username, password_hash) VALUES ($1,$2)`, a.cfg.AdminUser, string(hash))
	log.Printf("admin user %q created", a.cfg.AdminUser)
	return err
}

func (a *App) cleanSessions() {
	for range time.Tick(time.Hour) {
		a.pool.Exec(context.Background(), `DELETE FROM session WHERE expires_at < now()`)
	}
}
