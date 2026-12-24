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
	q := buildQuote([]QuoteItem{{"vtx-01-001", 1}, {"vtx-01-002", 1}, {"vtx-02-002", 1}}, info, 10000)
	if q.Subtotal != 23500 || !q.FreeShipping || !q.MadeToOrder || q.LeadDays != 4 {
		t.Fatalf("quote inesperado: %+v", q)
	}
	small := buildQuote([]QuoteItem{{"vtx-01-001", 1}}, info, 10000)
	if small.Subtotal != 3000 || small.FreeShipping || small.MissingForFreeShipping != 7000 {
		t.Fatalf("quote chico inesperado: %+v", small)
	}
}
