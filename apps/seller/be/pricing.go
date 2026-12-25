package be

import (
	"fmt"
	"sort"
)

type Tier struct {
	MinQty    int `json:"min_qty"`
	UnitPrice int `json:"unit_price"`
}

// unitPrice devuelve el precio unitario para una cantidad: el escalón con mayor min_qty <= qty.
func unitPrice(tiers []Tier, qty int) int {
	if len(tiers) == 0 || qty < 1 {
		return 0
	}
	t := append([]Tier(nil), tiers...)
	sort.Slice(t, func(i, j int) bool { return t[i].MinQty < t[j].MinQty })
	price := t[0].UnitPrice
	for _, x := range t {
		if qty >= x.MinQty {
			price = x.UnitPrice
		}
	}
	return price
}

type QuoteItem struct {
	Code string `json:"code"`
	Qty  int    `json:"qty"`
	Size string `json:"size,omitempty"` // S, M, L, XL: solo para modelos por tamaño
	// Design liga la línea al diseño de litofanía del cliente (fotos, encuadre) que se sube después de crear el pedido.
	Design string `json:"design,omitempty"`
}

type QuoteLine struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Size   string `json:"size,omitempty"`
	Qty    int    `json:"qty"`
	Unit   int    `json:"unit"`
	Total  int    `json:"total"`
	Design string `json:"design,omitempty"`
}

type Quote struct {
	Lines                  []QuoteLine `json:"lines"`
	Subtotal               int         `json:"subtotal"`
	FreeShipping           bool        `json:"free_shipping"`
	MissingForFreeShipping int         `json:"missing_for_free_shipping"`
	ShippingFee            int         `json:"shipping_fee"` // lo que se cobra de envío (0 si es gratis)
	Total                  int         `json:"total"`        // subtotal + envío
	MadeToOrder            bool        `json:"made_to_order"`
	LeadDays               int         `json:"lead_days"`
}

// priceItem es lo que necesita el cálculo de cada producto del pedido.
type priceItem struct {
	Code        string
	Name        string
	Category    string
	Fixed       *int
	Sized       bool
	Tiers       []Tier
	Type        string
	TypeTiers   []Tier
	MadeToOrder bool
	LeadDays    int
}

// buildQuote calcula líneas y totales. El precio por cantidad se aplica sobre el total de
// unidades de la misma categoría (ej.: 2 llaveros distintos cuentan como 2 llaveros).
func buildQuote(items []QuoteItem, info map[string]priceItem, freeMin, shipFee int, sizes []SizePrice) Quote {
	perCat := map[string]int{}
	perType := map[string]int{}
	for _, it := range items {
		if p, ok := info[it.Code]; ok && it.Qty > 0 && !p.Sized {
			perCat[p.Category] += it.Qty
			perType[p.Type] += it.Qty
		}
	}
	q := Quote{Lines: []QuoteLine{}}
	for _, it := range items {
		p, ok := info[it.Code]
		if !ok || it.Qty < 1 {
			continue
		}
		unit := 0
		name := p.Name
		size := ""
		if it.Code == LithoCode {
			o, err := ParseLitho(it.Size)
			if err != nil {
				continue
			}
			unit, size, name = o.Price, o.Key(), o.Name()
		} else if p.Sized {
			z, err := findSize(sizes, it.Size)
			if err != nil { // el pedido ya se validó en Store.Quote; esto solo protege al cálculo
				continue
			}
			unit, size = z.Price, z.Label
			name = fmt.Sprintf("%s (%s %d cm)", p.Name, z.Label, z.Cm)
		} else if p.Fixed != nil {
			unit = *p.Fixed
		} else if len(p.Tiers) > 0 {
			unit = unitPrice(p.Tiers, perCat[p.Category])
		} else {
			unit = unitPrice(p.TypeTiers, perType[p.Type])
		}
		q.Lines = append(q.Lines, QuoteLine{Code: it.Code, Name: name, Size: size, Qty: it.Qty, Unit: unit, Total: unit * it.Qty, Design: it.Design})
		q.Subtotal += unit * it.Qty
		if p.MadeToOrder {
			q.MadeToOrder = true
			if p.LeadDays > q.LeadDays {
				q.LeadDays = p.LeadDays
			}
		}
	}
	q.FreeShipping = q.Subtotal >= freeMin
	if !q.FreeShipping {
		q.MissingForFreeShipping = freeMin - q.Subtotal
		q.ShippingFee = shipFee
	}
	q.Total = q.Subtotal + q.ShippingFee
	return q
}
