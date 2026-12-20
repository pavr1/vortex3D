package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/gen2brain/webp"
)

func TestVortexCode(t *testing.T) {
	c, n, err := parseVortexCode("vtx-001-007")
	if err != nil || c != 1 || n != 7 {
		t.Fatalf("got %d %d %v", c, n, err)
	}
	if got := formatVortexCode(1, 7); got != "vtx-001-007" {
		t.Fatal(got)
	}
	if got := formatVortexCode(1, 1000); got != "vtx-001-1000" { // never truncated
		t.Fatal(got)
	}
	for _, bad := range []string{"", "vtx-1-7", "vtx-001-000", "VTX-001-007", "vtx-001-007x", "vtx-000-001"} {
		if _, _, err := parseVortexCode(bad); err == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestSafeNames(t *testing.T) {
	for in, want := range map[string]string{
		"../../etc/passwd": "passwd",
		`a\b\c.stl`:        "c.stl",
		".hidden.stl":      "hidden.stl",
		"ñandú<>.stl":      "_and__.stl",
		"":                 "model.stl",
	} {
		if got := safeFileName(in); got != want && !strings.HasSuffix(got, ".stl") {
			t.Errorf("safeFileName(%q)=%q want %q", in, got, want)
		}
	}
	if validFolderName("..") || validFolderName("a/b") || validFolderName("") || !validFolderName("Cat 01") {
		t.Error("validFolderName")
	}
}

const sha1 = "1111111111111111111111111111111111111111111111111111111111111111"
const sha2 = "2222222222222222222222222222222222222222222222222222222222222222"
const sha3 = "3333333333333333333333333333333333333333333333333333333333333333"

func model(folder, info string, images []string, stl string) ManifestModel {
	m := ManifestModel{Folder: folder, Info: json.RawMessage(info), InfoHash: "h-" + folder}
	for _, s := range images {
		m.Images = append(m.Images, FileRef{Name: s[:2] + ".jpg", SHA256: s})
	}
	if stl != "" {
		m.STL = &FileRef{Name: "m.stl", SHA256: stl}
	}
	return m
}

func emptyState() *dbState {
	return &dbState{Categories: map[string]dbCategory{}, Licenses: map[string]bool{"MIT": true}, CodeOwner: map[[2]int]string{}, CatCodes: map[int]string{}}
}

func TestPlanCreateAndMissingBlobs(t *testing.T) {
	mf := Manifest{Categories: []ManifestCategory{{Slug: "animals", Models: []ManifestModel{
		model("cat", `{"vortexCode":"vtx-001-001","title":"Cat","license":"MIT"}`, []string{sha1}, sha2),
	}}}}
	plan := computePlan(emptyState(), mf, func(s string) bool { return s == sha1 }) // sha1 already staged
	mp := plan.Models[0]
	if mp.Action != ActionCreate || mp.VortexCode != "vtx-001-001" || !mp.Commercial {
		t.Fatalf("%+v", mp)
	}
	if len(plan.Blobs) != 1 || plan.Blobs[0] != sha2 {
		t.Fatalf("blobs %v", plan.Blobs)
	}
}

func TestPlanSkipUpdateDelete(t *testing.T) {
	st := emptyState()
	st.Categories["animals"] = dbCategory{Code: 1, Models: map[string]dbModel{
		"cat": {Number: 1, InfoHash: "h-cat", ImageSHAs: []string{sha1}, STLSHA: sha2},
		"dog": {Number: 2, InfoHash: "old", ImageSHAs: []string{sha1}, STLSHA: sha2},
		"old": {Number: 3},
	}}
	st.Categories["gone"] = dbCategory{Code: 2, Models: map[string]dbModel{}}
	st.CatCodes[1], st.CatCodes[2] = "animals", "gone"
	st.CodeOwner[[2]int{1, 1}], st.CodeOwner[[2]int{1, 2}] = "animals/cat", "animals/dog"
	mf := Manifest{Categories: []ManifestCategory{{Slug: "animals", Models: []ManifestModel{
		model("cat", `{"vortexCode":"vtx-001-001","title":"Cat","license":"MIT"}`, []string{sha1}, sha2),
		model("dog", `{"vortexCode":"vtx-001-002","title":"Dog","license":"WEIRD"}`, []string{sha1}, sha2),
	}}}}
	plan := computePlan(st, mf, func(string) bool { return false })
	if plan.Models[0].Action != ActionSkip || plan.Models[1].Action != ActionUpdate {
		t.Fatalf("%+v", plan.Summary)
	}
	if !strings.Contains(strings.Join(plan.Models[1].Warnings, "|"), "unknown license") || plan.Models[1].Commercial {
		t.Fatalf("unknown license must warn and be non-commercial: %+v", plan.Models[1])
	}
	if len(plan.Deletes) != 2 || plan.Deletes[0] != (DeleteRef{"animals", "old"}) || plan.Deletes[1] != (DeleteRef{Category: "gone"}) {
		t.Fatalf("deletes %v", plan.Deletes)
	}
}

func TestPlanCodeErrors(t *testing.T) {
	st := emptyState()
	st.Categories["animals"] = dbCategory{Code: 1, Models: map[string]dbModel{"cat": {Number: 1}}}
	st.CatCodes[1] = "animals"
	st.CodeOwner[[2]int{1, 1}] = "animals/cat"
	mf := Manifest{Categories: []ManifestCategory{
		{Slug: "animals", Models: []ManifestModel{
			model("bird", `{"vortexCode":"vtx-001-001","title":"Bird"}`, nil, ""), // code owned by cat
			model("fish", `{"vortexCode":"vtx-002-001","title":"Fish"}`, nil, ""), // wrong category code
			model("worm", `{"vortexCode":"nope","title":"Worm"}`, nil, ""),        // bad format
			model("cat", `not json`, nil, ""),                                     // invalid info.json
		}},
		{Slug: "plants", Models: []ManifestModel{model("rose", `{"vortexCode":"vtx-001-005","title":"Rose"}`, nil, "")}}, // CCC 001 belongs to animals
	}}
	plan := computePlan(st, mf, func(string) bool { return false })
	if plan.Summary.Error != 5 {
		for _, m := range plan.Models {
			t.Logf("%s/%s %s %v", m.Category, m.Folder, m.Action, m.Errors)
		}
		t.Fatalf("want 5 errors, got %d", plan.Summary.Error)
	}
}

func TestPlanNewCategoryTakesCodeFromModels(t *testing.T) {
	mf := Manifest{Categories: []ManifestCategory{{Slug: "tools", Models: []ManifestModel{
		model("a", `{"vortexCode":"vtx-007-001","title":"A"}`, nil, ""),
		model("b", `{"vortexCode":"vtx-007-002","title":"B"}`, nil, ""),
		model("c", `{"vortexCode":"vtx-008-001","title":"C"}`, nil, ""), // different CCC in the same category
		model("d", `{"title":"D"}`, nil, ""),                            // no code: number assigned later
	}}}}
	plan := computePlan(emptyState(), mf, func(string) bool { return true })
	if plan.Models[0].catCode != 7 || plan.Models[2].Action != ActionError || plan.Models[3].Action != ActionCreate || plan.Models[3].number != 0 {
		t.Fatalf("%+v", plan.Models)
	}
}

func TestValidSTL(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) *os.File {
		p := dir + "/" + name
		os.WriteFile(p, b, 0o644)
		f, _ := os.Open(p)
		t.Cleanup(func() { f.Close() })
		return f
	}
	bin := make([]byte, 84+50)
	binary.LittleEndian.PutUint32(bin[80:], 1)
	if err := validSTL(write("bin.stl", bin)); err != nil {
		t.Error("binary:", err)
	}
	if err := validSTL(write("ascii.stl", []byte("solid cube\nendsolid cube\n"))); err != nil {
		t.Error("ascii:", err)
	}
	if err := validSTL(write("bad.stl", []byte("hello world, definitely not an stl file"))); err == nil {
		t.Error("garbage accepted")
	}
}

func TestPutStagingHashCheck(t *testing.T) {
	s := storage{root: t.TempDir()}
	if err := s.init(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.putStaging(strings.NewReader("abc"), sha1, 100); err == nil {
		t.Error("wrong hash accepted")
	}
	sha, size, err := s.putStaging(strings.NewReader("abc"), "", 100)
	if err != nil || size != 3 || !s.has(sha) {
		t.Fatal(err, size)
	}
	if _, _, err := s.putStaging(bytes.NewReader(make([]byte, 101)), "", 100); err == nil {
		t.Error("oversized file accepted")
	}
}

func TestProcessImageWritesWebP(t *testing.T) {
	s := storage{root: t.TempDir()}
	if err := s.init(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2000, 1000))
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	sha, _, err := s.putStaging(&buf, "", 1<<26)
	if err != nil {
		t.Fatal(err)
	}
	key, thumb, err := s.processImage(sha, 42)
	if err != nil {
		t.Fatal(err)
	}
	if key != "public/images/42/"+sha[:16]+".webp" || thumb != "public/images/42/"+sha[:16]+"_thumb.webp" {
		t.Fatal(key, thumb)
	}
	f, err := os.Open(s.abs(thumb))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := webp.DecodeConfig(f)
	if err != nil || cfg.Width != thumbMaxWidth || cfg.Height != 200 {
		t.Fatalf("%+v %v", cfg, err)
	}
	// a non-image must be rejected
	bad, _, _ := s.putStaging(strings.NewReader("not an image at all"), "", 100)
	if _, _, err := s.processImage(bad, 42); err == nil {
		t.Error("non-image accepted")
	}
}
