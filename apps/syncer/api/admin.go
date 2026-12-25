package main

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return id, err == nil && id > 0
}

// ---- sources ----

func (a *App) listSources(w http.ResponseWriter, r *http.Request) {
	rows, err := a.pool.Query(r.Context(), `
		SELECT s.id, s.name, s.url, s.kind, s.description, s.enabled, s.last_sync_at, s.last_error,
		  (SELECT count(*) FROM model m WHERE m.source_id=s.id AND m.status='active'),
		  (SELECT count(*) FROM model m WHERE m.source_id=s.id AND m.status='discontinued'),
		  (SELECT count(*) FROM model m WHERE m.source_id=s.id AND m.category_id IS NULL AND m.status='active')
		FROM source s ORDER BY s.id`)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, active, disc, unmapped int
		var name, url, kind, desc, lastErr string
		var enabled bool
		var last any
		if err := rows.Scan(&id, &name, &url, &kind, &desc, &enabled, &last, &lastErr, &active, &disc, &unmapped); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		out = append(out, map[string]any{"id": id, "name": name, "url": url, "kind": kind, "description": desc, "enabled": enabled,
			"lastSyncAt": last, "lastError": lastErr, "active": active, "discontinued": disc, "unmapped": unmapped})
	}
	writeJSON(w, 200, out)
}

type sourceReq struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Kind        string `json:"kind"`
	Description string `json:"description"`
	Enabled     *bool  `json:"enabled"`
}

func (a *App) createSource(w http.ResponseWriter, r *http.Request) {
	var q sourceReq
	if !readJSON(w, r, &q, 1<<16) {
		return
	}
	q.Name, q.URL = strings.TrimSpace(q.Name), strings.TrimSpace(q.URL)
	if q.Kind == "" {
		q.Kind = "feed"
	}
	if _, ok := adapters[q.Kind]; !ok {
		writeErr(w, 400, "unknown kind (use feed, html, blacknet3d, vyral or metodo3d)")
		return
	}
	if _, err := checkHTTP(q.URL); err != nil || q.Name == "" {
		writeErr(w, 400, "name and an http(s) URL are required")
		return
	}
	var id int
	if err := a.pool.QueryRow(r.Context(), `INSERT INTO source(name,url,kind,description) VALUES ($1,$2,$3,$4) RETURNING id`, q.Name, q.URL, q.Kind, q.Description).Scan(&id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"id": id})
}

