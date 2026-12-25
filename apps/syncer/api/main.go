// Vortex Syncer API: reads the model sources (URLs) concurrently, keeps one table of models with Vortex Codes and
// licenses, and moves new models to the catalog. See apps/syncer/docs/requirements.md.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := env("DATABASE_URL", "")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	cfg := Config{
		AdminUser:     env("ADMIN_USER", "admin"),
		AdminPassword: env("ADMIN_PASSWORD", ""),
		CookieSecure:  env("COOKIE_SECURE", "false") == "true",
		AuthDisabled:  env("AUTH_DISABLED", "false") == "true",
	}

	var pool *pgxpool.Pool
	var err error
	for i := 0; i < 30; i++ { // the database may need a few seconds to start
		if pool, err = pgxpool.New(ctx, dbURL); err == nil {
			if err = pool.Ping(ctx); err == nil {
				break
			}
			pool.Close()
		}
		log.Printf("waiting for the database: %v", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	app := &App{pool: pool, cfg: cfg}
	if err := app.migrate(ctx); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if app.cfg.AuthDisabled {
		log.Printf("WARNING: AUTH_DISABLED=true - admin login is OFF (development only, never in production)")
	}
	if err := app.seedAdmin(ctx); err != nil {
		log.Fatalf("admin seed: %v", err)
	}
	go app.cleanSessions()

	// No read/write timeouts: a sync request returns at once, but admin lists can be large.
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           app.router(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		sc, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		srv.Shutdown(sc)
	}()
	log.Printf("Syncer API listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
