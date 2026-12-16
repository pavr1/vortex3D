package be

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type seedMedia = Media

type seedCategory struct {
	Code        string      `json:"code"`
	Slug        string      `json:"slug"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Sort        int         `json:"sort"`
	MadeToOrder bool        `json:"made_to_order"`
	LeadDays    int         `json:"lead_days"`
	Notice      *string     `json:"notice"`
	Tiers       []Tier      `json:"tiers"`
	Media       []seedMedia `json:"media"`
}

type seedProduct struct {
	Code         string   `json:"code"`
	Category     string   `json:"category"`
	Name         string   `json:"name"`
	Title        *string  `json:"title"`
	Description  string   `json:"description"`
	SizeLabel    *string  `json:"size_label"`
	Price        *int     `json:"price"`
	Colors       []string `json:"colors"`
	Facts        []string `json:"facts"`
	Image        *string  `json:"image"`
	Images       []string `json:"images"`
	Illustrative bool     `json:"illustrative"`
	Sellable     bool     `json:"sellable"`
	Licence      string   `json:"licence"`
	Featured     bool     `json:"featured"`
	Source       *string  `json:"source"`
	SourceRef    *string  `json:"source_ref"`
	SourcePath   *string  `json:"source_path"`
}

type seedFile struct {
	Settings   map[string]json.RawMessage `json:"settings"`
	Categories []seedCategory             `json:"categories"`
	Products   []seedProduct              `json:"products"`
}

// ProductCount dice cuántos modelos hay en la base (para decidir si hace falta sembrar).
func (s *Store) ProductCount(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM products`).Scan(&n)
	return n, err
}

// Seed carga el catálogo inicial desde un JSON. Es idempotente: actualiza por código y nunca
// borra modelos (un código vtx no se reutiliza). Calcula los vectores de búsqueda.
func (s *Store) Seed(ctx context.Context, path string) (int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var f seedFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return 0, fmt.Errorf("catálogo inválido: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	for k, v := range f.Settings {
		if _, err := tx.Exec(ctx, `INSERT INTO settings(key,value) VALUES($1,$2::jsonb) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`, k, string(v)); err != nil {
			return 0, err
		}
	}
	catID := map[string]int{}
	catName := map[string]string{}
	for _, c := range f.Categories {
		var id int
		err := tx.QueryRow(ctx, `
INSERT INTO categories(code,slug,name,description,sort,made_to_order,lead_days,notice)
VALUES($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT(code) DO UPDATE SET slug=EXCLUDED.slug,name=EXCLUDED.name,description=EXCLUDED.description,sort=EXCLUDED.sort,
 made_to_order=EXCLUDED.made_to_order,lead_days=EXCLUDED.lead_days,notice=EXCLUDED.notice
RETURNING id`, c.Code, c.Slug, c.Name, c.Description, c.Sort, c.MadeToOrder, c.LeadDays, c.Notice).Scan(&id)
		if err != nil {
			return 0, fmt.Errorf("categoría %s: %w", c.Slug, err)
		}
		catID[c.Slug], catName[c.Slug] = id, c.Name
		if _, err := tx.Exec(ctx, `DELETE FROM price_tiers WHERE category_id=$1`, id); err != nil {
			return 0, err
		}
		for _, t := range c.Tiers {
			if _, err := tx.Exec(ctx, `INSERT INTO price_tiers VALUES($1,$2,$3)`, id, t.MinQty, t.UnitPrice); err != nil {
				return 0, err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM category_media WHERE category_id=$1`, id); err != nil {
			return 0, err
		}
		for i, m := range c.Media {
			if _, err := tx.Exec(ctx, `INSERT INTO category_media VALUES($1,$2,$3,$4,$5)`, id, i, m.Path, m.Caption, m.Illustrative); err != nil {
				return 0, err
			}
		}
	}
	n := 0
	for _, p := range f.Products {
		cid, ok := catID[p.Category]
		if !ok {
			return 0, fmt.Errorf("modelo %s: categoría desconocida %q", p.Code, p.Category)
		}
		if p.Colors == nil {
			p.Colors = []string{}
		}
		if p.Facts == nil {
			p.Facts = []string{}
		}
		title := ""
		if p.Title != nil {
			title = *p.Title
		}
		text := strings.Join([]string{p.Name, title, catName[p.Category]}, " ")
		var pid int
		err := tx.QueryRow(ctx, `
INSERT INTO products(code,category_id,name,title,description,size_label,price,colors,facts,image,illustrative,sellable,licence,featured,source,source_ref,source_path,embedding)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18::vector)
ON CONFLICT(code) DO UPDATE SET category_id=EXCLUDED.category_id,name=EXCLUDED.name,title=EXCLUDED.title,description=EXCLUDED.description,
 size_label=EXCLUDED.size_label,price=EXCLUDED.price,colors=EXCLUDED.colors,facts=EXCLUDED.facts,image=EXCLUDED.image,
 illustrative=EXCLUDED.illustrative,sellable=EXCLUDED.sellable,licence=EXCLUDED.licence,featured=EXCLUDED.featured,
 source=EXCLUDED.source,source_ref=EXCLUDED.source_ref,source_path=EXCLUDED.source_path,embedding=EXCLUDED.embedding,updated_at=now()
RETURNING id`, p.Code, cid, p.Name, p.Title, p.Description, p.SizeLabel, p.Price, p.Colors, p.Facts, p.Image, p.Illustrative,
			p.Sellable, p.Licence, p.Featured, p.Source, p.SourceRef, p.SourcePath, VectorLiteral(Embed(text))).Scan(&pid)
		if err != nil {
			return 0, fmt.Errorf("modelo %s: %w", p.Code, err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM product_images WHERE product_id=$1`, pid); err != nil {
			return 0, err
		}
		for i, path := range p.Images {
			if _, err := tx.Exec(ctx, `INSERT INTO product_images(product_id,position,path,illustrative) VALUES($1,$2,$3,$4)`, pid, i, path, p.Illustrative); err != nil {
				return 0, err
			}
		}
		n++
	}
	return n, tx.Commit(ctx)
}
