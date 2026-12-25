package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// getText downloads a text resource (web page, JS file). Reading only: nothing is saved.
func getText(ctx context.Context, u string, max int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "VortexSyncer/1.0")
	resp, err := sourceClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d from %s", resp.StatusCode, u)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return "", err
	}
	if int64(len(b)) > max {
		return "", errors.New("response is too large")
	}
	return string(b), nil
}

var errWebPage = errors.New("the URL returned a web page, not JSON (kind feed): choose the kind of source that matches it (Web page, Vyral...)")

// looksLikeHTML: the answer of a "feed" URL is a web page.
func looksLikeHTML(contentType string, body []byte) bool {
	if strings.Contains(strings.ToLower(contentType), "text/html") {
		return true
	}
	t := strings.TrimLeft(string(body[:min(len(body), 64)]), " \t\r\n\ufeff")
	return strings.HasPrefix(t, "<")
}

// ---- vyral: the public JS bundle of https://www.vyralstlapp.site/ embeds the list of packs ----
// Each pack is {id:"stl-...",title:"...",...,imageUrl:"...",fileCount:"...",description:"...",externalUrl:"<Drive folder>"}.
// Every pack is a Google Drive FOLDER (not a single model). No login is used; nothing is downloaded.

var (
	reScriptSrc  = regexp.MustCompile(`<script[^>]+src="([^"]+\.js)"`)
	reVyralPack  = regexp.MustCompile(`\{id:"(stl-[^"]+)",title:"((?:[^"\\]|\\.)*)"([^{}]*?)\}`)
	reJSImage    = regexp.MustCompile(`imageUrl:"((?:[^"\\]|\\.)*)"`)
	reJSCount    = regexp.MustCompile(`fileCount:"((?:[^"\\]|\\.)*)"`)
	reJSDesc     = regexp.MustCompile(`description:"((?:[^"\\]|\\.)*)"`)
	reJSExternal = regexp.MustCompile(`externalUrl:"((?:[^"\\]|\\.)*)"`)
	// Brand / character rule used when the Vyral inventory was first built (docs/requirements.md).
	vyralBrand = regexp.MustCompile(`(?i)lego|pok[eé]mon|bulbasaur|marvel|black panther|^dc$|batman|superman|disney|mario|sonic|goku|dragon ball|one piece|naruto|demon slayer|chainsaw|yu-gi-oh|harry potter|street fighter|mortal kombat|sub-zero|raiden|spawn|chucky|pennywise|jason|funko|anime|^games$|tv series|minion|grinch|night fury|ghibli|anya|simpson|spongebob|asterix|spaceballs|beetlejuice|ninjago|^monster$|stitch`)
)

func jsString(s string) string {
	var out string
	if json.Unmarshal([]byte(`"`+s+`"`), &out) != nil {
		return s
	}
	return out
}

func firstGroup(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return jsString(m[1])
	}
	return ""
}

func fetchVyral(ctx context.Context, src Source) ([]RawModel, error) {
	base, err := checkHTTP(src.URL)
	if err != nil {
		return nil, err
	}
	page, err := getText(ctx, src.URL, 4<<20)
	if err != nil {
		return nil, err
	}
	m := reScriptSrc.FindStringSubmatch(page)
	if m == nil {
		return nil, errors.New("vyral: no script bundle found in the page (the site changed?)")
	}
	js, err := base.Parse(m[1])
	if err != nil {
		return nil, err
	}
	bundle, err := getText(ctx, js.String(), 16<<20)
	if err != nil {
		return nil, fmt.Errorf("reading the Vyral bundle: %w", err)
	}
	return parseVyralBundle(bundle, base.Scheme+"://"+base.Host)
}

