package main

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"
)

// srcProgress is what the UI polls while a sync runs.
type srcProgress struct {
	SourceID     int    `json:"sourceId"`
	Name         string `json:"name"`
	State        string `json:"state"` // pending | reading | saving | done | error
	Fetched      int    `json:"fetched"`
	New          int    `json:"new"`
	Reactivated  int    `json:"reactivated"`
	Discontinued int    `json:"discontinued"`
	Unmapped     int    `json:"unmapped"` // models of this source still without a generic category
	Duplicates   int    `json:"duplicates"`
	Error        string `json:"error,omitempty"`
}

type syncView struct {
	Running  bool           `json:"running"`
	RunID    int64          `json:"runId"`
	Started  time.Time      `json:"started"`
	Finished *time.Time     `json:"finished,omitempty"`
	Sources  []*srcProgress `json:"sources"`
}

type syncState struct {
	mu       sync.Mutex
	Running  bool           `json:"running"`
	RunID    int64          `json:"runId"`
	Started  time.Time      `json:"started"`
	Finished *time.Time     `json:"finished,omitempty"`
	Sources  []*srcProgress `json:"sources"`
}

func (s *syncState) snapshot() syncView {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := syncView{Running: s.Running, RunID: s.RunID, Started: s.Started, Finished: s.Finished}
	for _, p := range s.Sources {
		c := *p
		cp.Sources = append(cp.Sources, &c)
	}
	return cp
}

func (s *syncState) update(p *srcProgress, f func(*srcProgress)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(p)
}

// POST /api/admin/sync {"sourceIds":[1,2]}  (empty = every enabled source). Returns at once; poll /api/admin/sync/status.
func (a *App) startSync(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SourceIDs []int `json:"sourceIds"`
	}
	if r.ContentLength > 0 && !readJSON(w, r, &req, 1<<16) {
		return
	}
	a.sync.mu.Lock()
	if a.sync.Running {
		a.sync.mu.Unlock()
		writeErr(w, 409, "a sync is already running")
		return
	}
	a.sync.Running = true
	a.sync.mu.Unlock()

	rows, err := a.pool.Query(r.Context(), `SELECT id, name, url, kind, description, enabled FROM source WHERE enabled ORDER BY id`)
	if err != nil {
		a.finishSync()
		writeErr(w, 500, err.Error())
		return
	}
	var srcs []Source
	for rows.Next() {
		var s Source
		if err := rows.Scan(&s.ID, &s.Name, &s.URL, &s.Kind, &s.Description, &s.Enabled); err == nil {
			srcs = append(srcs, s)
		}
	}
	rows.Close()
	if len(req.SourceIDs) > 0 {
		want := map[int]bool{}
		for _, id := range req.SourceIDs {
			want[id] = true
		}
		kept := srcs[:0]
		for _, s := range srcs {
			if want[s.ID] {
				kept = append(kept, s)
			}
		}
		srcs = kept
	}
	if len(srcs) == 0 {
		a.finishSync()
		writeErr(w, 400, "there are no enabled sources to sync")
		return
	}
	var runID int64
	if err := a.pool.QueryRow(r.Context(), `INSERT INTO sync_run DEFAULT VALUES RETURNING id`).Scan(&runID); err != nil {
		a.finishSync()
		writeErr(w, 500, err.Error())
		return
	}
	a.sync.mu.Lock()
	a.sync.RunID, a.sync.Started, a.sync.Finished, a.sync.Sources = runID, time.Now(), nil, nil
	progress := make([]*srcProgress, len(srcs))
	for i, s := range srcs {
		progress[i] = &srcProgress{SourceID: s.ID, Name: s.Name, State: "pending"}
	}
	a.sync.Sources = progress
	a.sync.mu.Unlock()

	go a.runSync(runID, srcs, progress)
	writeJSON(w, 202, map[string]any{"runId": runID})
}

func (a *App) finishSync() {
	a.sync.mu.Lock()
	now := time.Now()
	a.sync.Running, a.sync.Finished = false, &now
	a.sync.mu.Unlock()
}

func (a *App) syncStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, a.sync.snapshot())
}

