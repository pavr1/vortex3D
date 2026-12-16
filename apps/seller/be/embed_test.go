package be

import "testing"

func cos(a, b []float32) float64 {
	var s float64
	for i := range a {
		s += float64(a[i]) * float64(b[i])
	}
	return s
}

func TestEmbedSimilarity(t *testing.T) {
	perro := Embed("Llavero Perro Pastor Alemán Llaveros")
	cerca := cos(Embed("perrito"), perro)
	lejos := cos(Embed("tortuga"), perro)
	if cerca <= lejos {
		t.Fatalf("perrito debería parecerse más a perro (%.2f) que tortuga (%.2f)", cerca, lejos)
	}
	if typo := cos(Embed("perrro"), perro); typo < MinScore {
		t.Fatalf("un error de escritura debería superar el umbral: %.2f < %.2f", typo, MinScore)
	}
	if n := cos(Embed("perro"), Embed("perro")); n < 0.999 {
		t.Fatalf("un vector contra sí mismo debe dar 1, dio %.3f", n)
	}
}

func TestNormalize(t *testing.T) {
	if got := Normalize("Lámpara de Luna, ¡Niño!"); got != "lampara de luna nino" {
		t.Fatalf("normalize: %q", got)
	}
}