func parseVyralBundle(bundle, origin string) ([]RawModel, error) {
	var out []RawModel
	for _, p := range reVyralPack.FindAllStringSubmatch(bundle, -1) {
		title := strings.TrimSpace(jsString(p[2]))
		body := p[3]
		if title == "" {
			continue
		}
		img := firstGroup(reJSImage, body)
		if strings.HasPrefix(img, "/") {
			img = origin + img
		}
		drive := firstGroup(reJSExternal, body)
		r := RawModel{
			Category: "Vyral packs", Name: title, Ref: p[1], ImageURL: img,
			STLURL: drive, PageURL: origin + "/",
			Extra: map[string]any{"fileCount": firstGroup(reJSCount, body), "description": firstGroup(reJSDesc, body), "driveFolder": drive != ""},
		}
		if vyralBrand.MatchString(title) {
			r.License, r.Evidence = "NotCom", "brand or character (Vyral rule)"
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil, errors.New("vyral: no packs found in the bundle (the site changed?)")
	}
	return out, nil
}

// ---- html: generic web page ----
// Limits: only what is in the HTML the server sends (a page drawn by JavaScript, like Vyral's, gives nothing: use
// its dedicated kind). A model is an <a href> that points to a Google Drive folder/file, Mega, Dropbox or a
// .stl/.zip/.3mf/.rar/.7z file; its name is the link text (or title/alt/file name), its image the <img> inside the
// link, and its category the nearest heading (h1-h4) above it.

var (
	reAnchor  = regexp.MustCompile(`(?is)<a\s[^>]*?href\s*=\s*["']([^"']+)["'][^>]*>(.*?)</a>`)
	reHeading = regexp.MustCompile(`(?is)<h[1-4][^>]*>(.*?)</h[1-4]>`)
	reTag     = regexp.MustCompile(`(?s)<[^>]*>`)
	reImgSrc  = regexp.MustCompile(`(?is)<img\s[^>]*?src\s*=\s*["']([^"']+)["']`)
	reAttr    = func(name string) *regexp.Regexp {
		return regexp.MustCompile(`(?is)` + name + `\s*=\s*["']([^"']*)["']`)
	}
	reTitleA  = reAttr("title")
	reAltA    = reAttr("alt")
	reFileExt = regexp.MustCompile(`(?i)\.(stl|zip|3mf|rar|7z|obj)(\?|#|$)`)
)

func isModelLink(u *url.URL) bool {
	h := strings.ToLower(u.Host)
	switch {
	case strings.HasSuffix(h, "drive.google.com") || strings.HasSuffix(h, "docs.google.com"):
		return strings.Contains(u.Path, "/folders/") || strings.Contains(u.Path, "/file/") || u.Path == "/open"
	case strings.HasSuffix(h, "mega.nz"), strings.HasSuffix(h, "dropbox.com"), strings.HasSuffix(h, "mediafire.com"):
		return true
	}
	return reFileExt.MatchString(u.Path)
}

func cleanText(s string) string {
	return normSpaces(html.UnescapeString(reTag.ReplaceAllString(s, " ")))
}

func fetchHTML(ctx context.Context, src Source) ([]RawModel, error) {
	base, err := checkHTTP(src.URL)
	if err != nil {
		return nil, err
	}
	page, err := getText(ctx, src.URL, 16<<20)
	if err != nil {
		return nil, err
	}
	return parseHTMLPage(base, page)
}

func parseHTMLPage(base *url.URL, page string) ([]RawModel, error) {
	type head struct {
		pos  int
		text string
	}
	var heads []head
	for _, m := range reHeading.FindAllStringSubmatchIndex(page, -1) {
		heads = append(heads, head{m[0], cleanText(page[m[2]:m[3]])})
	}
	seen := map[string]bool{}
	var out []RawModel
	for _, m := range reAnchor.FindAllStringSubmatchIndex(page, -1) {
		href := html.UnescapeString(page[m[2]:m[3]])
		u, err := base.Parse(strings.TrimSpace(href))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !isModelLink(u) {
			continue
		}
		link := u.String()
		if seen[link] {
			continue
		}
		seen[link] = true
		tag, inner := page[m[0]:m[3]], page[m[4]:m[5]]
		name := cleanText(inner)
		if name == "" {
			for _, re := range []*regexp.Regexp{reTitleA, reAltA} {
				if g := re.FindStringSubmatch(tag + inner); g != nil && strings.TrimSpace(g[1]) != "" {
					name = cleanText(g[1])
					break
				}
			}
		}
		if name == "" {
			name = strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path))
		}
		if name == "" || name == "/" || name == "." {
			name = link
		}
		img := ""
		if g := reImgSrc.FindStringSubmatch(inner); g != nil {
			img = g[1]
		} else if from := max(0, m[0]-600); true {
			// card layout: the image right before the link (no other link in between)
			before := page[from:m[0]]
			if i := strings.LastIndex(before, "</a>"); i >= 0 {
				before = before[i:]
			}
			if all := reImgSrc.FindAllStringSubmatch(before, -1); len(all) > 0 {
				img = all[len(all)-1][1]
			}
		}
		if img != "" {
			if iu, err := base.Parse(html.UnescapeString(img)); err == nil {
				img = iu.String()
			}
		}
		cat := "web page"
		for _, h := range heads {
			if h.pos < m[0] && h.text != "" {
				cat = h.text
			}
		}
		out = append(out, RawModel{Category: cat, Name: name, ImageURL: img, STLURL: link, PageURL: base.String()})
	}
	if len(out) == 0 {
		return nil, errors.New("no model links found in the page (Drive/Mega/Dropbox folders or .stl/.zip/.3mf files). If the page is drawn by JavaScript, use a dedicated kind (vyral, metodo3d)")
	}
	return out, nil
}
