package be

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Static checks: the chat queries read only the v_chat_* views (plus embeddings for ranking) and the
// views apply sellable AND active AND licence = 'si' and hide source columns and costs.
func TestChatQueriesUseOnlyViews(t *testing.T) {
	queries := map[string]string{
		"search": chatSearchSQL, "get": chatGetSQL, "images": chatImagesSQL,
		"categories": chatCategorySQL, "tiers": chatTiersSQL, "policies": chatPolicySQL,
	}
	forbiddenCols := regexp.MustCompile(`(?i)source_path|source_ref|\bsource\b|cost|margin|licence`)
	fromBase := regexp.MustCompile(`(?i)\b(from|join)\s+(products|categories|price_tiers|product_images|settings|kb_chunks|orders|order_items)\b`)
	for name, q := range queries {
		if forbiddenCols.MatchString(q) {
			t.Errorf("%s: touches a forbidden column", name)
		}
		for _, m := range fromBase.FindAllStringSubmatch(q, -1) {
			// the only allowed base tables are joined to rank by embedding (never selected)
			if !(name == "search" && strings.EqualFold(m[2], "products")) && !(name == "policies" && strings.EqualFold(m[2], "kb_chunks")) {
				t.Errorf("%s: reads base table %s", name, m[2])
			}
		}
		if !strings.Contains(q, "v_chat_") {
			t.Errorf("%s: does not use a v_chat view", name)
		}
	}
	for _, q := range []string{chatSearchSQL, chatPolicySQL} {
		sel := strings.ToLower(q[:strings.Index(strings.ToLower(q), "from")])
		// a similarity score (embedding <=> vector) is fine; the raw column is not
		if regexp.MustCompile(`embedding\s*([^<\s]|<[^=])`).MatchString(sel) || regexp.MustCompile(`embedding\s*,`).MatchString(sel) {
			t.Error("embedding must not be selected")
		}
	}
}

func TestChatViewsDefinition(t *testing.T) {
	for _, f := range []string{"003_kb.sql", "001_schema.sql"} {
		raw, err := os.ReadFile(filepath.Join("..", "db", "init", f))
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		i := strings.Index(s, "CREATE OR REPLACE VIEW v_chat_products")
		if i < 0 {
			t.Fatalf("%s: v_chat_products missing", f)
		}
		view := s[i : i+strings.Index(s[i:], ";")]
		if !strings.Contains(view, "p.sellable AND p.active AND p.licence = 'si'") {
			t.Errorf("%s: v_chat_products must filter sellable AND active AND licence='si'", f)
		}
		if regexp.MustCompile(`(?i)source_path|source_ref|p\.source\b|embedding|cost`).MatchString(view) {
			t.Errorf("%s: v_chat_products leaks a hidden column", f)
		}
		j := strings.Index(s, "CREATE OR REPLACE VIEW v_chat_product_images")
		img := s[j : j+strings.Index(s[j:], ";")]
		if !strings.Contains(img, "p.sellable AND p.active AND p.licence = 'si'") {
			t.Errorf("%s: v_chat_product_images must filter by sellable", f)
		}
		if strings.Contains(s, "chat_logs") && regexp.MustCompile(`(?i)(message|content|name|phone)\s+text`).MatchString(s[strings.Index(s, "CREATE TABLE IF NOT EXISTS chat_logs"):strings.Index(s, "CREATE INDEX IF NOT EXISTS chat_logs_ts_idx")]) {
			t.Errorf("%s: chat_logs must not have free-text columns", f)
		}
	}
}

func TestSafeImage(t *testing.T) {
	for in, want := range map[string]string{
		"img/lito-1.webp": "img/lito-1.webp", "img/a/b.png": "img/a/b.png",
		"": "", "Vortex 3D/sources/Catalogo/x/modelo.stl": "", "img/x.stl": "", "img/../etc/passwd.png": "",
		"/abs/path.webp": "", "http://evil/x.webp": "",
	} {
		if got := SafeImage(in); got != want {
			t.Errorf("SafeImage(%q) = %q, want %q", in, got, want)
		}
	}
}