// DELETE /api/admin/sources/{id}[?force=1]: removes the source with its models, mappings and catalog rows.
// Refused (409) when some of its models are in the catalog, unless force=1.
func (a *App) deleteSource(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, 400, "bad id")
		return
	}
	ctx := r.Context()
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback(ctx)
	var inCatalog int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM catalog c JOIN model m ON m.id=c.model_id WHERE m.source_id=$1`, id).Scan(&inCatalog); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if inCatalog > 0 && r.URL.Query().Get("force") != "1" {
		writeJSON(w, 409, map[string]any{"error": "the source has models in the catalog; confirm to delete them too", "inCatalog": inCatalog})
		return
	}
	if _, err := tx.Exec(ctx, `DELETE FROM catalog WHERE model_id IN (SELECT id FROM model WHERE source_id=$1)`, id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	tag, err := tx.Exec(ctx, `DELETE FROM source WHERE id=$1`, id) // models and category_map go by ON DELETE CASCADE
	if err != nil || tag.RowsAffected() == 0 {
		writeErr(w, 404, "source not found")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "removedFromCatalog": inCatalog})
}

func (a *App) patchSource(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	var q sourceReq
	if !ok || !readJSON(w, r, &q, 1<<16) {
		return
	}
	if q.URL != "" {
		if _, err := checkHTTP(q.URL); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
	}
	if q.Kind != "" {
		if _, ok := adapters[q.Kind]; !ok {
			writeErr(w, 400, "unknown kind (use feed, html, blacknet3d, vyral or metodo3d)")
			return
		}
	}
	// The source code (its id) never changes; only these fields can be edited (kind: fixes a source added with the wrong one).
	tag, err := a.pool.Exec(r.Context(), `UPDATE source SET name=COALESCE(NULLIF($2,''),name), url=COALESCE(NULLIF($3,''),url),
		description=CASE WHEN $4::text IS NULL OR $4='' THEN description ELSE $4 END, enabled=COALESCE($5,enabled), kind=COALESCE(NULLIF($6,''),kind) WHERE id=$1`,
		id, q.Name, q.URL, q.Description, q.Enabled, q.Kind)
	if err != nil || tag.RowsAffected() == 0 {
		writeErr(w, 404, "source not found")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- generic categories and the source -> generic mapping ----

func (a *App) listCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := a.pool.Query(r.Context(), `SELECT c.id, c.code, c.slug, c.title, c.enabled, c.last_number FROM category c ORDER BY c.code`)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, code, last int
		var slug, title string
		var en bool
		rows.Scan(&id, &code, &slug, &title, &en, &last)
		out = append(out, map[string]any{"id": id, "code": code, "slug": slug, "title": title, "enabled": en, "models": last})
	}
	writeJSON(w, 200, out)
}

func (a *App) createCategory(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Title string `json:"title"`
	}
	if !readJSON(w, r, &q, 1<<12) {
		return
	}
	id, err := a.ensureCategory(r, strings.TrimSpace(q.Title))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"id": id})
}

// ensureCategory returns the generic category with this title, creating it with the next category code.
func (a *App) ensureCategory(r *http.Request, title string) (int, error) {
	slug := slugify(title)
	if slug == "" {
		return 0, errors.New("the title is required")
	}
	var id int
	err := a.pool.QueryRow(r.Context(), `
		WITH lock AS (SELECT pg_advisory_xact_lock(7001))
		INSERT INTO category(code, slug, title) SELECT COALESCE(MAX(code),0)+1, $1, $2 FROM category, lock
		ON CONFLICT (slug) DO UPDATE SET slug=EXCLUDED.slug RETURNING id`, slug, title).Scan(&id)
	return id, err
}

// GET /api/admin/sources/{id}/categories: the categories of one source with their mapping.
func (a *App) sourceCategories(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, 400, "bad id")
		return
	}
	rows, err := a.pool.Query(r.Context(), `
		SELECT m.category_key, min(m.source_category), count(*), count(*) FILTER (WHERE m.created_run = s.last_run_id),
		       count(*) FILTER (WHERE m.status='discontinued'), cm.category_id, c.title, c.enabled, count(*) FILTER (WHERE m.category_id IS NULL)
		FROM model m JOIN source s ON s.id=m.source_id
		LEFT JOIN category_map cm ON cm.source_id=m.source_id AND cm.source_key=m.category_key
		LEFT JOIN category c ON c.id=cm.category_id
		WHERE m.source_id=$1 GROUP BY m.category_key, cm.category_id, c.title, c.enabled ORDER BY min(m.source_category)`, id)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var key, name string
		var total, news, disc int
		var catID *int
		var catTitle *string
		var catEn *bool
		var noCat int
		rows.Scan(&key, &name, &total, &news, &disc, &catID, &catTitle, &catEn, &noCat)
		out = append(out, map[string]any{"key": key, "name": name, "models": total, "new": news, "discontinued": disc, "categoryId": catID, "categoryTitle": catTitle, "categoryEnabled": catEn, "unmapped": noCat})
	}
	writeJSON(w, 200, out)
}

// PUT /api/admin/category-map {sourceId, key, categoryId}
// Maps (or re-maps) one source category. Models that are not in the catalog yet get the new category and a new code;
// if any of them is already in the catalog the change is refused (its code is already in use).
func (a *App) putCategoryMap(w http.ResponseWriter, r *http.Request) {
	var q struct {
		SourceID   int    `json:"sourceId"`
		Key        string `json:"key"`
		CategoryID int    `json:"categoryId"`
	}
	if !readJSON(w, r, &q, 1<<12) {
		return
	}
	if err := a.mapCategory(r, q.SourceID, q.Key, q.CategoryID); err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) mapCategory(r *http.Request, sourceID int, key string, categoryID int) error {
	ctx := r.Context()
	if err := a.mapCategoryRows(ctx, sourceID, key, categoryID); err != nil {
		return err
	}
	return a.numberSource(ctx, sourceID)
}

func (a *App) mapCategoryRows(ctx context.Context, sourceID int, key string, categoryID int) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var inCatalog int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM model m JOIN catalog c ON c.model_id=m.id
		WHERE m.source_id=$1 AND m.category_key=$2 AND m.category_id IS DISTINCT FROM $3 AND NOT m.category_locked`, sourceID, key, categoryID).Scan(&inCatalog); err != nil {
		return err
	}
	if inCatalog > 0 {
		return errors.New("some models of this category are already in the catalog; their codes cannot change")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO category_map(source_id, source_key, category_id) VALUES ($1,$2,$3)
		ON CONFLICT (source_id, source_key) DO UPDATE SET category_id=EXCLUDED.category_id`, sourceID, key, categoryID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE model SET category_id=$3, model_number=NULL, code=NULL
		WHERE source_id=$1 AND category_key=$2 AND category_id IS DISTINCT FROM $3 AND NOT category_locked`, sourceID, key, categoryID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// autoMapSource applies the keyword rules (classify.go) to what has no generic category yet:
//  1. a source category whose own name is specific ("abejas", "pokemon") is mapped as a whole (category_map);
//  2. models left over (generic buckets like "otros modelos") get a category from their own name;
//  3. what no rule recognises stays unmapped, and gets no code until mapped by hand.
//
// Models that already have a category are never touched. Numbers are handed out at the end.
type autoResult struct {
	Mapped   int `json:"mapped"`   // source categories mapped as a whole
	ByName   int `json:"byName"`   // models categorised one by one from their name
	Unmapped int `json:"unmapped"` // models of the source still without category
}

func (a *App) autoMapSource(ctx context.Context, sourceID int) (autoResult, error) {
	var res autoResult
	rows, err := a.pool.Query(ctx, `SELECT m.category_key, min(m.source_category) FROM model m
		WHERE m.source_id=$1 AND m.category_id IS NULL GROUP BY m.category_key`, sourceID)
	if err != nil {
		return res, err
	}
	type kv struct {
		key  string
		code int
	}
	var todo []kv
	for rows.Next() {
		var key, name string
		rows.Scan(&key, &name)
		if c := matchCategory(name); c != 0 {
			todo = append(todo, kv{key, c})
		}
	}
	rows.Close()
	for _, x := range todo {
		if _, err := a.pool.Exec(ctx, `WITH c AS (SELECT id FROM category WHERE code=$3),
			mp AS (INSERT INTO category_map(source_id, source_key, category_id) SELECT $1,$2,id FROM c
			       ON CONFLICT (source_id, source_key) DO NOTHING)
			UPDATE model SET category_id=(SELECT id FROM c) WHERE source_id=$1 AND category_key=$2 AND category_id IS NULL`,
			sourceID, x.key, x.code); err != nil {
			return res, err
		}
		res.Mapped++
	}
	rows, err = a.pool.Query(ctx, `SELECT id, name FROM model WHERE source_id=$1 AND category_id IS NULL`, sourceID)
	if err != nil {
		return res, err
	}
	var ids []int64
	var codes []int32
	for rows.Next() {
		var id int64
		var name string
		rows.Scan(&id, &name)
		if c := matchCategory(name); c != 0 {
			ids = append(ids, id)
			codes = append(codes, int32(c))
		}
	}
	rows.Close()
	if len(ids) > 0 {
		if _, err := a.pool.Exec(ctx, `UPDATE model SET category_id=c.id FROM unnest($1::bigint[], $2::int[]) AS t(id, code)
			JOIN category c ON c.code=t.code WHERE model.id=t.id`, ids, codes); err != nil {
			return res, err
		}
	}
	res.ByName = len(ids)
	if err := a.numberSource(ctx, sourceID); err != nil {
		return res, err
	}
	a.pool.QueryRow(ctx, `SELECT count(*) FROM model WHERE source_id=$1 AND category_id IS NULL`, sourceID).Scan(&res.Unmapped)
	return res, nil
}

// POST /api/admin/category-map/auto {sourceId}: runs the keyword rules for one source (see autoMapSource).
func (a *App) autoMap(w http.ResponseWriter, r *http.Request) {
	var q struct {
		SourceID int `json:"sourceId"`
	}
	if !readJSON(w, r, &q, 1<<12) {
		return
	}
	res, err := a.autoMapSource(r.Context(), q.SourceID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, res)
}

// ---- models ----

// GET /api/admin/sources/{id}/models: every model of a source (the UI groups them by category).
func (a *App) sourceModels(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, 400, "bad id")
		return
	}
	rows, err := a.pool.Query(r.Context(), `
		SELECT m.id, m.category_key, m.source_category, m.name, COALESCE(m.code,''), m.license, m.license_evidence, m.license_locked, m.enabled, m.product_type, m.tags, COALESCE(cat.title,''), m.category_id, m.category_locked,
		       m.stl_url, m.image_url, m.page_url, m.status, COALESCE(m.created_run = s.last_run_id, false), (c.code IS NOT NULL)
		FROM model m JOIN source s ON s.id=m.source_id LEFT JOIN catalog c ON c.model_id=m.id LEFT JOIN category cat ON cat.id=m.category_id
		WHERE m.source_id=$1 ORDER BY m.category_key, m.name_key`, id)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var mid int64
		var ck, cat, name, code, lic, ev, stl, img, page, status, ptype, ctitle string
		var tags []string
		var locked, isNew, inCat, en, catLocked bool
		var catID *int
		if err := rows.Scan(&mid, &ck, &cat, &name, &code, &lic, &ev, &locked, &en, &ptype, &tags, &ctitle, &catID, &catLocked, &stl, &img, &page, &status, &isNew, &inCat); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		out = append(out, map[string]any{"id": mid, "categoryKey": ck, "category": cat, "name": name, "code": code, "license": lic,
			"licenseEvidence": ev, "licenseLocked": locked, "enabled": en, "productType": ptype, "tags": tags, "categoryTitle": ctitle, "categoryId": catID, "categoryLocked": catLocked, "stlUrl": stl, "imageUrl": img, "pageUrl": page,
			"status": status, "new": isNew, "inCatalog": inCat})
	}
	writeJSON(w, 200, out)
}

