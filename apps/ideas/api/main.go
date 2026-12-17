// Vortex Ideas API: REST para anotar y administrar las ideas del proyecto (solo uso del dueño).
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

	"vortex3d/ideas/be"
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

	if file := env("IMPORT_FILE", ""); file != "" {
		if err := importLegacy(ctx, store, file); err != nil {
			log.Fatalf("importar ideas: %v", err)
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
	log.Printf("API de ideas escuchando en %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// importLegacy carga las ideas del formato viejo (artifact) una sola vez: solo si la tabla está vacía,
// y si el archivo no existe no hace nada (así IMPORT_FILE puede quedar siempre configurado).
func importLegacy(ctx context.Context, store *be.Store, file string) error {
	n, err := store.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		log.Printf("importación omitida: ya hay %d ideas en la base", n)
		return nil
	}
	f, err := os.Open(file)
	if errors.Is(err, os.ErrNotExist) {
		log.Printf("importación omitida: no existe %s", file)
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	ideas, err := be.ParseLegacy(f)
	if err != nil {
		return err
	}
	c, err := store.Import(ctx, ideas)
	if err != nil {
		return err
	}
	log.Printf("ideas importadas desde %s: %d", file, c)
	return nil
}