// Integration test against a throwaway PostgreSQL with pgvector. Set TEST_DATABASE_URL to run it, e.g.
// the disposable container described in docs/chat-agent.md. It applies 001, 002 and 003, inserts a sellable
// and a non-sellable model and checks every tool path.
func TestChatIntegrationSellableOnly(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set: skipping the database integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	st, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pool := st.pool
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
	}
	for _, f := range []string{"001_schema.sql", "002_orders.sql", "003_kb.sql", "003_kb.sql"} { // 003 twice: idempotent
		raw, _ := os.ReadFile(filepath.Join("..", "db", "init", f))
		if f == "001_schema.sql" {
			var n int
			if pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_name='categories'`).Scan(&n); n > 0 {
				continue
			}
		}
		exec(string(raw))
	}
	exec(`TRUNCATE kb_chunks, chat_logs`)
	exec(`DELETE FROM products WHERE code LIKE 'vtx-98-%'`)
	exec(`INSERT INTO categories(code,slug,name,description) VALUES('98','prueba','Prueba','x') ON CONFLICT(code) DO NOTHING`)
	ins := `INSERT INTO products(code,category_id,name,price,sellable,licence,active,image,source_path,embedding)
	        SELECT $1,id,$2,5000,$3,$4,$5,$6,'Vortex 3D/sources/Catalogo/secreto/modelo.stl',$7::vector FROM categories WHERE code='98'`
	exec(ins, "vtx-98-001", "Llavero Visible Gato", true, "si", true, "img/gato.webp", VectorLiteral(Embed("Llavero Visible Gato")))
	exec(ins, "vtx-98-002", "Llavero Personal Gato Secreto", false, "no", true, "img/secreto.webp", VectorLiteral(Embed("Llavero Personal Gato Secreto")))
	exec(ins, "vtx-98-003", "Llavero Inactivo Gato", true, "si", false, "img/inactivo.webp", VectorLiteral(Embed("Llavero Inactivo Gato")))
	exec(ins, "vtx-98-004", "Llavero Verificar Gato", false, "verificar", true, "img/verificar.webp", VectorLiteral(Embed("Llavero Verificar Gato")))
	defer pool.Exec(context.Background(), `DELETE FROM products WHERE code LIKE 'vtx-98-%'`)
	defer pool.Exec(context.Background(), `DELETE FROM categories WHERE code='98'`)

	// search by text: only the visible model, never the hidden ones
	ms, err := st.SearchModels(ctx, "gato", "", 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 1 || ms[0].Code != "vtx-98-001" {
		t.Fatalf("search must return only vtx-98-001: %+v", ms)
	}
	// by exact code of each hidden model: nothing
	for _, code := range []string{"vtx-98-002", "vtx-98-003", "vtx-98-004"} {
		if ms, _ := st.SearchModels(ctx, code, "", 8); len(ms) != 0 {
			t.Errorf("search by exact code %s leaked: %+v", code, ms)
		}
		if _, err := st.GetModel(ctx, code); err != ErrNotFound {
			t.Errorf("get_model(%s) must be not found, got %v", code, err)
		}
		if _, err := st.QuoteForChat(ctx, []QuoteItem{{Code: code, Qty: 1}}); err == nil {
			t.Errorf("quote(%s) must fail", code)
		}
	}
	if _, err := st.GetModel(ctx, "vtx-98-001"); err != nil {
		t.Fatalf("visible model: %v", err)
	}
	// the view itself
	var n int
	pool.QueryRow(ctx, `SELECT count(*) FROM v_chat_products WHERE code LIKE 'vtx-98-%'`).Scan(&n)
	if n != 1 {
		t.Fatalf("v_chat_products rows = %d, want 1", n)
	}
	// forbidden columns are not in the views
	var cols int
	pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_name LIKE 'v_chat_%' AND column_name IN ('source_path','source_ref','source','embedding','licence','sellable','active')`).Scan(&cols)
	if cols != 0 {
		t.Fatalf("views expose %d hidden columns", cols)
	}

	// knowledge base: sync twice, second run does nothing; policy search finds the chunk
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "pagos.md"), []byte("# Pagos\n\n## SINPE\nEl pago es por SINPE Móvil. Envío gratis desde {{free_shipping_min}}.\n"), 0o644)
	exec(`INSERT INTO settings(key,value) VALUES('free_shipping_min','10000'),('whatsapp','"50688443317"') ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`)
	rep, err := st.SyncKB(ctx, dir)
	if err != nil || rep.Added != 1 {
		t.Fatalf("first sync: %+v %v", rep, err)
	}
	rep, err = st.SyncKB(ctx, dir)
	if err != nil || rep.Unchanged != 1 || rep.Added+rep.Updated != 0 {
		t.Fatalf("second sync must be a no-op: %+v %v", rep, err)
	}
	hits, err := st.SearchPolicies(ctx, "cómo se paga sinpe", 3)
	if err != nil || len(hits) == 0 || !strings.Contains(hits[0].Content, "₡10,000") {
		t.Fatalf("policy search: %+v %v", hits, err)
	}
	if d, err := st.KBDim(ctx); err != nil || d != EmbedDim {
		t.Fatalf("KBDim = %d, %v", d, err)
	}
	st.LogChat(ctx, "abc", "user", "", 0, 0, false)
	if tk, err := st.TokensSince(ctx, time.Now().Add(-time.Hour)); err != nil || tk != 0 {
		t.Fatalf("TokensSince: %d %v", tk, err)
	}
}
