package be

import "testing"

var llTiers = []Tier{{1, 3000}, {2, 2500}, {4, 2000}}

func TestUnitPrice(t *testing.T) {
	cases := map[int]int{1: 3000, 2: 2500, 3: 2500, 4: 2000, 9: 2000}
	for q, want := range cases {
		if got := unitPrice(llTiers, q); got != want {
			t.Errorf("qty %d: got %d want %d", q, got, want)
		}
	}
}

func TestQuoteMixed(t *testing.T) {
	fixed := 18500
	info := map[string]priceItem{
		"vtx-01-001": {Code: "vtx-01-001", Name: "Abeja", Category: "llaveros", Tiers: llTiers},
		"vtx-01-002": {Code: "vtx-01-002", Name: "Ajolote", Category: "llaveros", Tiers: llTiers},
		"vtx-02-002": {Code: "vtx-02-002", Name: "Lito 15x10", Category: "litofanias", Fixed: &fixed, MadeToOrder: true, LeadDays: 4},
	}
	q := buildQuote([]QuoteItem{{"vtx-01-001", 1, "", ""}, {"vtx-01-002", 1, "", ""}, {"vtx-02-002", 1, "", ""}}, info, 10000, 4000, defaultSizes)
	if q.Subtotal != 23500 || !q.FreeShipping || q.ShippingFee != 0 || q.Total != 23500 || !q.MadeToOrder || q.LeadDays != 4 {
		t.Fatalf("quote inesperado: %+v", q)
	}
	small := buildQuote([]QuoteItem{{"vtx-01-001", 1, "", ""}}, info, 10000, 4000, defaultSizes)
	if small.Subtotal != 3000 || small.FreeShipping || small.MissingForFreeShipping != 7000 || small.ShippingFee != 4000 || small.Total != 7000 {
		t.Fatalf("quote chico inesperado: %+v", small)
	}
}

func TestQuoteSizes(t *testing.T) {
	info := map[string]priceItem{
		"vtx-01-001":   {Code: "vtx-01-001", Name: "Abeja", Category: "llaveros", Tiers: llTiers},
		"vtx1-005-001": {Code: "vtx1-005-001", Name: "Dragón", Category: "s05", Type: "Figura", Sized: true},
	}
	// 1 llavero + 1 dragón sin tamaño (= S) + 1 dragón XL
	q := buildQuote([]QuoteItem{{"vtx-01-001", 1, "", ""}, {"vtx1-005-001", 1, "", ""}, {"vtx1-005-001", 1, "XL", ""}}, info, 10000, 4000, defaultSizes)
	if q.Subtotal != 3000+15900+23500 || !q.FreeShipping {
		t.Fatalf("subtotal inesperado: %+v", q)
	}
	if q.Lines[1].Name != "Dragón (S 10 cm)" || q.Lines[2].Name != "Dragón (XL 30 cm)" || q.Lines[2].Size != "XL" {
		t.Fatalf("líneas inesperadas: %+v", q.Lines)
	}
	// los modelos por tamaño no entran en la escala por cantidad de los llaveros
	two := buildQuote([]QuoteItem{{"vtx-01-001", 1, "", ""}, {"vtx1-005-001", 3, "M", ""}}, info, 10000, 4000, defaultSizes)
	if two.Lines[0].Unit != 3000 || two.Lines[1].Total != 3*17000 {
		t.Fatalf("mezcla inesperada: %+v", two)
	}
}

func TestFindSize(t *testing.T) {
	if z, err := findSize(defaultSizes, ""); err != nil || z.Label != "S" {
		t.Fatalf("por defecto: %v %v", z, err)
	}
	if z, err := findSize(defaultSizes, "m"); err != nil || z.Price != 17000 {
		t.Fatalf("m: %v %v", z, err)
	}
	if _, err := findSize(defaultSizes, "XXL"); err == nil {
		t.Fatal("XXL debería fallar")
	}
	if !isSized("syncer", "Figura") || !isSized("syncer", "") || isSized("syncer", " Llavero ") || isSized("seed", "Figura") {
		t.Fatal("isSized")
	}
}

func TestLitho(t *testing.T) {
	cases := map[string]int{"rect.P.2": 23500, "rect.P.4.v": 26000, "hexagono.L.2": 26000, "rect.P.1": 22500, "corazon.L.1": 23500, "curva.P.1": 19000, "curva.L.1.h": 21000, "tematico.P.2": 23500, "tematico.M.1.v": 24500}
	for k, want := range cases {
		o, err := ParseLitho(k)
		if err != nil || o.Price != want {
			t.Errorf("%s: got %+v err %v want %d", k, o, err, want)
		}
	}
	for _, bad := range []string{"", "rect.P", "rect.X.2", "rect.P.3", "corazon.P.2.h", "nada.P.2", "corazon.M.4", "tematico.L.4.h", "rect.M.4.v", "rect.P.4.h", "cuadrado.P.4", "curva.P.4.v", "curva.M.2"} {
		if _, err := ParseLitho(bad); err == nil {
			t.Errorf("%q debería fallar", bad)
		}
	}
	info := map[string]priceItem{LithoCode: {Code: LithoCode, Name: "Lito", Category: "litofanias", MadeToOrder: true, LeadDays: 4}}
	q := buildQuote([]QuoteItem{{LithoCode, 2, "circulo.M.2", ""}}, info, 10000, 4000, defaultSizes)
	if q.Subtotal != 46000 || !q.FreeShipping || q.Lines[0].Size != "circulo.M.2" {
		t.Fatalf("quote lito: %+v", q)
	}
}
