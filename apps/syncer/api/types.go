package main

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// FileRef describes one file of a model. Browser scans fill Name, SHA256 and Size.
// URL sources only give Name and URL; the backend downloads the file and fills the rest.
type FileRef struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	URL    string `json:"url,omitempty"`
}

type ManifestModel struct {
	Folder   string          `json:"folder"`
	Info     json.RawMessage `json:"info"` // raw info.json content (may be empty/invalid: reported as an error)
	InfoHash string          `json:"infoHash"`
	InfoURL  string          `json:"infoUrl,omitempty"` // URL sources only
	Images   []FileRef       `json:"images"`
	STL      *FileRef        `json:"stl"`
}

type ManifestCategory struct {
	Slug   string          `json:"slug"`
	Models []ManifestModel `json:"models"`
}

type Manifest struct {
	Categories []ManifestCategory `json:"categories"`
}

// Info is the parsed info.json. Unknown fields go to Extra (stored in model.extra).
type Info struct {
	VortexCode  string
	Category    string
	Title       string
	Description string
	License     string
	STL         string
	Extra       map[string]any
}

func parseInfo(raw json.RawMessage) (Info, error) {
	var in Info
	if len(raw) == 0 {
		return in, fmt.Errorf("info.json is missing")
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return in, fmt.Errorf("info.json is not valid JSON: %v", err)
	}
	str := func(k string) string {
		v, _ := m[k].(string)
		delete(m, k)
		return strings.TrimSpace(v)
	}
	in.VortexCode = str("vortexCode")
	in.Category = str("category")
	in.Title = str("title")
	in.Description = str("description")
	in.License = str("license")
	in.STL = str("stl")
	in.Extra = m
	return in, nil
}

var (
	hexRe  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	nameRe = regexp.MustCompile(`[^A-Za-z0-9._ \-]`)
)

func validSHA(s string) bool { return hexRe.MatchString(s) }

// validFolderName rejects anything that is not a plain single path segment.
func validFolderName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, `/\`) && !strings.ContainsRune(s, 0) && len(s) <= 200
}

// safeFileName makes a name that is safe to use on disk (the backend, not the client, chooses on-disk names).
func safeFileName(s string) string {
	s = path.Base(strings.ReplaceAll(s, `\`, "/"))
	s = strings.TrimLeft(nameRe.ReplaceAllString(s, "_"), ".")
	if s == "" {
		s = "model.stl"
	}
	if len(s) > 120 {
		s = s[len(s)-120:]
	}
	return s
}
