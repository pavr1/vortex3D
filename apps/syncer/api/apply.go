package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"
)

type ApplyRequest struct {
	Manifest
	Delete []DeleteRef `json:"delete"` // confirmed deletions (must also be delete candidates in the plan)
}

type ModelResult struct {
	Category string `json:"category"`
	Folder   string `json:"folder"`
	Action   string `json:"action"`
	Error    string `json:"error,omitempty"`
}

type ApplyResult struct {
	Models  []ModelResult `json:"models"`
	Deleted int           `json:"deleted"`
	Failed  int           `json:"failed"`
}

// POST /api/sync/plan: manifest -> plan.
func (a *App) planHandler(w http.ResponseWriter, r *http.Request) {
	var mf Manifest
	if !readJSON(w, r, &mf, 64<<20) {
		return
	}
	plan, err := a.makePlan(r.Context(), mf)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, plan)
}

func (a *App) makePlan(ctx context.Context, mf Manifest) (Plan, error) {
	st, err := loadState(ctx, a.pool)
	if err != nil {
		return Plan{}, err
	}
	return computePlan(st, mf, a.store.has), nil
}

// POST /api/sync/apply: apply the confirmed plan. The plan is recomputed here; the client is not trusted.
func (a *App) applyHandler(w http.ResponseWriter, r *http.Request) {
	var req ApplyRequest
	if !readJSON(w, r, &req, 64<<20) {
		return
	}
	if !a.applyMu.TryLock() {
		writeErr(w, 409, "another sync is running")
		return
	}
	defer a.applyMu.Unlock()
	ctx := r.Context()

	plan, err := a.makePlan(ctx, req.Manifest)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	for _, mp := range plan.Models {
		if (mp.Action == ActionCreate || mp.Action == ActionUpdate) && len(mp.Missing) > 0 {
			writeErr(w, 409, fmt.Sprintf("%s/%s still has %d file(s) not uploaded", mp.Category, mp.Folder, len(mp.Missing)))
			return
		}
	}

	res := ApplyResult{Models: []ModelResult{}}
	for _, mp := range plan.Models {
		mr := ModelResult{Category: mp.Category, Folder: mp.Folder, Action: mp.Action}
		switch mp.Action {
		case ActionError:
			mr.Error = strings.Join(mp.Errors, "; ")
			res.Failed++
		case ActionCreate, ActionUpdate:
			if err := a.applyModel(ctx, mp); err != nil {
				mr.Action, mr.Error = ActionError, err.Error()
				res.Failed++
			}
		}
		res.Models = append(res.Models, mr)
	}

	allowed := map[DeleteRef]bool{}
	for _, d := range plan.Deletes {
		allowed[d] = true
	}
	for _, d := range req.Delete {
		if !allowed[d] {
			continue
		}
		if err := a.deleteRef(ctx, d); err != nil {
			res.Failed++
			res.Models = append(res.Models, ModelResult{Category: d.Category, Folder: d.Folder, Action: "delete", Error: err.Error()})
			continue
		}
		res.Deleted++
	}
	writeJSON(w, 200, res)
}

