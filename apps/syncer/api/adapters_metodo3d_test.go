package main

import "testing"

func TestMetodo3D(t *testing.T) {
	page := `<script>const CATEGORIES = [
  {"id":"a","name":"Pokémon 3D","folders":[{"name":"Gen 1","pack":"pk1"}]},
  {"id":"b","name":"Hogar","folders":[{"name":"Utensilios","drive":"https://drive.google.com/drive/folders/X1?usp=sharing"},{"name":"Vasos","pack":"v1"},{"name":"Vasos otra vez","pack":"v1"}]}
];
const ICONS = {};</script>`
	cats, err := parseM3DCategories(page)
	if err != nil || len(cats) != 2 || len(cats[1].Folders) != 3 || cats[1].Folders[0].Drive == "" {
		t.Fatalf("categories: %+v %v", cats, err)
	}
	js := `window.M3D_PACKS=window.M3D_PACKS||{};window.M3D_PACKS["v1"]={"name":"Vasos","chips":[],"nodes":[["i1","vaso_uno.jpg",-1,3,0],["z1","vaso_uno.zip",-1,2,12],["f0","Sub",-1,0,0],["i2","a.jpg",2,3,0],["s1","vaso dos.stl",2,1,3],["s2","vaso dos.rar",2,2,3],["t1","leeme.pdf",-1,4,0],["d1","Carpeta modelo",-1,4,0,1]],"img":"x.jpg"};`
	p, err := parseM3DPack(js)
	if err != nil || len(p.Nodes) != 8 {
		t.Fatalf("pack: %v %v", p, err)
	}
	got := m3dModels(p, "Hogar", cats[1].Folders[1], "https://s.test/")
	if len(got) != 4 {
		t.Fatalf("models = %d: %+v", len(got), got)
	}
	if got[0].Name != "vaso uno" || got[0].ImageURL != m3dThumb("i1") || got[0].STLURL != "https://drive.google.com/file/d/z1/view" {
		t.Errorf("model0 = %+v", got[0])
	}
	if got[1].Name != "vaso dos" || got[1].ImageURL != m3dThumb("i2") {
		t.Errorf("model1 = %+v", got[1])
	}
	if got[2].Name == got[1].Name {
		t.Errorf("duplicate names not told apart: %q", got[2].Name)
	}
	if got[3].STLURL != "https://drive.google.com/drive/folders/d1" {
		t.Errorf("folder entry = %+v", got[3])
	}
	pk := m3dModels(p, "Pokémon 3D", cats[0].Folders[0], "https://s.test/")
	if pk[0].License != "NotCom" {
		t.Errorf("brand pack license = %q", pk[0].License)
	}
}
