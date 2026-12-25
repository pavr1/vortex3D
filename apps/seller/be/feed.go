package be

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
)

// El Syncer publica el catálogo habilitado y con licencia comercial en GET /api/catalog.
// Seller lo lee, lo guarda en su propia base (precios, búsqueda, imágenes en caché) y desactiva
// lo que dejó de venir. Los modelos del seed (origin='seed') nunca se tocan.

type feedModel struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	ImageURL    string   `json:"imageUrl"`
	PageURL     string   `json:"pageUrl"`
	ProductType string   `json:"productType"`
	Tags        []string `json:"tags"`
}

type feedCategory struct {
	Code   int         `json:"code"`
	Title  string      `json:"title"`
	Models []feedModel `json:"models"`
}

type FeedResult struct {
	Categories  int `json:"categories"`
	Models      int `json:"models"`
	Deactivated int `json:"deactivated"`
}

func slugify(s string) string {
	s = Normalize(s)
	var b strings.Builder
	dash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func httpURL(u string) string {
	u = strings.TrimSpace(u)
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u
	}
	return ""
}

// SyncFeed trae el catálogo del Syncer y lo refleja en la base.
func (s *Store) SyncFeed(ctx context.Context, baseURL string) (FeedResult, error) {
	var res FeedResult
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(baseURL, "/")+"/api/catalog", nil)
	if err != nil {
		return res, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return res, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return res, fmt.Errorf("el Syncer respondió %d", resp.StatusCode)
	}
	var feed struct {
		Categories []feedCategory `json:"categories"`
		Sides      *struct {
			Dwell    int    `json:"dwell"`
			Mode     string `json:"mode"`
			Category *struct {
				Title string `json:"title"`
			} `json:"category"`
		} `json:"sides"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 128<<20)).Decode(&feed); err != nil {
		return res, fmt.Errorf("catálogo del Syncer inválido: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx)

	keep := []string{}
	batch := &pgx.Batch{}
	for _, c := range feed.Categories {
		if len(c.Models) == 0 {
			continue
		}
		code := fmt.Sprintf("s%02d", c.Code)
		slug := "c-" + slugify(c.Title)
		var cid int
		err := tx.QueryRow(ctx, `
INSERT INTO categories(code,slug,name,description,sort,origin)
VALUES($1,$2,$3,'',$4,'syncer')
ON CONFLICT(code) DO UPDATE SET slug=EXCLUDED.slug,name=EXCLUDED.name,sort=EXCLUDED.sort,active=true
RETURNING id`, code, slug, c.Title, 100+c.Code).Scan(&cid)
		if err != nil {
			return res, fmt.Errorf("categoría %s: %w", c.Title, err)
		}
		res.Categories++
		for _, m := range c.Models {
			if m.Code == "" || strings.TrimSpace(m.Name) == "" {
				continue
			}
			if m.Tags == nil {
				m.Tags = []string{}
			}
			desc := strings.TrimSpace(strings.Join(append([]string{m.ProductType}, m.Tags...), " · "))
			text := strings.Join([]string{m.Name, m.ProductType, c.Title, strings.Join(m.Tags, " ")}, " ")
			img := httpURL(m.ImageURL)
			batch.Queue(`
INSERT INTO products(code,category_id,name,description,sellable,licence,active,product_type,tags,remote_image,page_url,origin,source,embedding)
VALUES($1,$2,$3,$4,true,'si',true,$5,$6,$7,$8,'syncer','syncer',$9::vector)
ON CONFLICT(code) DO UPDATE SET category_id=EXCLUDED.category_id,name=EXCLUDED.name,description=EXCLUDED.description,
 sellable=true,licence='si',active=true,product_type=EXCLUDED.product_type,tags=EXCLUDED.tags,
 remote_image=EXCLUDED.remote_image,page_url=EXCLUDED.page_url,embedding=EXCLUDED.embedding,updated_at=now()
WHERE products.origin='syncer'`, m.Code, cid, strings.TrimSpace(m.Name), desc, m.ProductType, m.Tags, img, httpURL(m.PageURL), VectorLiteral(Embed(text)))
			keep = append(keep, m.Code)
			res.Models++
		}
	}
	br := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return res, fmt.Errorf("guardando modelos: %w", err)
		}
	}
	if err := br.Close(); err != nil {
		return res, err
	}
	// la imagen pública de cada modelo con foto remota es el proxy con caché y tamaño reducido
	if _, err := tx.Exec(ctx, `UPDATE products SET image='/media/'||code WHERE origin='syncer' AND remote_image<>'' AND image IS DISTINCT FROM '/media/'||code`); err != nil {
		return res, err
	}
	if _, err := tx.Exec(ctx, `UPDATE products SET image=NULL WHERE origin='syncer' AND remote_image='' AND image IS NOT NULL`); err != nil {
		return res, err
	}
	// el Syncer respondió 200 con JSON válido: lo que ya no viene (p. ej. una licencia apagada en "Show in the store")
	// se desactiva, incluso si no viene nada. Un error de red o HTTP ya salió arriba sin tocar nada.
	{
		tag, err := tx.Exec(ctx, `UPDATE products SET active=false, updated_at=now() WHERE origin='syncer' AND active AND NOT (code = ANY($1))`, keep)
		if err != nil {
			return res, err
		}
		res.Deactivated = int(tag.RowsAffected())
	}
	if _, err := tx.Exec(ctx, `UPDATE categories c SET active=false WHERE origin='syncer' AND NOT EXISTS (SELECT 1 FROM products p WHERE p.category_id=c.id AND p.active)`); err != nil {
		return res, err
	}
	// config de los sides (se elige en el Syncer): "any" o el slug de una categoría
	if feed.Sides != nil {
		mode, catSlug := "any", ""
		if feed.Sides.Mode == "category" && feed.Sides.Category != nil && slugify(feed.Sides.Category.Title) != "" {
			mode, catSlug = "category", "c-"+slugify(feed.Sides.Category.Title)
		}
		dwell := feed.Sides.Dwell
		if dwell < 5 || dwell > 300 {
			dwell = 30
		}
		for k, v := range map[string]any{"sides_mode": mode, "sides_category": catSlug, "sides_dwell": dwell} {
			b, _ := json.Marshal(v)
			if _, err := tx.Exec(ctx, `INSERT INTO settings(key,value) VALUES($1,$2::jsonb) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`, k, string(b)); err != nil {
				return res, err
			}
		}
	}
	return res, tx.Commit(ctx)
}
