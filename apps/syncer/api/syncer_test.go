package main

import (
	"encoding/json"
	"testing"
)

func TestVortexCode(t *testing.T) {
	if got := formatVortexCode(1, 1, 1); got != "vtx1-001-001" {
		t.Fatalf("got %s", got)
	}
	if got := formatVortexCode(2, 1, 2); got != "vtx2-001-002" { // second source, same category: next number of the category
		t.Fatalf("got %s", got)
	}
	if got := formatVortexCode(12, 30, 105); got != "vtx12-030-105" {
		t.Fatalf("got %s", got)
	}
}

func TestNormKey(t *testing.T) {
	cases := map[string]string{
		"  Llavero   Abeja ": "llavero abeja",
		"Religión":           "religion",
		"Pokémon  Gen 1":     "pokemon gen 1",
	}
	for in, want := range cases {
		if got := normKey(in); got != want {
			t.Errorf("normKey(%q) = %q, want %q", in, got, want)
		}
	}
	if slugify("Éxitos virales!") != "exitos-virales" {
		t.Errorf("slugify: %q", slugify("Éxitos virales!"))
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		r    RawModel
		want string
	}{
		{RawModel{Name: "Llavero Abeja", License: "COM", Evidence: "source says so"}, LicCOM},
		{RawModel{Name: "Goku Super Saiyan", License: "COM"}, LicCOM}, // an explicit statement of the source wins
		{RawModel{Name: "Goku Super Saiyan"}, LicNotCOM},
		{RawModel{Name: "Whatever", Category: "Pokemon"}, LicNotCOM},
		{RawModel{Name: "Baby Giraffe", Category: "animales"}, LicNotSet},
		{RawModel{Name: "Cosa", License: "not_com"}, LicNotCOM},
	}
	for _, c := range cases {
		if got, _ := classify(c.r); got != c.want {
			t.Errorf("classify(%+v) = %s, want %s", c.r, got, c.want)
		}
	}
}

func TestParseFeed(t *testing.T) {
	for _, in := range []string{
		`[{"category":"a","name":"x","stlUrl":"https://e/x.stl"}]`,
		`{"models":[{"category":"a","name":"x","stlUrl":"https://e/x.stl"}]}`,
	} {
		l, err := parseFeed(json.RawMessage(in))
		if err != nil || len(l) != 1 || l[0].STLURL != "https://e/x.stl" {
			t.Errorf("parseFeed(%s) = %+v, %v", in, l, err)
		}
	}
	if _, err := parseFeed(json.RawMessage(`"nope"`)); err == nil {
		t.Error("expected an error for a bad feed")
	}
}

func TestLikePattern(t *testing.T) {
	if got := likePattern(" 50%_x "); got != `%50\%\_x%` {
		t.Errorf("likePattern: %q", got)
	}
	if likePattern("  ") != "" {
		t.Error("empty search must stay empty")
	}
	if got := likePattern(normKey("Llavero Ábeja")); got != "%llavero abeja%" {
		t.Errorf("accent-insensitive term: %q", got)
	}
}

func TestPubliclyVisible(t *testing.T) {
	cases := []struct {
		lic, status string
		m, c, cat   bool
		want        bool
	}{
		{LicCOM, "active", true, true, true, true},
		{LicCOM, "active", false, true, true, false}, // model disabled by hand wins over the license
		{LicCOM, "active", true, true, false, false}, // category disabled hides all its models
		{LicCOM, "active", true, false, true, false},
		{LicCOM, "discontinued", true, true, true, false},
		{LicNotCOM, "active", true, true, true, false},
		{LicNotSet, "active", true, true, true, false},
	}
	for i, c := range cases {
		if got := publiclyVisible(defaultShow(), c.lic, c.status, c.m, c.c, c.cat); got != c.want {
			t.Errorf("case %d: got %v want %v", i, got, c.want)
		}
	}
}

func TestSuggestCategory(t *testing.T) {
	cases := []struct {
		cat, name string
		want      int
	}{
		{"abejas", "", 1},
		{"otros modelos", "Llavero de abeja", 1},
		{"pokemon", "Pikachu", 2},
		{"otros modelos", "Llavero de muñeco de nieve navideño", 9},
		{"llavero", "Llavero de calabaza espeluznante", 10},
		{"gta", "Llavero GTA IV", 3},
		{"flexy", "", 13},
		{"lamparas", "", 8},
		{"otros modelos", "Soporte de celular", 7},
		{"otros modelos", "Pieza rara", 0},
		{"hogar-y-organizacion", "", 7},
		{"fan art", "", 14},
		// long tail of "otros modelos": names of characters, people, religion, teams, car models...
		{"otros modelos", "Casco de Green Ranger", 2},
		{"otros modelos", "Shinobu tejida multipartes", 2},
		{"otros modelos", "Gogeta chibi", 2},
		{"otros modelos", "Llavero Messi No AMS", 11},
		{"otros modelos", "Llavero Argentina", 11},
		{"otros modelos", "Nossa Senhora de Fátima Chibi", 14},
		{"otros modelos", "Billie Eilish", 14},
		{"otros modelos", "Dodge Challenger SRT — Lowpoly", 5},
		{"otros modelos", "Resident Evil – Beretta 92F Samurai Edge", 3},
		{"otros modelos", "Men in Black Diorama", 4},
		{"otros modelos", "Little Oogie Boogie", 10},
		{"otros modelos", "Rudolph, guardián del trineo", 9},
		{"otros modelos", "Cubo de Rubik de 20 cm", 13},
		{"otros modelos", "Contenedor de pastillas de viaje", 7},
		{"otros modelos", "Zeus", 12},
		{"otros modelos", "Capybara", 1},
		{"otros modelos", "Tarjeta de cumpleaños sorpresa", 0},
	}
	for _, c := range cases {
		if got := suggestCategory(c.cat, c.name); got != c.want {
			t.Errorf("suggestCategory(%q,%q) = %d, want %d", c.cat, c.name, got, c.want)
		}
	}
}

