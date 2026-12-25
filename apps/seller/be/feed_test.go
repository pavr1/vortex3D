package be

import (
	"image"
	"testing"
)

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{"Personajes y franquicias": "personajes-y-franquicias", "Iluminación": "iluminacion", "  Hogar / Deco ": "hogar-deco"} {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q)=%q, quiero %q", in, got, want)
		}
	}
}

func TestResizeCover(t *testing.T) {
	out := ResizeCover(image.NewRGBA(image.Rect(0, 0, 2000, 1000)), 480)
	if b := out.Bounds(); b.Dx() != 480 || b.Dy() != 480 {
		t.Fatalf("tamaño %v", b)
	}
	small := ResizeCover(image.NewRGBA(image.Rect(0, 0, 100, 300)), 480)
	if b := small.Bounds(); b.Dx() != 100 {
		t.Fatalf("no debe agrandar: %v", b)
	}
}

func TestQuoteByType(t *testing.T) {
	tiers := []Tier{{1, 3000}, {2, 2500}, {4, 2000}}
	info := map[string]priceItem{
		"a": {Code: "a", Category: "c-animales", Type: "Llavero", TypeTiers: tiers},
		"b": {Code: "b", Category: "c-hogar", Type: "Llavero", TypeTiers: tiers},
	}
	q := buildQuote([]QuoteItem{{"a", 2, "", ""}, {"b", 2, "", ""}}, info, 10000, 4000, defaultSizes)
	if q.Subtotal != 8000 || q.FreeShipping || q.ShippingFee != 4000 || q.Total != 12000 { // 4 llaveros de categorías distintas cuentan juntos: 4 x 2000
		t.Fatalf("subtotal %d", q.Subtotal)
	}
}
