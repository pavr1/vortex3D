package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// GET /api/admin/tree
func (a *App) tree(w http.ResponseWriter, r *http.Request) {
	tree, err := a.loadTree(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	writeJSON(w, 200, map[string]any{"categories": tree})
}

// PATCH /api/admin/categories/{id} and /api/admin/models/{id}: {"enabled": bool}.
// Both states are independent: disabling a category never touches its models.
func (a *App) patchEnabled(table string) http.HandlerFunc {
	q := `UPDATE ` + table + ` SET enabled=$2, updated_at=now() WHERE id=$1`
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		var req struct{ Enabled *bool }
		if err != nil || !readJSON(w, r, &req, 1<<10) {
			if err != nil {
				writeErr(w, 400, "invalid id")
			}
			return
		}
		if req.Enabled == nil {
			writeErr(w, 400, "enabled is required")
			return
		}
		tag, err := a.pool.Exec(r.Context(), q, id, *req.Enabled)
		if err != nil {
			writeErr(w, 500, "database error")
			return
		}
		if tag.RowsAffected() == 0 {
			writeErr(w, 404, "not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type License struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Commercial  bool   `json:"commercial"`
}

func (a *App) listLicenses(w http.ResponseWriter, r *http.Request) {
	rows, err := a.pool.Query(r.Context(), `SELECT code, description, commercial FROM license ORDER BY code`)
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer rows.Close()
	out := []License{}
	for rows.Next() {
		var l License
		if rows.Scan(&l.Code, &l.Description, &l.Commercial) == nil {
			out = append(out, l)
		}
	}
	writeJSON(w, 200, map[string]any{"licenses": out})
}

// POST /api/admin/licenses creates (409 if it exists). PUT /api/admin/licenses/{code} updates.
func (a *App) createLicense(w http.ResponseWriter, r *http.Request) {
	var l License
	if !readJSON(w, r, &l, 1<<12) {
		return
	}
	if l.Code = strings.TrimSpace(l.Code); l.Code == "" {
		writeErr(w, 400, "code is required")
		return
	}
	tag, err := a.pool.Exec(r.Context(), `INSERT INTO license(code, description, commercial) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, l.Code, l.Description, l.Commercial)
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, 409, "that license code already exists")
		return
	}
	writeJSON(w, 201, l)
}

func (a *App) updateLicense(w http.ResponseWriter, r *http.Request) {
	l := License{Code: r.PathValue("code")}
	if !readJSON(w, r, &l, 1<<12) {
		return
	}
	l.Code = r.PathValue("code")
	tag, err := a.pool.Exec(r.Context(), `UPDATE license SET description=$2, commercial=$3 WHERE code=$1`, l.Code, l.Description, l.Commercial)
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, 404, "not found")
		return
	}
	writeJSON(w, 200, l)
}

// Settings: only known keys are accepted.
//
//	show_non_commercial: bool
//	read_source: {"type": "url"|"folder", "value": "<url or folder name>"} or null to clear
func (a *App) getSettings(w http.ResponseWriter, r *http.Request) {
	rows, err := a.pool.Query(r.Context(), `SELECT key, value FROM setting`)
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer rows.Close()
	out := map[string]json.RawMessage{}
	for rows.Next() {
		var k string
		var v []byte
		if rows.Scan(&k, &v) == nil {
			out[k] = v
		}
	}
	writeJSON(w, 200, out)
}

func (a *App) putSettings(w http.ResponseWriter, r *http.Request) {
	var req map[string]json.RawMessage
	if !readJSON(w, r, &req, 1<<14) {
		return
	}
	for k, v := range req {
		switch k {
		case "show_non_commercial":
			var b bool
			if json.Unmarshal(v, &b) != nil {
				writeErr(w, 400, "show_non_commercial must be true or false")
				return
			}
		case "sides":
			var s struct {
				Mode     string `json:"mode"`
				Category int    `json:"category"`
			}
			if json.Unmarshal(v, &s) != nil || (s.Mode != "any" && s.Mode != "category") || (s.Mode == "category" && s.Category <= 0) {
				writeErr(w, 400, `sides must be {"mode":"any"} or {"mode":"category","category":<category code>}`)
				return
			}
		case "read_source":
			if string(v) == "null" {
				continue
			}
			var s struct{ Type, Value string }
			if json.Unmarshal(v, &s) != nil || (s.Type != "url" && s.Type != "folder") || strings.TrimSpace(s.Value) == "" {
				writeErr(w, 400, `read_source must be {"type":"url"|"folder","value":"..."}`)
				return
			}
		default:
			writeErr(w, 400, "unknown setting "+k)
			return
		}
	}
	for k, v := range req {
		var err error
		if string(v) == "null" {
			_, err = a.pool.Exec(r.Context(), `DELETE FROM setting WHERE key=$1`, k)
		} else {
			_, err = a.pool.Exec(r.Context(), `INSERT INTO setting(key, value) VALUES ($1,$2) ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value`, k, []byte(v))
		}
		if err != nil {
			writeErr(w, 500, "database error")
			return
		}
	}
	a.getSettings(w, r)
}

// GET /api/files/stl/{modelId}: STL download, session required (STLs are never served by nginx).
func (a *App) downloadSTL(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("modelId"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid id")
		return
	}
	var key, name string
	if err := a.pool.QueryRow(r.Context(), `SELECT storage_key, filename FROM model_file WHERE model_id=$1 AND kind='stl' LIMIT 1`, id).Scan(&key, &name); err != nil {
		writeErr(w, 404, "no STL for this model")
		return
	}
	f, err := os.Open(a.store.abs(key))
	if err != nil {
		writeErr(w, 404, "STL file is missing on disk")
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	w.Header().Set("Content-Type", "model/stl")
	w.Header().Set("Content-Disposition", `attachment; filename="`+safeFileName(name)+`"`)
	http.ServeContent(w, r, name, st.ModTime(), f)
}
