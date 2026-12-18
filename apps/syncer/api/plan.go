package main

import (
	"context"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- state read from the DB (kept separate so computePlan is a pure, testable function) ----

type dbModel struct {
	ID        int64
	Number    int
	InfoHash  string
	ImageSHAs []string // ordered by position
	STLSHA    string
}

type dbCategory struct {
	ID     int64
	Code   int
	Models map[string]dbModel // by folder
}

type dbState struct {
	Categories map[string]dbCategory // by slug
	Licenses   map[string]bool       // code -> commercial
	CodeOwner  map[[2]int]string     // (CCC,NNN) -> "slug/folder"
	CatCodes   map[int]string        // CCC -> slug
}

func loadState(ctx context.Context, pool *pgxpool.Pool) (*dbState, error) {
	st := &dbState{
		Categories: map[string]dbCategory{},
		Licenses:   map[string]bool{},
		CodeOwner:  map[[2]int]string{},
		CatCodes:   map[int]string{},
	}
	rows, err := pool.Query(ctx, `SELECT id, code, slug FROM category`)
	if err != nil {
		return nil, err
	}
	byID := map[int64]string{}
	for rows.Next() {
		var c dbCategory
		var slug string
		if err := rows.Scan(&c.ID, &c.Code, &slug); err != nil {
			rows.Close()
			return nil, err
		}
		c.Models = map[string]dbModel{}
		st.Categories[slug] = c
		st.CatCodes[c.Code] = slug
		byID[c.ID] = slug
	}
	rows.Close()

	rows, err = pool.Query(ctx, `SELECT m.id, m.category_id, m.category_code, m.model_number, m.folder_name, m.info_hash,
		COALESCE((SELECT sha256 FROM model_file f WHERE f.model_id=m.id AND f.kind='stl' LIMIT 1), '')
		FROM model m`)
	if err != nil {
		return nil, err
	}
	ids := map[int64][2]string{}
	for rows.Next() {
		var m dbModel
		var catID int64
		var ccc int
		var folder string
		if err := rows.Scan(&m.ID, &catID, &ccc, &m.Number, &folder, &m.InfoHash, &m.STLSHA); err != nil {
			rows.Close()
			return nil, err
		}
		slug := byID[catID]
		st.Categories[slug].Models[folder] = m
		st.CodeOwner[[2]int{ccc, m.Number}] = slug + "/" + folder
		ids[m.ID] = [2]string{slug, folder}
	}
	rows.Close()

	rows, err = pool.Query(ctx, `SELECT model_id, sha256 FROM model_image ORDER BY model_id, position`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var sha string
		if err := rows.Scan(&id, &sha); err != nil {
			rows.Close()
			return nil, err
		}
		k := ids[id]
		m := st.Categories[k[0]].Models[k[1]]
		m.ImageSHAs = append(m.ImageSHAs, sha)
		st.Categories[k[0]].Models[k[1]] = m
	}
	rows.Close()

	rows, err = pool.Query(ctx, `SELECT code, commercial FROM license`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code string
		var com bool
		if err := rows.Scan(&code, &com); err != nil {
			rows.Close()
			return nil, err
		}
		st.Licenses[code] = com
	}
	rows.Close()
	return st, nil
}

// ---- the plan ----

const (
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionSkip   = "skip"
	ActionError  = "error" // blocking problem: the model is not applied
)

type ModelPlan struct {
	Category   string   `json:"category"`
	Folder     string   `json:"folder"`
	Title      string   `json:"title"`
	VortexCode string   `json:"vortexCode"`
	License    string   `json:"license"`
	Commercial bool     `json:"commercial"`
	Action     string   `json:"action"`
	Missing    []string `json:"missing"`  // blobs the server still needs
	Warnings   []string `json:"warnings"` // non-blocking
	Errors     []string `json:"errors"`   // blocking

	// resolved data used by apply (never sent to the client)
	info     Info
	catCode  int // 0 = let the DB sequence assign it
	number   int // 0 = assign the next free number in the category
	mm       ManifestModel
	catTitle string
	infoOK   bool
}

type DeleteRef struct {
	Category string `json:"category"`
	Folder   string `json:"folder"` // empty = the whole category
}

type Plan struct {
	Models  []ModelPlan `json:"models"`
	Deletes []DeleteRef `json:"deletes"` // delete candidates: need explicit confirmation
	Blobs   []string    `json:"blobs"`   // unique sha256 the server needs uploaded
	Summary struct {
		Create, Update, Skip, Error, Delete int
	} `json:"summary"`
}

func computePlan(st *dbState, mf Manifest, staged func(sha string) bool) Plan {
	var plan Plan
	need := map[string]bool{}
	seenCodes := map[[2]int]string{} // within this manifest
	manifestCat := map[int]string{}  // CCC -> slug claimed by this manifest
	inManifest := map[string]map[string]bool{}

	cats := append([]ManifestCategory(nil), mf.Categories...)
	sort.Slice(cats, func(i, j int) bool { return cats[i].Slug < cats[j].Slug })

	for _, mc := range cats {
		inManifest[mc.Slug] = map[string]bool{}
		dbc, catExists := st.Categories[mc.Slug]
		catCode := 0
		if catExists {
			catCode = dbc.Code
		}
		models := append([]ManifestModel(nil), mc.Models...)
		sort.Slice(models, func(i, j int) bool { return models[i].Folder < models[j].Folder })

		for _, mm := range models {
			mp := ModelPlan{Category: mc.Slug, Folder: mm.Folder, Missing: []string{}, Warnings: []string{}, Errors: []string{}, mm: mm}
			inManifest[mc.Slug][mm.Folder] = true
			fail := func(f string, a ...any) { mp.Errors = append(mp.Errors, fmt.Sprintf(f, a...)) }
			warn := func(f string, a ...any) { mp.Warnings = append(mp.Warnings, fmt.Sprintf(f, a...)) }

			if !validFolderName(mc.Slug) || !validFolderName(mm.Folder) {
				fail("invalid folder name")
			}
			info, err := parseInfo(mm.Info)
			if err != nil {
				fail("%v", err)
			} else {
				mp.infoOK = true
			}
			mp.info = info
			mp.Title = info.Title
			if mp.Title == "" {
				mp.Title = mm.Folder
				if err == nil {
					warn("no title in info.json (using the folder name)")
				}
			}
			mp.License = info.License
			mp.catTitle = info.Category

			// license: unknown codes are treated as non-commercial until added
			if info.License == "" {
				warn("no license (treated as non-commercial)")
			} else if com, ok := st.Licenses[info.License]; !ok {
				warn("unknown license %q (treated as non-commercial)", info.License)
			} else {
				mp.Commercial = com
			}

			// Vortex Code
			existing, modelExists := dbc.Models[mm.Folder]
			if !catExists {
				modelExists = false
			}
			if info.VortexCode != "" {
				ccc, nnn, cerr := parseVortexCode(info.VortexCode)
				switch {
				case cerr != nil:
					fail("%v", cerr)
				default:
					mp.VortexCode = formatVortexCode(ccc, nnn)
					if catCode == 0 {
						if other, taken := st.CatCodes[ccc]; taken && other != mc.Slug {
							fail("category code %03d already belongs to category %q", ccc, other)
						} else if other, taken := manifestCat[ccc]; taken && other != mc.Slug {
							fail("category code %03d is also claimed by category %q in this folder", ccc, other)
						} else {
							catCode = ccc
							manifestCat[ccc] = mc.Slug
						}
					}
					if catCode != ccc {
						fail("category code %03d does not match the category's code %03d", ccc, catCode)
					}
					key := [2]int{ccc, nnn}
					if owner, taken := st.CodeOwner[key]; taken && owner != mc.Slug+"/"+mm.Folder {
						// the owner may be moving away in this same manifest; keep it simple and report
						fail("Vortex Code %s is already used by %s", mp.VortexCode, owner)
					}
					if owner, taken := seenCodes[key]; taken {
						fail("Vortex Code %s is duplicated in %s", mp.VortexCode, owner)
					}
					seenCodes[key] = mc.Slug + "/" + mm.Folder
					mp.number = nnn
				}
			} else if modelExists {
				mp.number = existing.Number
				mp.VortexCode = formatVortexCode(dbc.Code, existing.Number)
			} else {
				warn("no vortexCode in info.json: a number will be assigned")
			}
			mp.catCode = catCode

			if len(mm.Images) == 0 {
				warn("no image")
			}
			if mm.STL == nil {
				warn("no STL")
			}

			// files
			var shas []string
			bad := false
			for _, im := range mm.Images {
				if !validSHA(im.SHA256) {
					bad = true
				}
				shas = append(shas, im.SHA256)
			}
			stlSHA := ""
			if mm.STL != nil {
				if !validSHA(mm.STL.SHA256) {
					bad = true
				}
				stlSHA = mm.STL.SHA256
			}
			if bad {
				fail("a file has an invalid sha256")
			}

			have := map[string]bool{}
			for _, s := range existing.ImageSHAs {
				have[s] = true
			}
			if existing.STLSHA != "" {
				have[existing.STLSHA] = true
			}
			if !modelExists {
				have = map[string]bool{}
			}
			if len(mp.Errors) == 0 {
				all := append(append([]string(nil), shas...), stlSHA)
				for _, s := range all {
					if s == "" || have[s] || staged(s) {
						continue
					}
					if !contains(mp.Missing, s) {
						mp.Missing = append(mp.Missing, s)
					}
					need[s] = true
				}
			}

			switch {
			case len(mp.Errors) > 0:
				mp.Action = ActionError
			case !modelExists:
				mp.Action = ActionCreate
			case existing.InfoHash == mm.InfoHash && equalStrings(existing.ImageSHAs, shas) && existing.STLSHA == stlSHA:
				mp.Action = ActionSkip
			default:
				mp.Action = ActionUpdate
			}
			plan.Models = append(plan.Models, mp)
		}
	}

	// delete candidates: in the DB but not in the folder anymore
	slugs := make([]string, 0, len(st.Categories))
	for s := range st.Categories {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)
	for _, slug := range slugs {
		present, catPresent := inManifest[slug]
		if !catPresent {
			plan.Deletes = append(plan.Deletes, DeleteRef{Category: slug})
			continue
		}
		folders := make([]string, 0)
		for f := range st.Categories[slug].Models {
			if !present[f] {
				folders = append(folders, f)
			}
		}
		sort.Strings(folders)
		for _, f := range folders {
			plan.Deletes = append(plan.Deletes, DeleteRef{Category: slug, Folder: f})
		}
	}

	plan.Blobs = make([]string, 0, len(need))
	for s := range need {
		plan.Blobs = append(plan.Blobs, s)
	}
	sort.Strings(plan.Blobs)
	for _, m := range plan.Models {
		switch m.Action {
		case ActionCreate:
			plan.Summary.Create++
		case ActionUpdate:
			plan.Summary.Update++
		case ActionSkip:
			plan.Summary.Skip++
		case ActionError:
			plan.Summary.Error++
		}
	}
	plan.Summary.Delete = len(plan.Deletes)
	if plan.Models == nil {
		plan.Models = []ModelPlan{}
	}
	if plan.Deletes == nil {
		plan.Deletes = []DeleteRef{}
	}
	return plan
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