// PATCH /api/admin/models/{id} {enabled?, license?, productType?}: manual state that syncs never change.
// A non-empty productType is locked (syncs keep it); an empty one unlocks it and the next sync detects it again.
// A license edit also locks the license; enabled wins over the license for public visibility.
func (a *App) patchModel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	var q struct {
		Enabled     *bool   `json:"enabled"`
		License     *string `json:"license"`
		ProductType *string `json:"productType"`
		CategoryID  *int    `json:"categoryId"`
	}
	if !ok || !readJSON(w, r, &q, 1<<12) {
		return
	}
	if q.Enabled == nil && q.License == nil && q.ProductType == nil && q.CategoryID == nil {
		writeErr(w, 400, "send enabled, license, productType and/or categoryId")
		return
	}
	if q.CategoryID != nil {
		res, err := a.setModelCategory(r.Context(), []int64{id}, *q.CategoryID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		if res.Refused > 0 {
			writeErr(w, 409, "the model is already in the catalog; its code cannot change")
			return
		}
		if q.Enabled == nil && q.License == nil && q.ProductType == nil {
			writeJSON(w, 200, map[string]bool{"ok": true})
			return
		}
	}
	if q.ProductType != nil {
		t := strings.TrimSpace(*q.ProductType)
		if len(t) > 40 {
			writeErr(w, 400, "productType is too long")
			return
		}
		q.ProductType = &t
	}
	if q.License != nil && *q.License != LicCOM && *q.License != LicNotCOM && *q.License != LicNotSet {
		writeErr(w, 400, "license must be Com, NotCom or NotSet")
		return
	}
	tag, err := a.pool.Exec(r.Context(), `UPDATE model SET enabled=COALESCE($2, enabled),
		license=COALESCE($3, license),
		license_locked = license_locked OR $3::text IS NOT NULL,
		license_evidence = CASE WHEN $3::text IS NOT NULL THEN 'set by hand' ELSE license_evidence END,
		product_type = COALESCE($4, product_type),
		product_type_locked = CASE WHEN $4::text IS NULL THEN product_type_locked ELSE $4 <> '' END
		WHERE id=$1`, id, q.Enabled, q.License, q.ProductType)
	if err != nil || tag.RowsAffected() == 0 {
		writeErr(w, 404, "model not found")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// PATCH /api/admin/categories/{id} {enabled}: hides / shows a whole generic category on the site.
func (a *App) patchCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	var q struct {
		Enabled *bool `json:"enabled"`
	}
	if !ok || !readJSON(w, r, &q, 1<<10) || q.Enabled == nil {
		if ok && q.Enabled == nil {
			writeErr(w, 400, "enabled is required")
		}
		return
	}
	tag, err := a.pool.Exec(r.Context(), `UPDATE category SET enabled=$2 WHERE id=$1`, id, *q.Enabled)
	if err != nil || tag.RowsAffected() == 0 {
		writeErr(w, 404, "category not found")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// setModelCategory assigns a generic category by hand: the model gets a new number in that category (its code
// changes) and category_locked, so syncs, keyword rules and category maps never override it. Models already in
// the catalog are refused (their code is in use). Returns how many were updated / refused.
type setCatResult struct {
	Updated int `json:"updated"`
	Refused int `json:"refused"`
}

func (a *App) setModelCategory(ctx context.Context, ids []int64, categoryID int) (setCatResult, error) {
	var res setCatResult
	var exists bool
	if err := a.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM category WHERE id=$1)`, categoryID).Scan(&exists); err != nil || !exists {
		return res, errors.New("unknown category")
	}
	rows, err := a.pool.Query(ctx, `WITH ok AS (
		UPDATE model m SET category_id=$2, model_number=NULL, code=NULL, category_locked=true
		WHERE m.id = ANY($1) AND NOT EXISTS (SELECT 1 FROM catalog c WHERE c.model_id=m.id)
		RETURNING m.source_id)
		SELECT DISTINCT source_id FROM ok`, ids, categoryID)
	if err != nil {
		return res, err
	}
	var sources []int
	for rows.Next() {
		var sid int
		rows.Scan(&sid)
		sources = append(sources, sid)
	}
	rows.Close()
	a.pool.QueryRow(ctx, `SELECT count(*) FROM model m JOIN catalog c ON c.model_id=m.id WHERE m.id = ANY($1)`, ids).Scan(&res.Refused)
	res.Updated = len(ids) - res.Refused
	for _, sid := range sources {
		if err := a.numberSource(ctx, sid); err != nil {
			return res, err
		}
	}
	return res, nil
}

// POST /api/admin/models/categorize {ids:[...], categoryId}: bulk manual category (see setModelCategory).
func (a *App) categorizeModels(w http.ResponseWriter, r *http.Request) {
	var q struct {
		IDs        []int64 `json:"ids"`
		CategoryID int     `json:"categoryId"`
	}
	if !readJSON(w, r, &q, 1<<20) {
		return
	}
	if len(q.IDs) == 0 || len(q.IDs) > 5000 || q.CategoryID <= 0 {
		writeErr(w, 400, "send 1-5000 ids and a categoryId")
		return
	}
	res, err := a.setModelCategory(r.Context(), q.IDs, q.CategoryID)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, res)
}

// ---- catalog ----

// POST /api/admin/catalog/promote {sourceIds?}: one transaction that adds to the catalog the active
// models (with a code) that are not there yet and removes the catalog rows whose model is Discontinued.
// Everything else in the catalog is untouched. Responds {added, removed}.
func (a *App) promote(w http.ResponseWriter, r *http.Request) {
	var q struct {
		SourceIDs []int `json:"sourceIds"`
	}
	if r.ContentLength > 0 && !readJSON(w, r, &q, 1<<16) {
		return
	}
	tx, err := a.pool.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback(r.Context())
	added, err := tx.Exec(r.Context(), `INSERT INTO catalog(code, model_id)
		SELECT m.code, m.id FROM model m WHERE m.code IS NOT NULL AND m.status='active'
		  AND (COALESCE(cardinality($1::int[]),0) = 0 OR m.source_id = ANY($1))
		ON CONFLICT DO NOTHING`, q.SourceIDs)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	removed, err := tx.Exec(r.Context(), `DELETE FROM catalog c USING model m
		WHERE m.id = c.model_id AND m.status='discontinued'
		  AND (COALESCE(cardinality($1::int[]),0) = 0 OR m.source_id = ANY($1))`, q.SourceIDs)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]int64{"added": added.RowsAffected(), "removed": removed.RowsAffected()})
}

var codeZeros = regexp.MustCompile(`(^|[^0-9])0+([0-9])`)

// normCode lowercases a vtx code and drops zero padding, so vtx1-001-001 finds vtx1-1-1 (and the reverse).
func normCode(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	for {
		n := codeZeros.ReplaceAllString(s, "$1$2")
		if n == s {
			return s
		}
		s = n
	}
}

var fullCodeRe = regexp.MustCompile(`^vtx\d*-\d+-\d+$`)

// fullCode returns the normalised code when q is a complete vtx code (vtx1-003-001 == VTX1-3-1), else "".
func fullCode(q string) string {
	n := normCode(q)
	if fullCodeRe.MatchString(n) {
		return n
	}
	return ""
}

// likePattern turns a search text into a safe ILIKE pattern (%, _ and \ are escaped).
func likePattern(q string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(q) + "%"
}

// GET /api/admin/catalog?q=&category=<code>&type=&page=1&pageSize=50: one page of the catalog (admin view, any license).
// &license=Com|NotCom|NotSet&status=active|discontinued. q is a substring search (LIKE '%text%') over name_key
// (so case and accents do not matter: normKey on the term), the Vortex Code and the tags. The answer also carries the
// distinct categories and types, so the UI can fill its filters without loading the whole table.
func (a *App) adminCatalog(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	page, _ := strconv.Atoi(qs.Get("page"))
	size, _ := strconv.Atoi(qs.Get("pageSize"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 50
	}
	catCode, _ := strconv.Atoi(qs.Get("category"))
	where := `WHERE ($7::text <> '' AND regexp_replace(lower(c.code), '(^|[^0-9])0+([0-9])', '\1\2', 'g') = $7) OR ($7::text = '' AND ($1::text = '' OR m.name_key LIKE $1 OR c.code LIKE $1 OR regexp_replace(lower(c.code), '(^|[^0-9])0+([0-9])', '\1\2', 'g') LIKE $6 OR EXISTS (SELECT 1 FROM unnest(m.tags) t WHERE t LIKE $1)))
		AND ($2::int = 0 OR cat.code = $2) AND ($3::text = '' OR m.product_type = $3)
		AND ($4::text = '' OR m.license = $4) AND ($5::text = '' OR m.status = $5)`
	args := []any{likePattern(normKey(qs.Get("q"))), catCode, qs.Get("type"), qs.Get("license"), qs.Get("status"), likePattern(normCode(qs.Get("q"))), fullCode(qs.Get("q"))}
	show, err := a.loadShow(r)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var total int
	from := `FROM catalog c JOIN model m ON m.id=c.model_id JOIN category cat ON cat.id=m.category_id JOIN source s ON s.id=m.source_id `
	if err := a.pool.QueryRow(r.Context(), `SELECT count(*) `+from+where, args...).Scan(&total); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	rows, err := a.pool.Query(r.Context(), `
		SELECT c.code, m.name, cat.title, s.name, m.license, m.status, c.enabled, m.image_url, m.enabled, cat.enabled, cat.code, m.product_type, m.tags, m.stl_url, m.page_url `+from+where+`
		ORDER BY cat.code, m.model_number LIMIT $8 OFFSET $9`, append(args, size, (page-1)*size)...)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var code, name, cat, src, lic, status, img string
		var en, men, cen bool
		var ccode int
		var ptype, stl, page string
		var tags []string
		rows.Scan(&code, &name, &cat, &src, &lic, &status, &en, &img, &men, &cen, &ccode, &ptype, &tags, &stl, &page)
		// stlUrl / pageUrl are admin-only (never in the public /api/catalog): the browser opens them with its own session on the source site.
		out = append(out, map[string]any{"code": code, "name": name, "category": cat, "source": src, "license": lic, "status": status, "enabled": en, "imageUrl": img, "stlUrl": stl, "pageUrl": page,
			"categoryCode": ccode, "productType": ptype, "tags": tags, "modelEnabled": men, "categoryEnabled": cen, "visible": publiclyVisible(show, lic, status, men, en, cen)})
	}
	rows.Close()
	cats := []map[string]any{}
	crow, _ := a.pool.Query(r.Context(), `SELECT code, title FROM category ORDER BY code`)
	if crow != nil {
		for crow.Next() {
			var code int
			var title string
			crow.Scan(&code, &title)
			cats = append(cats, map[string]any{"code": code, "title": title})
		}
		crow.Close()
	}
	types := []string{}
	trow, _ := a.pool.Query(r.Context(), `SELECT DISTINCT m.product_type FROM catalog c JOIN model m ON m.id=c.model_id WHERE m.product_type <> '' ORDER BY 1`)
	if trow != nil {
		for trow.Next() {
			var t string
			trow.Scan(&t)
			types = append(types, t)
		}
		trow.Close()
	}
	writeJSON(w, 200, map[string]any{"total": total, "page": page, "pageSize": size, "rows": out, "categories": cats, "types": types})
}

func (a *App) patchCatalog(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Enabled bool `json:"enabled"`
	}
	if !readJSON(w, r, &q, 1<<10) {
		return
	}
	tag, err := a.pool.Exec(r.Context(), `UPDATE catalog SET enabled=$2 WHERE code=$1`, r.PathValue("code"), q.Enabled)
	if err != nil || tag.RowsAffected() == 0 {
		writeErr(w, 404, "not in the catalog")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// GET /api/catalog (public). Only what the site may show: catalog row, model and category enabled (manual switches, they win over the license), active, license among those switched on in the show settings (Com only by default; see publiclyVisible).
// The STL URL is never public.
// Optional filters: ?category=<code or slug>&type=<product type, case and accent insensitive>.
func (a *App) publicCatalog(w http.ResponseWriter, r *http.Request) {
	catCode, _ := strconv.Atoi(r.URL.Query().Get("category"))
	catSlug := slugify(r.URL.Query().Get("category"))
	ptype := normKey(r.URL.Query().Get("type"))
	show, err := a.loadShow(r)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	rows, err := a.pool.Query(r.Context(), `
		SELECT cat.code, cat.title, m.code, m.name, m.image_url, m.page_url, m.product_type, m.tags
		FROM catalog c JOIN model m ON m.id=c.model_id JOIN category cat ON cat.id=m.category_id
		WHERE c.enabled AND cat.enabled AND m.enabled AND m.status='active' AND m.license = ANY($5::text[])
		  AND ($1::text = '' OR cat.code = $2 OR cat.slug = $3)
		  AND ($4::text = '' OR translate(lower(m.product_type), 'áéíóúñ', 'aeioun') = $4)
		ORDER BY cat.code, m.model_number`, r.URL.Query().Get("category"), catCode, catSlug, ptype, show.shownLicenses())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	cats := []map[string]any{}
	var cur map[string]any
	last := -1
	for rows.Next() {
		var ccode int
		var ctitle, code, name, img, page, ptype string
		var tags []string
		rows.Scan(&ccode, &ctitle, &code, &name, &img, &page, &ptype, &tags)
		if ccode != last {
			cur = map[string]any{"code": ccode, "title": ctitle, "models": []map[string]any{}}
			cats = append(cats, cur)
			last = ccode
		}
		cur["models"] = append(cur["models"].([]map[string]any), map[string]any{"code": code, "name": name, "imageUrl": img, "pageUrl": page, "productType": ptype, "tags": tags})
	}
	writeJSON(w, 200, map[string]any{"categories": cats})
}