// runSync reads every source at the same time (sources are independent), each one in its own goroutine.
func (a *App) runSync(runID int64, srcs []Source, progress []*srcProgress) {
	defer a.finishSync()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	var g errgroup.Group
	g.SetLimit(8)
	for i := range srcs {
		src, p := srcs[i], progress[i]
		g.Go(func() error {
			if err := a.syncSource(ctx, runID, src, p); err != nil {
				a.sync.update(p, func(p *srcProgress) { p.State, p.Error = "error", err.Error() })
				a.pool.Exec(ctx, `UPDATE source SET last_error=$2 WHERE id=$1`, src.ID, err.Error())
			}
			return nil
		})
	}
	g.Wait()
	snap := a.sync.snapshot()
	a.pool.Exec(ctx, `UPDATE sync_run SET finished_at=now(), summary=$2 WHERE id=$1`, runID, map[string]any{"sources": snap.Sources})
}

func (a *App) syncSource(ctx context.Context, runID int64, src Source, p *srcProgress) error {
	ad, ok := adapters[src.Kind]
	if !ok {
		return fmt.Errorf("unknown source kind %q", src.Kind)
	}
	a.sync.update(p, func(p *srcProgress) { p.State = "reading" })
	raws, err := ad(ctx, src)
	if err != nil {
		return fmt.Errorf("reading %s: %w", src.URL, err)
	}
	if len(raws) == 0 {
		// An empty answer is far more likely a broken source than "everything was removed": keep the data.
		return fmt.Errorf("the source returned no models; nothing was changed")
	}
	a.sync.update(p, func(p *srcProgress) { p.State, p.Fetched = "saving", len(raws) })

	st, err := a.saveSource(ctx, runID, src, raws)
	if err != nil {
		return err
	}
	// New models get a generic category from the keyword rules (what cannot be guessed stays unmapped), then
	// numbers are handed out category by category in ascending order, so two sources that share a category
	// never wait for each other in a cycle.
	if _, err := a.autoMapSource(ctx, src.ID); err != nil {
		return err
	}
	if err := a.numberSource(ctx, src.ID); err != nil {
		return err
	}
	var unmapped int
	a.pool.QueryRow(ctx, `SELECT count(*) FROM model WHERE source_id=$1 AND category_id IS NULL AND status='active'`, src.ID).Scan(&unmapped)
	a.sync.update(p, func(p *srcProgress) {
		p.State, p.New, p.Reactivated, p.Discontinued, p.Duplicates, p.Unmapped = "done", st.new, st.reactivated, st.discontinued, st.dups, unmapped
	})
	_, err = a.pool.Exec(ctx, `UPDATE source SET last_run_id=$2, last_sync_at=now(), last_error='' WHERE id=$1`, src.ID, runID)
	return err
}

type saveStats struct{ new, reactivated, discontinued, dups int }

