// Vortex Seller API: REST público de solo lectura del catálogo (+ cotización de pedidos).
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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
	kbSync := flag.Bool("kb-sync", false, "load the knowledge-base documents (KB_DIR) into the vector database and exit")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := env("DATABASE_URL", "")
	key := env("API_KEY", "")
	if dbURL == "" || (len(key) < 16 && !*kbSync) {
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

	kbDir := env("KB_DIR", "/kb")
	if *kbSync {
		rep, err := store.SyncKB(ctx, kbDir)
		if err != nil {
			log.Fatalf("kb-sync: %v", err)
		}
		log.Printf("kb-sync: %s", rep)
		return
	}
	if st, err := os.Stat(kbDir); err == nil && st.IsDir() {
		if rep, err := store.SyncKB(ctx, kbDir); err != nil { // never stops the shop: the catalogue works without the chat
			log.Printf("kb sync failed (the chat keeps whatever was loaded before): %v", err)
		} else {
			log.Printf("kb sync: %s", rep)
		}
	}
	var opts []routerOption
	if bot := buildChat(ctx, store, kbDir); bot != nil {
		opts = append(opts, withChat(bot))
	}

	var origins []string
	for _, o := range strings.Split(env("ALLOWED_ORIGINS", ""), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           newRouter(store, key, origins, opts...),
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

// buildChat wires the agent. It returns nil (chat answers 503) when ANTHROPIC_API_KEY is missing.
// The key is read only from the environment; it is never logged or written anywhere.
func buildChat(ctx context.Context, store *be.Store, kbDir string) chatBot {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Print("chat disabled: ANTHROPIC_API_KEY is not set (POST /api/v1/chat answers 503)")
		return nil
	}
	system, err := be.LoadSystemPrompt(kbDir)
	if err != nil {
		log.Printf("chat disabled: %v", err)
		return nil
	}
	contact := "8844-3317"
	if d, err := store.LoadKBData(ctx); err == nil {
		var w string
		_ = json.Unmarshal(d.Settings["whatsapp"], &w)
		if p, ok := be.NormalizePhone(w); ok {
			contact = p[:4] + "-" + p[4:]
		}
	}
	tools := be.NewRegistry()
	if err := be.RegisterDefaultTools(tools, store, contact); err != nil {
		log.Printf("chat disabled: %v", err)
		return nil
	}
	llm := be.NewAnthropicClient(apiKey)
	llm.Version = env("ANTHROPIC_VERSION", llm.Version)
	llm.Thinking = env("CHAT_THINKING", llm.Thinking) // disabled | adaptive | omit
	llm.Effort = env("CHAT_EFFORT", llm.Effort)
	llm.BaseURL = env("ANTHROPIC_BASE_URL", llm.BaseURL)
	dailyCap, _ := strconv.Atoi(env("CHAT_DAILY_TOKENS", "400000"))
	budget := be.NewTokenBudget(dailyCap)
	cr := time.FixedZone("CST", -6*3600) // Costa Rica has no daylight saving time
	y, m, d := time.Now().In(cr).Date()
	if used, err := store.TokensSince(ctx, time.Date(y, m, d, 0, 0, 0, 0, cr)); err == nil {
		budget.Add(used) // tokens already spent today before this restart
	}
	model := env("CHAT_MODEL", "claude-haiku-5-5")
	agent := be.NewAgent(llm, tools, system, model, budget)
	agent.Log = store
	agent.Contact = contact
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	agent.Salt = hex.EncodeToString(salt)
	log.Printf("chat enabled: model %s, daily cap %d tokens, tools %v", model, dailyCap, tools.ToolNames())
	return agent
}
