// Vortex Syncer API: syncs the local models folder (category/model with info.json, images and STL)
// with the server catalog. See apps/syncer/docs/requirements.md.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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
	maxMB, _ := strconv.Atoi(env("MAX_FILE_MB", "512"))
	cfg := Config{
		StorageDir:    env("STORAGE_DIR", "/app/storage"),
		AdminUser:     env("ADMIN_USER", "admin"),
		AdminPassword: env("ADMIN_PASSWORD", ""),
		MaxFileBytes:  int64(maxMB) << 20,
		CookieSecure:  env("COOKIE_SECURE", "false") == "true",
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

	app := &App{pool: pool, store: storage{root: cfg.StorageDir}, cfg: cfg}
	if err := app.store.init(); err != nil {
		log.Fatalf("storage: %v", err)
	}
	if err := app.seedAdmin(ctx); err != nil {
		log.Fatalf("admin seed: %v", err)
	}
	go app.cleanSessions()

	// No read/write timeouts: STL uploads and downloads can be large. Header timeout still applies.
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
