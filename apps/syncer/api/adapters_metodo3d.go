package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// ---- metodo3d: https://90000stlfilespro.netlify.app/ (Método 3D library) ----
// The page is drawn by JavaScript, but all its data is static:
//   - the page embeds `const CATEGORIES = [ {id,name,folders:[{name,drive|pack,img}]} ]`;
//   - a folder with "drive" is a Google Drive FOLDER (one entry);
//   - a folder with "pack" has its tree in data/<pack>.js: window.M3D_PACKS["<pack>"]={name,nodes:[[driveId,name,parent,kind,sizeMB,isFolder?]]}
//     kind: 0 folder, 1 stl, 2 zip/rar, 3 image (preview), 4 other file. parent = index of the parent node (-1 = root).
// Each archive/STL of a pack is a model (STL URL = its Drive file). Its image is the .jpg with the same name in the
// same folder (or the only image there). No login is used; nothing is downloaded (only metadata files are read).
// License: NotSet unless a brand or character is detected (NotCom). The site says nothing about licenses.

var (
	reM3DExt   = regexp.MustCompile(`(?i)\.(stl|zip|rar|7z|3mf|obj|x-zip-compressed)$`)
	reM3DImgEx = regexp.MustCompile(`(?i)\.(jpe?g|png|webp|gif)$`)
	// packs that are brands/characters as a whole
	reM3DBrandPack = regexp.MustCompile(`(?i)^(dragonball|q-marvel|q-dc-comics|pokemon.*)$`)
	reM3DBrandCat  = regexp.MustCompile(`(?i)marvel|pok[eé]mon|dragon ball|\bdc\b|disney|cl[aá]sicos de dibujos`)
)

type m3dFolder struct {
	Name  string `json:"name"`
	Drive string `json:"drive"`
	Pack  string `json:"pack"`
	Img   string `json:"img"`
}

type m3dCategory struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Folders []m3dFolder `json:"folders"`
}

type m3dPack struct {
	Name  string  `json:"name"`
	Nodes [][]any `json:"nodes"`
}

func parseM3DCategories(page string) ([]m3dCategory, error) {
	i := strings.Index(page, "const CATEGORIES")
	if i < 0 {
		return nil, errors.New("metodo3d: CATEGORIES not found in the page (the site changed?)")
	}
	j := strings.Index(page[i:], "[")
	if j < 0 {
		return nil, errors.New("metodo3d: CATEGORIES has no list")
	}
	var cats []m3dCategory
	if err := json.NewDecoder(strings.NewReader(page[i+j:])).Decode(&cats); err != nil {
		return nil, fmt.Errorf("metodo3d: reading CATEGORIES: %w", err)
	}
	if len(cats) == 0 {
		return nil, errors.New("metodo3d: no categories in the page")
	}
	return cats, nil
}