func TestProductTypeAndTags(t *testing.T) {
	if got := detectProductType("Llavero de abeja", "otros modelos"); got != "Llavero" {
		t.Errorf("got %q", got)
	}
	if got := detectProductType("Imán de nevera", ""); got != "Imán" {
		t.Errorf("got %q", got)
	}
	if got := detectProductType("Lámpara de luna", ""); got != "Lámpara" {
		t.Errorf("got %q", got)
	}
	if got := detectProductType("Dragón sentado", "otros modelos"); got != "" {
		t.Errorf("got %q", got)
	}
	tags := buildTags("abejas", "Llavero de abeja")
	if len(tags) != 1 || tags[0] != "abejas" {
		t.Errorf("tags %v", tags)
	}
	tags = buildTags("otros modelos", "Llavero Pikachu")
	if len(tags) != 1 || tags[0] != "pikachu" {
		t.Errorf("tags %v", tags)
	}
}

func TestShowSettings(t *testing.T) {
	s := defaultShow()
	if got := s.shownLicenses(); len(got) != 1 || got[0] != LicCOM {
		t.Fatalf("default: %v", got)
	}
	s[LicNotSet] = true
	if got := s.shownLicenses(); len(got) != 2 || got[1] != LicNotSet {
		t.Fatalf("with NotSet: %v", got)
	}
	if !publiclyVisible(s, LicNotSet, "active", true, true, true) || publiclyVisible(s, LicNotCOM, "active", true, true, true) {
		t.Fatal("NotSet should show, NotCom not")
	}
	if publiclyVisible(s, LicNotSet, "active", false, true, true) { // manual switch still wins
		t.Fatal("disabled model must stay hidden")
	}
	s[LicCOM] = false
	if got := s.shownLicenses(); len(got) != 1 || got[0] != LicNotSet {
		t.Fatalf("Com off: %v", got)
	}
}

func TestWebAdapters(t *testing.T) {
	bundle := `x={id:"stl-a",title:"Marvel",verified:!0,imageUrl:"/img/a.jpg",fileCount:"680+ heroes",description:"Heroes \"and\" villains",externalUrl:"https://drive.google.com/drive/folders/AAA"},{id:"stl-b",title:"Christmas",imageUrl:"https://x/b.png",fileCount:"Exclusive",description:"Xmas"},{id:"bonus-c",title:"Skip me"}`
	got, err := parseVyralBundle(bundle, "https://site.test")
	if err != nil || len(got) != 2 {
		t.Fatalf("vyral: %v %v", got, err)
	}
	if got[0].Name != "Marvel" || got[0].STLURL != "https://drive.google.com/drive/folders/AAA" || got[0].ImageURL != "https://site.test/img/a.jpg" || got[0].License != "NotCom" {
		t.Errorf("vyral[0] = %+v", got[0])
	}
	if got[1].STLURL != "" || got[1].License != "" {
		t.Errorf("vyral[1] = %+v", got[1])
	}
	base, _ := checkHTTP("https://example.test/packs/")
	page := `<h2>Animals</h2><div><img src="/i/bee.jpg"><a href="https://drive.google.com/drive/folders/XYZ">Bee pack</a></div>
	<h2>Cars</h2><a href="car.stl"><img src="c.png"> Car</a><a href="/about">About</a><a href="https://drive.google.com/drive/folders/XYZ">dup</a>`
	models, err := parseHTMLPage(base, page)
	if err != nil || len(models) != 2 {
		t.Fatalf("html: %v %v", models, err)
	}
	if models[0].Category != "Animals" || models[0].Name != "Bee pack" || models[0].ImageURL != "https://example.test/i/bee.jpg" {
		t.Errorf("html[0] = %+v", models[0])
	}
	if models[1].Category != "Cars" || models[1].STLURL != "https://example.test/packs/car.stl" || models[1].Name != "Car" {
		t.Errorf("html[1] = %+v", models[1])
	}
	if _, err := parseHTMLPage(base, `<html><div id="root"></div></html>`); err == nil {
		t.Error("a page without links must be an error")
	}
	if !looksLikeHTML("text/html; charset=utf-8", []byte("{}")) || !looksLikeHTML("application/json", []byte("\n <!doctype html>")) || looksLikeHTML("application/json", []byte(`{"a":1}`)) {
		t.Error("looksLikeHTML")
	}
}

func TestNormCode(t *testing.T) {
	for in, want := range map[string]string{"VTX1-001-001": "vtx1-1-1", "vtx2-02-010": "vtx2-2-10", "vtx1-1-1": "vtx1-1-1", "VTX": "vtx"} {
		if got := normCode(in); got != want {
			t.Errorf("normCode(%q)=%q want %q", in, got, want)
		}
	}
}

func TestFullCode(t *testing.T) {
	for in, want := range map[string]string{
		"vtx1-003-001": "vtx1-3-1", "VTX1-3-1": "vtx1-3-1", "vtx-02-001": "vtx-2-1",
		"vtx1-003": "", "vtx1-3": "", "vtx1-003-0010": "vtx1-3-10", "llavero": "",
	} {
		if got := fullCode(in); got != want {
			t.Errorf("fullCode(%q)=%q want %q", in, got, want)
		}
	}
	if fullCode("vtx1-003-001") == fullCode("vtx1-003-0010") {
		t.Error("full code must not match a longer one")
	}
}
