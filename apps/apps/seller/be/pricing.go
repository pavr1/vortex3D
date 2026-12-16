package be

import "sort"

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
}

type QuoteLine struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Qty   int    `json:"qty"`
	Unit  int    `json:"unit"`
	Total int    `json:"total"`
}

type Quote struct {
	Lines                  []QuoteLine `json:"lines"`
	Subtotal               int         `json:"subtotal"`
	FreeShipping           bool        `json:"free_shipping"`
	MissingForFreeShipping int         `json:"missing_for_free_shipping"`
	MadeToOrder            bool        `json:"made_to_order"`
	LeadDays               int         `json:"lead_days"`
}

// priceItem es lo que necesita el cálculo de cada producto del pedido.
type priceItem struct {
	Code        string
	Name        string
	Category    string
	Fixed       *int
	Tiers       []Tier
	MadeToOrder bool
	LeadDays    int
}

// buildQuote calcula líneas y totales. El precio por cantidad se aplica sobre el total de
// unidades de la misma categoría (ej.: 2 llaveros distintos cuentan como 2 llaveros).
func buildQuote(items []QuoteItem, info map[string]priceItem, freeMin int) Quote {
	perCat := map[string]int{}
	for _, it := range items {
		if p, ok := info[it.Code]; ok && it.Qty > 0 {
			perCat[p.Category] += it.Qty
		}
	}
	q := Quote{Lines: []QuoteLine{}}
	for _, it := range items {
		p, ok := info[it.Code]
		if !ok || it.Qty < 1 {
			continue
		}
		unit := 0
		if p.Fixed != nil {
			unit = *p.Fixed
		} else {
			unit = unitPrice(p.Tiers, perCat[p.Category])
		}
		q.Lines = append(q.Lines, QuoteLine{Code: it.Code, Name: p.Name, Qty: it.Qty, Unit: unit, Total: unit * it.Qty})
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
	}
	return q
}