func (a *App) applyModel(ctx context.Context, mp ModelPlan) (err error) {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var created []string // files written by this call: removed if the transaction fails
	defer func() {
		if err != nil {
			for _, k := range created {
				os.Remove(a.store.abs(k))
			}
		}
	}()

	// category
	catTitle := mp.catTitle
	hasTitle := catTitle != ""
	if !hasTitle {
		catTitle = mp.Category
	}
	var explicit *int
	if mp.catCode != 0 {
		explicit = &mp.catCode
	}
	var catID int64
	var catCode int
	err = tx.QueryRow(ctx, `INSERT INTO category(code, slug, title) VALUES (COALESCE($1, nextval('category_code_seq')), $2, $3)
		ON CONFLICT (slug) DO UPDATE SET title = CASE WHEN $4 THEN EXCLUDED.title ELSE category.title END, updated_at = now()
		RETURNING id, code`, explicit, mp.Category, catTitle, hasTitle).Scan(&catID, &catCode)
	if err != nil {
		return fmt.Errorf("category: %w", err)
	}
	if explicit != nil { // keep the sequence ahead of explicit codes
		if _, err = tx.Exec(ctx, `SELECT setval('category_code_seq', (SELECT COALESCE(MAX(code),1) FROM category))`); err != nil {
			return err
		}
	}

	// model
	number := mp.number
	if number == 0 {
		if err = tx.QueryRow(ctx, `SELECT COALESCE(MAX(model_number),0)+1 FROM model WHERE category_code=$1`, catCode).Scan(&number); err != nil {
			return err
		}
	}
	extra, _ := json.Marshal(mp.info.Extra)
	var lic, stlSrc *string
	if mp.info.License != "" {
		lic = &mp.info.License
	}
	if mp.info.STL != "" {
		stlSrc = &mp.info.STL
	}
	var modelID int64
	err = tx.QueryRow(ctx, `INSERT INTO model(category_id, category_code, model_number, folder_name, title, description, license_code, stl_source, extra, info_hash)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (category_id, folder_name) DO UPDATE SET model_number=EXCLUDED.model_number, title=EXCLUDED.title,
		  description=EXCLUDED.description, license_code=EXCLUDED.license_code, stl_source=EXCLUDED.stl_source,
		  extra=EXCLUDED.extra, info_hash=EXCLUDED.info_hash, updated_at=now()
		RETURNING id`, catID, catCode, number, mp.Folder, mp.Title, mp.info.Description, lic, stlSrc, extra, mp.mm.InfoHash).Scan(&modelID)
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}

	stale, err := a.syncImages(ctx, tx, modelID, mp.mm.Images, &created)
	if err != nil {
		return err
	}
	staleSTL, err := a.syncSTL(ctx, tx, modelID, mp.mm.STL, &created)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	for _, k := range append(stale, staleSTL...) { // after the commit: the new files already exist
		os.Remove(a.store.abs(k))
	}
	return nil
}

type imgRow struct {
	id         int64
	key, thumb string
}

func (a *App) syncImages(ctx context.Context, tx pgx.Tx, modelID int64, images []FileRef, created *[]string) (stale []string, err error) {
	rows, err := tx.Query(ctx, `SELECT id, sha256, storage_key, thumb_key FROM model_image WHERE model_id=$1`, modelID)
	if err != nil {
		return nil, err
	}
	existing := map[string]imgRow{}
	for rows.Next() {
		var r imgRow
		var sha string
		if err := rows.Scan(&r.id, &sha, &r.key, &r.thumb); err != nil {
			rows.Close()
			return nil, err
		}
		existing[sha] = r
	}
	rows.Close()

	// de-duplicate by content, keep order
	var order []string
	seen := map[string]bool{}
	for _, im := range images {
		if !seen[im.SHA256] {
			seen[im.SHA256] = true
			order = append(order, im.SHA256)
		}
	}

	type made struct{ key, thumb string }
	newFiles := map[string]made{}
	var toMake []string
	for _, sha := range order {
		if _, ok := existing[sha]; !ok {
			toMake = append(toMake, sha)
		}
	}
	results := make([]made, len(toMake))
	g, _ := errgroup.WithContext(ctx)
	g.SetLimit(runtime.NumCPU())
	for i, sha := range toMake {
		g.Go(func() error {
			k, t, err := a.store.processImage(sha, modelID)
			if err != nil {
				return fmt.Errorf("image %s: %w", sha[:8], err)
			}
			results[i] = made{k, t}
			return nil
		})
	}
	err = g.Wait()
	for i, sha := range toMake { // register what was written, even on error, so it gets cleaned up
		if results[i].key != "" {
			newFiles[sha] = results[i]
			*created = append(*created, results[i].key, results[i].thumb)
		}
	}
	if err != nil {
		return nil, err
	}

	keep := map[string]bool{}
	for pos, sha := range order {
		if r, ok := existing[sha]; ok {
			keep[r.key], keep[r.thumb] = true, true
			if _, err = tx.Exec(ctx, `UPDATE model_image SET position=$2, is_cover=$3 WHERE id=$1`, r.id, pos, pos == 0); err != nil {
				return nil, err
			}
			delete(existing, sha)
			continue
		}
		n := newFiles[sha]
		keep[n.key], keep[n.thumb] = true, true
		if _, err = tx.Exec(ctx, `INSERT INTO model_image(model_id, position, sha256, storage_key, thumb_key, is_cover) VALUES ($1,$2,$3,$4,$5,$6)`,
			modelID, pos, sha, n.key, n.thumb, pos == 0); err != nil {
			return nil, err
		}
	}
	for sha, r := range existing { // rows whose image is no longer in the folder
		if _, err = tx.Exec(ctx, `DELETE FROM model_image WHERE id=$1`, r.id); err != nil {
			return nil, err
		}
		_ = sha
		if !keep[r.key] {
			stale = append(stale, r.key)
		}
		if !keep[r.thumb] {
			stale = append(stale, r.thumb)
		}
	}
	return stale, nil
}

