package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type TreeModel struct {
	ID           int64    `json:"id"`
	VortexCode   string   `json:"vortexCode"`
	Folder       string   `json:"folder"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	License      string   `json:"license"`
	LicenseKnown bool     `json:"licenseKnown"`
	Commercial   bool     `json:"commercial"`
	Enabled      bool     `json:"enabled"`
	HasSTL       bool     `json:"hasStl"`
	Thumbs       []string `json:"thumbs"`
	Warnings     []string `json:"warnings"`
	Visible      bool     `json:"visible"` // what the public catalog shows
}

type TreeCategory struct {
	ID      int64       `json:"id"`
	Code    int         `json:"code"`
	Slug    string      `json:"slug"`
	Title   string      `json:"title"`
	Enabled bool        `json:"enabled"`
	Models  []TreeModel `json:"models"`
}

func publicURL(key string) string { return "/" + strings.TrimPrefix(key, "public/") }

func (a *App) showNonCommercial(ctx context.Context) bool {
	var v bool
	if err := a.pool.QueryRow(ctx, `SELECT COALESCE((SELECT value::text = 'true' FROM setting WHERE key='show_non_commercial'), true)`).Scan(&v); err != nil {
		return true
	}
	return v
}

// loadTree reads every category and model. Public visibility rule (requirements section 4):
// model.enabled AND category.enabled AND (license.commercial OR setting.show_non_commercial).
func (a *App) loadTree(ctx context.Context) ([]TreeCategory, error) {
	showNC := a.showNonCommercial(ctx)
	rows, err := a.pool.Query(ctx, `SELECT id, code, slug, title, enabled FROM category ORDER BY code`)
	if err != nil {
		return nil, err
	}
	cats := []TreeCategory{}
	idx := map[int64]int{}
	for rows.Next() {
		var c TreeCategory
		if err := rows.Scan(&c.ID, &c.Code, &c.Slug, &c.Title, &c.Enabled); err != nil {
			rows.Close()
			return nil, err
		}
		c.Models = []TreeModel{}
		idx[c.ID] = len(cats)
		cats = append(cats, c)
	}
	rows.Close()

	rows, err = a.pool.Query(ctx, `SELECT m.id, m.category_id, m.category_code, m.model_number, m.folder_name, m.title, m.description,
		COALESCE(m.license_code,''), (l.code IS NOT NULL), COALESCE(l.commercial,false), m.enabled,
		EXISTS(SELECT 1 FROM model_file f WHERE f.model_id=m.id AND f.kind='stl')
		FROM model m LEFT JOIN license l ON l.code=m.license_code ORDER BY m.category_code, m.model_number`)
	if err != nil {
		return nil, err
	}
	mIdx := map[int64][2]int{}
	for rows.Next() {
		var m TreeModel
		var catID int64
		var ccc, nnn int
		if err := rows.Scan(&m.ID, &catID, &ccc, &nnn, &m.Folder, &m.Title, &m.Description, &m.License, &m.LicenseKnown, &m.Commercial, &m.Enabled, &m.HasSTL); err != nil {
			rows.Close()
			return nil, err
		}
		m.VortexCode = formatVortexCode(ccc, nnn)
		m.Thumbs, m.Warnings = []string{}, []string{}
		ci := idx[catID]
		mIdx[m.ID] = [2]int{ci, len(cats[ci].Models)}
		cats[ci].Models = append(cats[ci].Models, m)
	}
	rows.Close()

	rows, err = a.pool.Query(ctx, `SELECT model_id, thumb_key FROM model_image ORDER BY model_id, position`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var key string
		if err := rows.Scan(&id, &key); err != nil {
			rows.Close()
			return nil, err
		}
		p := mIdx[id]
		m := &cats[p[0]].Models[p[1]]
		m.Thumbs = append(m.Thumbs, publicURL(key))
	}
	rows.Close()

	for ci := range cats {
		for mi := range cats[ci].Models {
			m := &cats[ci].Models[mi]
			if len(m.Thumbs) == 0 {
				m.Warnings = append(m.Warnings, "no image")
			}
			if !m.HasSTL {
				m.Warnings = append(m.Warnings, "no STL")
			}
			if !m.LicenseKnown {
				m.Warnings = append(m.Warnings, "unknown license")
			}
			m.Visible = m.Enabled && cats[ci].Enabled && (m.Commercial || showNC)
		}
	}
	return cats, nil
}

// GET /api/catalog (public): visible categories and models with thumbnail URLs.
func (a *App) catalog(w http.ResponseWriter, r *http.Request) {
	tree, err := a.loadTree(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	type pubModel struct {
		ID         int64  `json:"id"`
		VortexCode string `json:"vortexCode"`
		Title      string `json:"title"`
		Commercial bool   `json:"commercial"`
		Thumb      string `json:"thumb"`
	}
	type pubCat struct {
		ID     int64      `json:"id"`
		Code   int        `json:"code"`
		Title  string     `json:"title"`
		Models []pubModel `json:"models"`
	}
	out := []pubCat{}
	for _, c := range tree {
		pc := pubCat{ID: c.ID, Code: c.Code, Title: c.Title, Models: []pubModel{}}
		for _, m := range c.Models {
			if !m.Visible {
				continue
			}
			thumb := ""
			if len(m.Thumbs) > 0 {
				thumb = m.Thumbs[0]
			}
			pc.Models = append(pc.Models, pubModel{m.ID, m.VortexCode, m.Title, m.Commercial, thumb})
		}
		if len(pc.Models) > 0 {
			out = append(out, pc)
		}
	}
	// Sides de la tienda: "any" (cualquier modelo) o una categoría. Seller lo lee junto con el catálogo.
	sides := map[string]any{"mode": "any"}
	var raw []byte
	if a.pool.QueryRow(r.Context(), `SELECT value FROM setting WHERE key='sides'`).Scan(&raw) == nil {
		var s struct {
			Mode     string `json:"mode"`
			Category int    `json:"category"`
		}
		if json.Unmarshal(raw, &s) == nil && s.Mode == "category" {
			for _, c := range out {
				if c.Code == s.Category {
					sides = map[string]any{"mode": "category", "category": map[string]any{"code": c.Code, "title": c.Title}}
					break
				}
			}
		}
	}
	writeJSON(w, 200, map[string]any{"categories": out, "sides": sides})
}

// GET /api/catalog/models/{id} (public): detail of a visible model, with image URLs. No STL link: STLs need a session.
func (a *App) catalogModel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid id")
		return
	}
	tree, err := a.loadTree(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	for _, c := range tree {
		for _, m := range c.Models {
			if m.ID != id || !m.Visible {
				continue
			}
			rows, err := a.pool.Query(r.Context(), `SELECT storage_key, thumb_key FROM model_image WHERE model_id=$1 ORDER BY position`, id)
			if err != nil {
				writeErr(w, 500, "database error")
				return
			}
			images := []map[string]string{}
			for rows.Next() {
				var k, t string
				if rows.Scan(&k, &t) == nil {
					images = append(images, map[string]string{"url": publicURL(k), "thumb": publicURL(t)})
				}
			}
			rows.Close()
			writeJSON(w, 200, map[string]any{
				"id": m.ID, "vortexCode": m.VortexCode, "title": m.Title, "description": m.Description,
				"category": c.Title, "license": m.License, "commercial": m.Commercial, "images": images,
			})
			return
		}
	}
	writeErr(w, 404, "not found")
}
