package main

import (
	"net/http"
)

// Which license states the public site shows. One row per license; Com on by default, the rest off.
const schemaShow = `
CREATE TABLE IF NOT EXISTS show_license (
  license text PRIMARY KEY CHECK (license IN ('Com','NotCom','NotSet')),
  show    boolean NOT NULL
);
INSERT INTO show_license(license, show) VALUES ('Com', true), ('NotCom', false), ('NotSet', false) ON CONFLICT DO NOTHING;
`

// ShowSettings: which licenses appear in the public catalog.
type ShowSettings map[string]bool

func defaultShow() ShowSettings {
	return ShowSettings{LicCOM: true, LicNotCOM: false, LicNotSet: false}
}

// shownLicenses lists the licenses switched on (used as the SQL filter).
func (s ShowSettings) shownLicenses() []string {
	out := []string{}
	for _, l := range []string{LicCOM, LicNotCOM, LicNotSet} {
		if s[l] {
			out = append(out, l)
		}
	}
	return out
}

func (a *App) loadShow(r *http.Request) (ShowSettings, error) {
	s := defaultShow()
	rows, err := a.pool.Query(r.Context(), `SELECT license, show FROM show_license`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var l string
		var v bool
		if err := rows.Scan(&l, &v); err != nil {
			return nil, err
		}
		s[l] = v
	}
	return s, rows.Err()
}

// GET /api/admin/settings -> {"show":{"Com":true,...},"counts":{"Com":n,...}} (counts: catalog models per license).
func (a *App) getSettings(w http.ResponseWriter, r *http.Request) {
	s, err := a.loadShow(r)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	counts := map[string]int{LicCOM: 0, LicNotCOM: 0, LicNotSet: 0}
	rows, err := a.pool.Query(r.Context(), `SELECT m.license, count(*) FROM catalog c JOIN model m ON m.id=c.model_id
		WHERE c.enabled AND m.enabled AND m.status='active' GROUP BY m.license`)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var l string
		var n int
		rows.Scan(&l, &n)
		counts[l] = n
	}
	writeJSON(w, 200, map[string]any{"show": s, "counts": counts})
}

// PUT /api/admin/settings  {"show":{"Com":true,"NotCom":false,"NotSet":true}} (only the keys sent change).
func (a *App) putSettings(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Show map[string]bool `json:"show"`
	}
	if !readJSON(w, r, &q, 1<<10) {
		return
	}
	for l := range q.Show {
		if l != LicCOM && l != LicNotCOM && l != LicNotSet {
			writeErr(w, 400, "unknown license "+l)
			return
		}
	}
	for l, v := range q.Show {
		if _, err := a.pool.Exec(r.Context(), `INSERT INTO show_license(license, show) VALUES ($1,$2) ON CONFLICT (license) DO UPDATE SET show=$2`, l, v); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	a.getSettings(w, r)
}