func (a *App) saveSource(ctx context.Context, runID int64, src Source, raws []RawModel) (saveStats, error) {
	var st saveStats
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return st, err
	}
	defer tx.Rollback(ctx)

	// existing models of this source, by (category key, name key)
	type exist struct {
		id     int64
		status string
	}
	existing := map[[2]string]exist{}
	rows, err := tx.Query(ctx, `SELECT id, category_key, name_key, status FROM model WHERE source_id=$1`, src.ID)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var e exist
		var ck, nk string
		if err := rows.Scan(&e.id, &ck, &nk, &e.status); err != nil {
			rows.Close()
			return st, err
		}
		existing[[2]string{ck, nk}] = e
	}
	rows.Close()

	// category mapping known for this source + generic categories by slug (automatic mapping when the slugs agree)
	cmap := map[string]int{}
	rows, err = tx.Query(ctx, `SELECT source_key, category_id FROM category_map WHERE source_id=$1`, src.ID)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var k string
		var id int
		rows.Scan(&k, &id)
		cmap[k] = id
	}
	rows.Close()
	bySlug := map[string]int{}
	rows, err = tx.Query(ctx, `SELECT slug, id FROM category`)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var s string
		var id int
		rows.Scan(&s, &id)
		bySlug[s] = id
	}
	rows.Close()

	seen := map[[2]string]bool{}
	for _, r := range raws {
		name := normSpaces(r.Name)
		if name == "" {
			continue
		}
		cat := normSpaces(r.Category)
		if cat == "" {
			cat = "uncategorised"
		}
		ck, nk := normKey(cat), normKey(name)
		key := [2]string{ck, nk}
		if seen[key] {
			st.dups++
			continue
		}
		seen[key] = true
		lic, evidence := classify(r)
		extra := r.Extra
		if extra == nil {
			extra = map[string]any{}
		}
		if e, ok := existing[key]; ok {
			if e.status == "discontinued" {
				st.reactivated++
			}
			_, err = tx.Exec(ctx, `UPDATE model SET source_category=$2, name=$3, source_ref=$4,
				license = CASE WHEN license_locked THEN license ELSE $5 END,
				license_evidence = CASE WHEN license_locked THEN license_evidence ELSE $6 END,
				stl_url=$7, image_url=$8, page_url=$9, extra=$10, status='active', last_run=$11, last_seen=now(),
				product_type = CASE WHEN product_type_locked THEN product_type ELSE $12 END, tags=$13
				WHERE id=$1`, e.id, cat, name, r.Ref, lic, evidence, r.STLURL, r.ImageURL, r.PageURL, extra, runID,
				detectProductType(name, cat), buildTags(cat, name))
		} else {
			st.new++
			if _, ok := cmap[ck]; !ok {
				if id, ok := bySlug[slugify(cat)]; ok {
					if _, err = tx.Exec(ctx, `INSERT INTO category_map(source_id, source_key, category_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, src.ID, ck, id); err != nil {
						return st, err
					}
					cmap[ck] = id
				}
			}
			var catID *int
			if id, ok := cmap[ck]; ok {
				catID = &id
			}
			_, err = tx.Exec(ctx, `INSERT INTO model(source_id, source_category, category_key, name, name_key, source_ref, category_id,
				license, license_evidence, stl_url, image_url, page_url, extra, created_run, last_run, product_type, tags)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$14,$15,$16)`,
				src.ID, cat, ck, name, nk, r.Ref, catID, lic, evidence, r.STLURL, r.ImageURL, r.PageURL, extra, runID,
				detectProductType(name, cat), buildTags(cat, name))
		}
		if err != nil {
			return st, fmt.Errorf("saving %q: %w", name, err)
		}
	}
	tag, err := tx.Exec(ctx, `UPDATE model SET status='discontinued' WHERE source_id=$1 AND status='active' AND last_run IS DISTINCT FROM $2`, src.ID, runID)
	if err != nil {
		return st, err
	}
	st.discontinued = int(tag.RowsAffected())
	return st, tx.Commit(ctx)
}

func normSpaces(s string) string { return spaces.ReplaceAllString(strings.TrimSpace(s), " ") }

// numberSource hands out model numbers to the models of one source that already have a category but no number.
func (a *App) numberSource(ctx context.Context, sourceID int) error {
	rows, err := a.pool.Query(ctx, `SELECT DISTINCT category_id FROM model WHERE source_id=$1 AND category_id IS NOT NULL AND model_number IS NULL`, sourceID)
	if err != nil {
		return err
	}
	var cats []int
	for rows.Next() {
		var id int
		rows.Scan(&id)
		cats = append(cats, id)
	}
	rows.Close()
	sort.Ints(cats)
	for _, c := range cats {
		if err := a.numberCategory(ctx, sourceID, c); err != nil {
			return err
		}
	}
	return nil
}

// numberCategory: one short transaction, the category row is locked while its counter moves.
func (a *App) numberCategory(ctx context.Context, sourceID, categoryID int) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var last, ccode int
	if err := tx.QueryRow(ctx, `SELECT last_number, code FROM category WHERE id=$1 FOR UPDATE`, categoryID).Scan(&last, &ccode); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id FROM model WHERE source_id=$1 AND category_id=$2 AND model_number IS NULL ORDER BY name_key, id`, sourceID, categoryID)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	b := &pgx.Batch{}
	for _, id := range ids {
		last++
		b.Queue(`UPDATE model SET model_number=$2, code=$3 WHERE id=$1`, id, last, formatVortexCode(sourceID, ccode, last))
	}
	b.Queue(`UPDATE category SET last_number=$2 WHERE id=$1`, categoryID, last)
	br := tx.SendBatch(ctx, b)
	for i := 0; i < b.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return err
		}
	}
	if err := br.Close(); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
