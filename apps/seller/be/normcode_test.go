package be

import (
	"strings"
	"testing"
)

func TestNormCode(t *testing.T) {
	for in, want := range map[string]string{
		"VTX1-001-001": "vtx1-1-1", "vtx-02-001": "vtx-2-1", "vtx1-005-010": "vtx1-5-10",
		"vtx1-100": "vtx1-100", "VTX": "vtx", "vtx1-000-007": "vtx1-0-7", "dragon": "dragon",
	} {
		if got := normCode(in); got != want {
			t.Errorf("normCode(%q)=%q quiero %q", in, got, want)
		}
	}
}

func TestFullCode(t *testing.T) {
	for in, want := range map[string]string{
		"vtx1-003-001": "vtx1-3-1", "VTX1-3-1": "vtx1-3-1", "vtx-02-001": "vtx-2-1",
		"vtx1-003": "", "vtx1-3": "", "vtx1-003-0010": "vtx1-3-10", "llavero": "", "vtx1-003-001 x": "",
	} {
		if got := fullCode(in); got != want {
			t.Errorf("fullCode(%q)=%q quiero %q", in, got, want)
		}
	}
	if fullCode("vtx1-003-001") == fullCode("vtx1-003-0010") {
		t.Error("código completo no debe confundirse con uno más largo")
	}
}

func TestSearchTokens(t *testing.T) {
	for in, want := range map[string]string{
		"Groot": "groot", "  Dragón  Ball ": "dragon ball", "Pokémon-#163": "pokemon 163", "Árbol ñandú": "arbol nandu", "": "", "!!": "",
	} {
		if got := strings.Join(searchTokens(in), " "); got != want {
			t.Errorf("searchTokens(%q)=%q quiero %q", in, got, want)
		}
	}
}
