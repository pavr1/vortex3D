package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// An adapter reads one source and returns its models. Reading never downloads STL files:
// only metadata and the URL of the STL / image / page are kept.
type Source struct {
	ID          int
	Name        string
	URL         string
	Kind        string
	Description string
	Enabled     bool
}

type Adapter func(ctx context.Context, src Source) ([]RawModel, error)

// kinds: "feed" = any URL that serves the Vortex feed JSON; "blacknet3d" = the public catalog API of blacknet3d.com.
// Sources that need a login (Maestro 3D, Metodo 3D drives) are added as new kinds once their access is defined.
var adapters = map[string]Adapter{
	"feed":       fetchFeed,
	"blacknet3d": fetchBlacknet,
	"vyral":      fetchVyral,
	"metodo3d":   fetchMetodo3D,
	"html":       fetchHTML,
}

// kindLabels are the names shown in the UI dropdown (order matters).
var kindOrder = []string{"feed", "html", "blacknet3d", "vyral", "metodo3d"}

var sourceClient = &http.Client{Timeout: 2 * time.Minute}

func getJSON(ctx context.Context, u string, max int64, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "VortexSyncer/1.0")
	resp, err := sourceClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, u)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return err
	}
	if int64(len(b)) > max {
		return errors.New("response is too large")
	}
	if looksLikeHTML(resp.Header.Get("Content-Type"), b) {
		return errWebPage
	}
	return json.Unmarshal(b, v)
}

func checkHTTP(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("the source URL must be http or https")
	}
	return u, nil
}

// feed: {"models":[RawModel,...]} or a bare array of RawModel.
func fetchFeed(ctx context.Context, src Source) ([]RawModel, error) {
	if _, err := checkHTTP(src.URL); err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := getJSON(ctx, src.URL, 128<<20, &raw); err != nil {
		return nil, err
	}
	return parseFeed(raw)
}

func parseFeed(raw json.RawMessage) ([]RawModel, error) {
	var list []RawModel
	if err := json.Unmarshal(raw, &list); err != nil {
		var obj struct {
			Models []RawModel `json:"models"`
		}
		if err2 := json.Unmarshal(raw, &obj); err2 != nil {
			return nil, fmt.Errorf("the feed is not a valid list of models: %v", err)
		}
		list = obj.Models
	}
	return list, nil
}

// blacknet3d: the public catalog (titles, categories, cover images). The STL link
// (/api/library/download/<job_code>, not the bare id) needs a member login to be used, but it is the stable reference, so it is stored.
// The URL of the source is the catalog endpoint, e.g. https://blacknet3d.com/api/catalog.
func fetchBlacknet(ctx context.Context, src Source) ([]RawModel, error) {
	base, err := checkHTTP(src.URL)
	if err != nil {
		return nil, err
	}
	origin := base.Scheme + "://" + base.Host
	type item struct {
		ID       any    `json:"id"`
		JobCode  string `json:"job_code"`
		Title    string `json:"title"`
		Category string `json:"category"`
		Image    string `json:"image"`
		IsFree   bool   `json:"is_free"`
	}
	seen := map[string]bool{}
	var out []RawModel
	// The API pages with ?page=N&per_page=M (limit/offset are ignored; per_page is capped at 60 server-side).
	// Newest models come first, so the pages shift while models are published: de-duplicate by id, keep going
	// through every page the response announces and stop at an empty page.
	totalPages := 0
	for page := 1; page <= 500; page++ {
		if totalPages > 0 && page > totalPages {
			break
		}
		u := *base
		q := u.Query()
		q.Set("page", fmt.Sprint(page))
		q.Set("per_page", "60")
		u.RawQuery = q.Encode()
		var raw json.RawMessage
		if err := getJSON(ctx, u.String(), 64<<20, &raw); err != nil {
			if page > 1 {
				break
			}
			return nil, err
		}
		var items []item
		if json.Unmarshal(raw, &items) != nil {
			var obj struct {
				Items   []item `json:"items"`
				Results []item `json:"results"`
				Data    []item `json:"data"`
				Pages   int    `json:"pages"`
			}
			if err := json.Unmarshal(raw, &obj); err != nil {
				return nil, fmt.Errorf("unexpected catalog shape: %v", err)
			}
			items = append(append(obj.Items, obj.Results...), obj.Data...)
			if obj.Pages > totalPages {
				totalPages = obj.Pages
			}
		}
		for _, it := range items {
			id := strings.TrimSpace(fmt.Sprint(it.ID))
			if id == "" || id == "<nil>" || seen[id] {
				continue
			}
			seen[id] = true
			// The download route of the site is keyed by job_code (BN3D-004445); the bare id answers model_not_found.
			dl := strings.TrimSpace(it.JobCode)
			if dl == "" {
				dl = id
			}
			cat := it.Category
			if strings.TrimSpace(cat) == "" {
				cat = "uncategorised"
			}
			out = append(out, RawModel{
				Category: cat, Name: it.Title, Ref: id, ImageURL: it.Image,
				STLURL:  origin + "/api/library/download/" + url.PathEscape(dl),
				PageURL: origin + "/",
				Extra:   map[string]any{"job_code": it.JobCode, "is_free": it.IsFree},
			})
		}
		if len(items) == 0 {
			break
		}
	}
	return out, nil
}