func (a *App) syncSTL(ctx context.Context, tx pgx.Tx, modelID int64, stl *FileRef, created *[]string) (stale []string, err error) {
	var id int64
	var sha, key string
	err = tx.QueryRow(ctx, `SELECT id, sha256, storage_key FROM model_file WHERE model_id=$1 AND kind='stl' LIMIT 1`, modelID).Scan(&id, &sha, &key)
	has := err == nil
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}
	if stl == nil {
		if has {
			if _, err = tx.Exec(ctx, `DELETE FROM model_file WHERE id=$1`, id); err != nil {
				return nil, err
			}
			stale = append(stale, key)
		}
		return stale, nil
	}
	if has && sha == stl.SHA256 {
		return nil, nil
	}
	src, err := os.Open(a.store.staging(stl.SHA256))
	if err != nil {
		return nil, fmt.Errorf("STL: %w", err)
	}
	defer src.Close()
	if err = validSTL(src); err != nil {
		return nil, fmt.Errorf("STL %s: %w", stl.Name, err)
	}
	if _, err = src.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	newKey := fmt.Sprintf("private/stl/%d/%s-%s", modelID, stl.SHA256[:16], safeFileName(stl.Name))
	dst := a.store.abs(newKey)
	if err = os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return nil, err
	}
	size, err := copyAtomic(dst, src)
	if err != nil {
		return nil, err
	}
	*created = append(*created, newKey)
	if has {
		if _, err = tx.Exec(ctx, `DELETE FROM model_file WHERE id=$1`, id); err != nil {
			return nil, err
		}
		stale = append(stale, key)
	}
	_, err = tx.Exec(ctx, `INSERT INTO model_file(model_id, kind, filename, sha256, size_bytes, storage_key) VALUES ($1,'stl',$2,$3,$4,$5)`,
		modelID, safeFileName(stl.Name), stl.SHA256, size, newKey)
	return stale, err
}

func copyAtomic(dst string, src io.Reader) (int64, error) {
	tmp := dst + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(f, src)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return 0, err
	}
	return n, os.Rename(tmp, dst)
}

// deleteRef removes a model (or a whole category) from the DB, then its files from the volume.
func (a *App) deleteRef(ctx context.Context, d DeleteRef) error {
	var ids []int64
	var rows pgx.Rows
	var err error
	if d.Folder == "" {
		rows, err = a.pool.Query(ctx, `SELECT m.id FROM model m JOIN category c ON c.id=m.category_id WHERE c.slug=$1`, d.Category)
	} else {
		rows, err = a.pool.Query(ctx, `SELECT m.id FROM model m JOIN category c ON c.id=m.category_id WHERE c.slug=$1 AND m.folder_name=$2`, d.Category, d.Folder)
	}
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if d.Folder == "" {
		_, err = a.pool.Exec(ctx, `DELETE FROM category WHERE slug=$1`, d.Category)
	} else {
		_, err = a.pool.Exec(ctx, `DELETE FROM model WHERE category_id=(SELECT id FROM category WHERE slug=$1) AND folder_name=$2`, d.Category, d.Folder)
	}
	if err != nil {
		return err
	}
	for _, id := range ids {
		os.RemoveAll(a.store.abs(fmt.Sprintf("public/images/%d", id)))
		os.RemoveAll(a.store.abs(fmt.Sprintf("private/stl/%d", id)))
	}
	return nil
}
