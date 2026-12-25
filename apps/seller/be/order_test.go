package be

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func goodOrder() OrderInput {
	return OrderInput{Name: "Ana Mora", Phone: "8844-3317", Delivery: "shipping", Province: "San José", Canton: "Escazú",
		Address: "100 m norte de la iglesia", Items: []QuoteItem{{"vtx-01-001", 2, "", ""}}}
}

func TestNormalizePhone(t *testing.T) {
	ok := map[string]string{"8844-3317": "88443317", "+506 8844 3317": "88443317", "50688443317": "88443317"}
	for in, want := range ok {
		if got, good := NormalizePhone(in); !good || got != want {
			t.Errorf("%q: got %q %v", in, got, good)
		}
	}
	for _, in := range []string{"", "1234", "08844331", "123456789012", "abc"} {
		if _, good := NormalizePhone(in); good {
			t.Errorf("%q should be invalid", in)
		}
	}
}

func TestValidateOrder(t *testing.T) {
	o, err := ValidateOrder(goodOrder())
	if err != nil || o.Phone != "88443317" {
		t.Fatalf("valid order rejected: %v %+v", err, o)
	}
	cases := map[string]func(*OrderInput){
		"name short":   func(i *OrderInput) { i.Name = "A" },
		"name long":    func(i *OrderInput) { i.Name = strings.Repeat("a", 81) },
		"bad phone":    func(i *OrderInput) { i.Phone = "123" },
		"bad delivery": func(i *OrderInput) { i.Delivery = "drone" },
		"no address":   func(i *OrderInput) { i.Address = " " },
		"long address": func(i *OrderInput) { i.Address = strings.Repeat("x", 201) },
		"long notes":   func(i *OrderInput) { i.Notes = strings.Repeat("x", 501) },
		"no items":     func(i *OrderInput) { i.Items = nil },
		"qty zero":     func(i *OrderInput) { i.Items = []QuoteItem{{"vtx-01-001", 0, "", ""}} },
		"qty too big":  func(i *OrderInput) { i.Items = []QuoteItem{{"vtx-01-001", 100, "", ""}} },
		"empty code":   func(i *OrderInput) { i.Items = []QuoteItem{{"", 1, "", ""}} },
		"too many lines": func(i *OrderInput) {
			i.Items = nil
			for n := 0; n < 31; n++ {
				i.Items = append(i.Items, QuoteItem{"vtx-01-001", 1, "", ""})
			}
		},
		"too many units": func(i *OrderInput) { i.Items = []QuoteItem{{"a", 99, "", ""}, {"b", 99, "", ""}, {"c", 5, "", ""}} },
	}
	for name, mut := range cases {
		in := goodOrder()
		mut(&in)
		_, err := ValidateOrder(in)
		if err == nil || !errors.Is(err, ErrInvalidOrder) {
			t.Errorf("%s: expected validation error, got %v", name, err)
		}
	}
}

func TestValidatePickupDropsAddressAndMergesDuplicates(t *testing.T) {
	in := goodOrder()
	in.Delivery = "pickup"
	in.Items = []QuoteItem{{"VTX-01-001", 1, "", ""}, {"vtx-01-001", 2, "", ""}, {"vtx-01-002", 1, "", ""}}
	o, err := ValidateOrder(in)
	if err != nil {
		t.Fatal(err)
	}
	if o.Address != "" || o.Province != "" {
		t.Errorf("pickup must not keep address: %+v", o)
	}
	if len(o.Items) != 2 || o.Items[0].Qty != 3 {
		t.Errorf("duplicates not merged: %+v", o.Items)
	}
}

func TestSummarizeTotalsAndPayment(t *testing.T) {
	fixed := 18500
	info := map[string]priceItem{
		"vtx-01-001": {Code: "vtx-01-001", Name: "Abeja", Category: "llaveros", Tiers: llTiers},
		"vtx-02-002": {Code: "vtx-02-002", Name: "Lito", Category: "litofanias", Fixed: &fixed, MadeToOrder: true, LeadDays: 4},
	}
	in := goodOrder()
	// 2 keychains = 5000, below 10000: 100% upfront, shipping coordinated
	s := summarize(buildQuote([]QuoteItem{{"vtx-01-001", 2, "", ""}}, info, 10000, 4000, defaultSizes), in)
	if s.Total != 5000 || s.PaymentMode != "full" || s.PayNow != 5000 || s.PayLater != 0 || s.FreeShipping ||
		s.ShippingNote != "Envío por Correos de CR: ₡4000, se coordina y se suma al total." {
		t.Fatalf("small order: %+v", s)
	}
	// 5 keychains = 10000 hits the threshold: split payment, free shipping
	s = summarize(buildQuote([]QuoteItem{{"vtx-01-001", 5, "", ""}}, info, 10000, 4000, defaultSizes), in)
	if s.Total != 10000 || s.PaymentMode != "split" || s.PayNow != 5000 || s.PayLater != 5000 || !s.FreeShipping || s.ShippingNote != "Envío gratis." {
		t.Fatalf("threshold order: %+v", s)
	}
	// lithophane: always split, odd totals round the deposit up and sum exactly
	in.PhotoLate = true
	s = summarize(buildQuote([]QuoteItem{{"vtx-02-002", 1, "", ""}, {"vtx-01-001", 1, "", ""}}, info, 10000, 4000, defaultSizes), in)
	if s.Total != 21500 || s.PayNow != 10750 || s.PayNow+s.PayLater != s.Total || !s.PhotoLater || s.LeadDays != 4 {
		t.Fatalf("lithophane order: %+v", s)
	}
	// pickup note
	in.Delivery = "pickup"
	if s = summarize(buildQuote([]QuoteItem{{"vtx-01-001", 1, "", ""}}, info, 10000, 4000, defaultSizes), in); !strings.Contains(s.ShippingNote, "Recogés") {
		t.Fatalf("pickup note: %q", s.ShippingNote)
	}
}

func TestOrderCode(t *testing.T) {
	d := time.Date(2026, 12, 24, 10, 0, 0, 0, crTime)
	if got := OrderCode(d, 7); got != "VX-261224-007" {
		t.Fatalf("got %s", got)
	}
}

func TestValidateOrderDesign(t *testing.T) {
	in := goodOrder()
	in.Items = []QuoteItem{{LithoCode, 1, "rect.P.2.v", "abcdef123456"}, {LithoCode, 1, "rect.P.2.v", "fedcba654321"}, {"vtx-01-001", 1, "", ""}}
	out, err := ValidateOrder(in)
	if err != nil || len(out.Items) != 3 {
		t.Fatalf("dos diseños distintos son líneas distintas: %v %+v", err, out.Items)
	}
	for name, items := range map[string][]QuoteItem{
		"litofanía sin diseño":       {{LithoCode, 1, "rect.P.2.v", ""}},
		"diseño en un llavero":       {{"vtx-01-001", 1, "", "abcdef123456"}},
		"id con mayúsculas o signos": {{LithoCode, 1, "rect.P.2.v", "../etc/passwd!!"}},
	} {
		in.Items = items
		if _, err := ValidateOrder(in); err == nil {
			t.Errorf("%s debería fallar", name)
		}
	}
}