func parseM3DPack(js string) (*m3dPack, error) {
	i := strings.Index(js, `M3D_PACKS["`)
	if i < 0 {
		return nil, errors.New("not a pack file")
	}
	j := strings.Index(js[i:], "={")
	if j < 0 {
		return nil, errors.New("pack without data")
	}
	var p m3dPack
	if err := json.NewDecoder(strings.NewReader(js[i+j+1:])).Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func m3dNum(n []any, i int) int {
	if i < len(n) {
		if f, ok := n[i].(float64); ok {
			return int(f)
		}
	}
	return 0
}

func m3dStr(n []any, i int) string {
	if i < len(n) {
		if s, ok := n[i].(string); ok {
			return s
		}
	}
	return ""
}

func m3dBase(name string) string {
	return normKey(reM3DExt.ReplaceAllString(reM3DImgEx.ReplaceAllString(name, ""), ""))
}

func m3dCleanName(n string) string {
	n = reM3DExt.ReplaceAllString(n, "")
	return normSpaces(strings.ReplaceAll(n, "_", " "))
}

func m3dThumb(id string) string {
	return "https://drive.google.com/thumbnail?id=" + id + "&sz=w400"
}

// m3dModels turns one pack into models. catName is the category of the site (e.g. "Pokémon 3D"), folder the pack folder.
func m3dModels(p *m3dPack, catName string, folder m3dFolder, page string) []RawModel {
	nodes := p.Nodes
	// previews: images by parent folder (and by base name)
	byBase := map[string]string{}
	imgsIn := map[int][]string{}
	for _, n := range nodes {
		if m3dNum(n, 3) == 3 || reM3DImgEx.MatchString(m3dStr(n, 1)) {
			par := m3dNum(n, 2)
			id := m3dStr(n, 0)
			imgsIn[par] = append(imgsIn[par], id)
			byBase[fmt.Sprintf("%d|%s", par, m3dBase(m3dStr(n, 1)))] = id
		}
	}
	parentName := func(i int) string {
		par := m3dNum(nodes[i], 2)
		if par >= 0 && par < len(nodes) {
			return m3dStr(nodes[par], 1)
		}
		return ""
	}
	brand := reM3DBrandPack.MatchString(folder.Pack) || reM3DBrandCat.MatchString(catName)
	cat := folder.Name
	if cat == "" {
		cat = p.Name
	}
	var out []RawModel
	seen := map[string]int{}
	for i, n := range nodes {
		kind := m3dNum(n, 3)
		name := m3dStr(n, 1)
		id := m3dStr(n, 0)
		if kind == 3 || id == "" || name == "" {
			continue
		}
		isFolder := m3dNum(n, 5) == 1
		if kind == 0 && !isFolder {
			continue // plain tree folder: only a container
		}
		if !isFolder && !reM3DExt.MatchString(name) {
			continue // pdf, txt, ...
		}
		img := byBase[fmt.Sprintf("%d|%s", m3dNum(n, 2), m3dBase(name))]
		if img == "" {
			if l := imgsIn[m3dNum(n, 2)]; len(l) == 1 {
				img = l[0]
			}
		}
		rm := RawModel{Category: cat, Name: m3dCleanName(name), Ref: id, PageURL: page,
			Extra: map[string]any{"pack": folder.Pack, "siteCategory": catName, "parent": parentName(i)}}
		if isFolder {
			rm.STLURL = "https://drive.google.com/drive/folders/" + id
		} else {
			rm.STLURL = "https://drive.google.com/file/d/" + id + "/view"
		}
		if s := m3dNum(n, 4); s > 0 {
			rm.Extra["sizeMB"] = s
		}
		if img != "" {
			rm.ImageURL = m3dThumb(img)
		}
		if brand {
			rm.License, rm.Evidence = "NotCom", "brand or character pack ("+catName+")"
		}
		// the same model can appear twice (.zip and .rar) or in several subfolders: keep both, tell them apart
		k := normKey(rm.Name)
		seen[k]++
		if seen[k] > 1 {
			if pn := parentName(i); pn != "" && seen[k] == 2 {
				rm.Name += " (" + pn + ")"
			} else {
				rm.Name += fmt.Sprintf(" (%d)", seen[k])
			}
		}
		out = append(out, rm)
	}
	return out
}

func fetchMetodo3D(ctx context.Context, src Source) ([]RawModel, error) {
	base, err := checkHTTP(src.URL)
	if err != nil {
		return nil, err
	}
	page, err := getText(ctx, src.URL, 8<<20)
	if err != nil {
		return nil, err
	}
	cats, err := parseM3DCategories(page)
	if err != nil {
		return nil, err
	}
	type job struct {
		cat    string
		folder m3dFolder
	}
	var out []RawModel
	var jobs []job
	packSeen := map[string]bool{}
	for _, c := range cats {
		for _, f := range c.Folders {
			switch {
			case f.Pack != "":
				if packSeen[f.Pack] {
					continue // e.g. "Goku" and "Dragon Ball" share one pack
				}
				packSeen[f.Pack] = true
				jobs = append(jobs, job{c.Name, f})
			case f.Drive != "":
				rm := RawModel{Category: c.Name, Name: f.Name, Ref: f.Drive, STLURL: f.Drive, PageURL: base.String(),
					Extra: map[string]any{"driveFolder": true}}
				if f.Img != "" {
					if iu, err := base.Parse(f.Img); err == nil {
						rm.ImageURL = iu.String()
					}
				}
				if reM3DBrandCat.MatchString(c.Name) || brandWords.MatchString(normKey(f.Name)) {
					rm.License, rm.Evidence = "NotCom", "brand or character ("+c.Name+")"
				}
				out = append(out, rm)
			}
		}
	}
	results := make([][]RawModel, len(jobs))
	errs := make([]error, len(jobs))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				errs[i] = ctx.Err()
				return
			}
			u, err := base.Parse("data/" + url.PathEscape(j.folder.Pack) + ".js")
			if err != nil {
				errs[i] = err
				return
			}
			js, err := getText(ctx, u.String(), 32<<20)
			if err != nil {
				errs[i] = fmt.Errorf("pack %s: %w", j.folder.Pack, err)
				return
			}
			p, err := parseM3DPack(js)
			if err != nil {
				errs[i] = fmt.Errorf("pack %s: %w", j.folder.Pack, err)
				return
			}
			results[i] = m3dModels(p, j.cat, j.folder, base.String())
		}()
	}
	wg.Wait()
	var msgs []string
	for i := range jobs {
		if errs[i] != nil {
			msgs = append(msgs, errs[i].Error())
			continue
		}
		out = append(out, results[i]...)
	}
	if len(out) == 0 {
		if len(msgs) > 0 {
			return nil, errors.New("metodo3d: " + strings.Join(msgs, "; "))
		}
		return nil, errors.New("metodo3d: no models found (the site changed?)")
	}
	// A pack that fails to load must not turn its models into "discontinued": fail the whole read.
	if len(msgs) > 0 {
		return nil, errors.New("metodo3d: " + bytes.NewBufferString(strings.Join(msgs, "; ")).String())
	}
	return out, nil
}
