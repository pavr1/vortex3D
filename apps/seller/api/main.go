// Vortex Seller API: REST público de solo lectura del catálogo (+ cotización de pedidos).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"vortex3d/seller/be"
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
	key := env("API_KEY", "")
	if dbURL == "" || len(key) < 16 {
		log.Fatal("faltan DATABASE_URL o API_KEY (mínimo 16 caracteres)")
	}

	var store *be.Store
	var err error
	for i := 0; i < 30; i++ { // la base puede tardar unos segundos en arrancar
		store, err = be.Open(ctx, dbURL)
		if err == nil {
			break
		}
		log.Printf("esperando la base de datos: %v", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	if file := env("SEED_FILE", ""); file != "" && env("SEED_MODE", "if-empty") != "off" {
		n, _ := store.ProductCount(ctx)
		if env("SEED_MODE", "if-empty") == "always" || n == 0 {
			c, err := store.Seed(ctx, file)
			if err != nil {
				log.Fatalf("seed: %v", err)
			}
			log.Printf("catálogo cargado: %d modelos", c)
		}
	}

	var origins []string
	for _, o := range strings.Split(env("ALLOWED_ORIGINS", ""), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           newRouter(store, key, origins),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		sc, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		srv.Shutdown(sc)
	}()
	log.Printf("API escuchando en %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
