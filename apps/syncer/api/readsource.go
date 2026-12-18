package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"time"

	"golang.org/x/sync/errgroup"
)

// "Read data" from a URL. The URL serves a JSON index (same shape as the manifest the browser builds,
// but with file URLs instead of hashes):
//
//	{ "categories": [ { "slug": "animals", "models": [
//	    { "folder": "cat", "info": { ...info.json... }   // or "infoUrl": "cat/info.json"
//	      "images": [ { "name": "a.jpg", "url": "cat/a.jpg" } ],
//	      "stl":    { "name": "cat.stl", "url": "cat/cat.stl" } } ] } ] }
//
// Relative URLs are resolved against the index URL. The backend downloads every file into staging
// (hashing it on the way) and returns a normal manifest, so the usual plan/apply flow takes over.
// The source is configured by the admin only, so no SSRF filter is applied beyond http/https.

var sourceClient = &http.Client{Timeout: 10 * time.Minute}

func (a *App) readURL(ctx context.Context, raw string) (Manifest, error) {
	base, err := url.Parse(raw)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		return Manifest{}, errors.New("the source URL must be http or https")
	}
	var mf Manifest
	body, err := fetch(ctx, base.String(), 32<<20)
	if err != nil {
		return mf, fmt.Errorf("index: %w", err)
	}
	if err := json.Unmarshal(body, &mf); err != nil {
		return mf, fmt.Errorf("index is not a valid manifest: %v", err)
	}

	resolve := func(ref string) (string, error) {
		u, err := url.Parse(ref)
		if err != nil {
			return "", err
		}
		return base.ResolveReference(u).String(), nil
	}

	var files []*FileRef
	for ci := range mf.Categories {
		for mi := range mf.Categories[ci].Models {
			m := &mf.Categories[ci].Models[mi]
			if m.InfoURL != "" {
				u, err := resolve(m.InfoURL)
				if err != nil {
					return mf, err
				}
				if m.Info, err = fetch(ctx, u, 1<<20); err != nil {
					return mf, fmt.Errorf("%s/%s info: %w", mf.Categories[ci].Slug, m.Folder, err)
				}
			}
			sum := sha256.Sum256(m.Info)
			m.InfoHash = hex.EncodeToString(sum[:])
			sort.Slice(m.Images, func(i, j int) bool { return m.Images[i].Name < m.Images[j].Name })
			for i := range m.Images {
				files = append(files, &m.Images[i])
			}
			if m.STL != nil {
				files = append(files, m.STL)
			}
		}
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for _, f := range files {
		g.Go(func() error {
			u, err := resolve(f.URL)
			if err != nil {
				return err
			}
			req, _ := http.NewRequestWithContext(gctx, http.MethodGet, u, nil)
			resp, err := sourceClient.Do(req)
			if err != nil {
				return fmt.Errorf("%s: %w", f.Name, err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				return fmt.Errorf("%s: HTTP %d", f.Name, resp.StatusCode)
			}
			sha, size, err := a.store.putStaging(resp.Body, "", a.cfg.MaxFileBytes)
			if err != nil {
				return fmt.Errorf("%s: %w", f.Name, err)
			}
			f.SHA256, f.Size, f.URL = sha, size, ""
			return nil
		})
	}
	return mf, g.Wait()
}

func fetch(ctx context.Context, u string, max int64) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := sourceClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, errors.New("response is too large")
	}
	return b, nil
}

// POST /api/admin/sources/read {"url": "..."}: read the data source and return manifest + plan.
// Without a body URL it uses the saved source (setting "read_source").
func (a *App) readSourceHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if !readJSON(w, r, &req, 1<<16) {
		return
	}
	if req.URL == "" {
		var src struct{ Type, Value string }
		if err := a.pool.QueryRow(r.Context(), `SELECT COALESCE(value->>'type',''), COALESCE(value->>'value','') FROM setting WHERE key='read_source'`).Scan(&src.Type, &src.Value); err != nil || src.Type == "" {
			writeErr(w, 400, "no data source saved")
			return
		}
		if src.Type != "url" {
			writeErr(w, 400, "the saved source is a local folder: the browser reads it")
			return
		}
		req.URL = src.Value
	}
	mf, err := a.readURL(r.Context(), req.URL)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	plan, err := a.makePlan(r.Context(), mf)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"manifest": mf, "plan": plan})
}
