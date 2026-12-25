package be

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Limits for a direct order. Keep them small: this endpoint is public.
const (
	maxOrderLines = 30
	maxLineQty    = 99
	maxOrderUnits = 200
	maxNameLen    = 80
	maxPlaceLen   = 40
	maxAddressLen = 200
	maxNotesLen   = 500
)

// ErrInvalidOrder wraps every validation failure; its message is safe to show to the customer.
var ErrInvalidOrder = errors.New("pedido inválido")

// ValidationError is a customer-facing validation message (Spanish).
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }
func (e *ValidationError) Unwrap() error { return ErrInvalidOrder }

func bad(format string, a ...any) error { return &ValidationError{fmt.Sprintf(format, a...)} }

// OrderInput is what the customer sends. It never carries prices.
type OrderInput struct {
	Name      string      `json:"name"`
	Phone     string      `json:"phone"`
	Delivery  string      `json:"delivery"` // "shipping" or "pickup"
	Province  string      `json:"province"`
	Canton    string      `json:"canton"`
	Address   string      `json:"address"`
	Notes     string      `json:"notes"`
	PhotoLate bool        `json:"photo_later"` // lithophane: the customer will send the photo afterwards
	Items     []QuoteItem `json:"items"`
}

var nonDigits = regexp.MustCompile(`\D`)

// cleanText trims, collapses whitespace and drops control characters.
func cleanText(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// cleanNotes keeps line breaks but drops other control characters.
func cleanNotes(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

// NormalizePhone returns the 8-digit Costa Rica number (accepts +506 / 506 prefix, spaces and dashes).
func NormalizePhone(s string) (string, bool) {
	d := nonDigits.ReplaceAllString(s, "")
	if len(d) == 11 && strings.HasPrefix(d, "506") {
		d = d[3:]
	}
	if len(d) != 8 || d[0] == '0' {
		return "", false
	}
	return d, true
}

// ValidateOrder cleans and checks the customer input. Duplicate codes are merged.
func ValidateOrder(in OrderInput) (OrderInput, error) {
	out := OrderInput{PhotoLate: in.PhotoLate}
	out.Name = cleanText(in.Name)
	if n := utf8.RuneCountInString(out.Name); n < 2 || n > maxNameLen {
		return out, bad("Escribí tu nombre (entre 2 y %d letras).", maxNameLen)
	}
	ph, ok := NormalizePhone(in.Phone)
	if !ok {
		return out, bad("Escribí un teléfono de 8 dígitos, por ejemplo 8844-3317.")
	}
	out.Phone = ph
	switch in.Delivery {
	case "shipping", "pickup":
		out.Delivery = in.Delivery
	default:
		return out, bad("Elegí si querés envío o recoger.")
	}
	out.Province, out.Canton = cleanText(in.Province), cleanText(in.Canton)
	out.Address = cleanText(in.Address)
	if out.Delivery == "shipping" {
		if out.Province == "" || out.Canton == "" || out.Address == "" {
			return out, bad("Para el envío necesitamos provincia, cantón y dirección con señas.")
		}
	} else {
		out.Province, out.Canton, out.Address = "", "", "" // do not keep what is not needed
	}
	if utf8.RuneCountInString(out.Province) > maxPlaceLen || utf8.RuneCountInString(out.Canton) > maxPlaceLen {
		return out, bad("Provincia o cantón demasiado largos.")
	}
	if utf8.RuneCountInString(out.Address) > maxAddressLen {
		return out, bad("La dirección es demasiado larga (máximo %d caracteres).", maxAddressLen)
	}
	out.Notes = cleanNotes(in.Notes)
	if utf8.RuneCountInString(out.Notes) > maxNotesLen {
		return out, bad("Las notas son demasiado largas (máximo %d caracteres).", maxNotesLen)
	}
	if len(in.Items) == 0 {
		return out, bad("Tu pedido está vacío.")
	}
	if len(in.Items) > maxOrderLines {
		return out, bad("Demasiadas líneas en el pedido (máximo %d).", maxOrderLines)
	}
	idx := map[string]int{}
	units := 0
	for _, it := range in.Items {
		code := strings.ToLower(strings.TrimSpace(it.Code))
		if code == "" || len(code) > 20 {
			return out, bad("Hay un modelo sin código válido.")
		}
		if it.Qty < 1 || it.Qty > maxLineQty {
			return out, bad("La cantidad de cada modelo debe ser de 1 a %d.", maxLineQty)
		}
		size := strings.TrimSpace(it.Size)
		if len(size) > 40 {
			return out, bad("Hay un tamaño inválido en el pedido.")
		}
		design := strings.ToLower(strings.TrimSpace(it.Design))
		if design != "" && (code != LithoCode || !designIDRe.MatchString(design)) {
			return out, bad("El diseño de la litofanía no es válido.")
		}
		if code == LithoCode && design == "" {
			return out, bad("Falta el diseño de tu litofanía (fotos y encuadre). Armala de nuevo en la página.")
		}
		units += it.Qty
		ik := code + "|" + strings.ToLower(size) + "|" + design
		if i, dup := idx[ik]; dup {
			out.Items[i].Qty += it.Qty
			if out.Items[i].Qty > maxLineQty {
				return out, bad("La cantidad de cada modelo debe ser de 1 a %d.", maxLineQty)
			}
			continue
		}
		idx[ik] = len(out.Items)
		out.Items = append(out.Items, QuoteItem{Code: code, Qty: it.Qty, Size: size, Design: design})
	}
	if units > maxOrderUnits {
		return out, bad("Demasiadas unidades en un solo pedido (máximo %d). Escribinos para pedidos grandes.", maxOrderUnits)
	}
	return out, nil
}

// OrderSummary is returned to the customer after the order is saved.
type OrderSummary struct {
	Code         string      `json:"code"`
	Lines        []QuoteLine `json:"lines"`
	Subtotal     int         `json:"subtotal"`
	FreeShipping bool        `json:"free_shipping"`
	ShippingNote string      `json:"shipping_note"`
	Total        int         `json:"total"`        // shipping is coordinated separately, so total == subtotal
	PaymentMode  string      `json:"payment_mode"` // "full" (100% upfront) or "split" (50% + 50%)
	PayNow       int         `json:"pay_now"`
	PayLater     int         `json:"pay_later"`
	MadeToOrder  bool        `json:"made_to_order"`
	LeadDays     int         `json:"lead_days"`
	PhotoLater   bool        `json:"photo_later"`
	Delivery     string      `json:"delivery"`
}

// summarize derives shipping and payment terms from a priced quote. Payment rule: orders without
// made-to-order items that are below the free-shipping threshold are paid 100% upfront; everything
// else is 50% to start and 50% before shipping.
func summarize(q Quote, in OrderInput) OrderSummary {
	s := OrderSummary{
		Lines: q.Lines, Subtotal: q.Subtotal, Total: q.Subtotal, FreeShipping: q.FreeShipping,
		MadeToOrder: q.MadeToOrder, LeadDays: q.LeadDays, Delivery: in.Delivery,
		PhotoLater: in.PhotoLate && q.MadeToOrder,
	}
	switch {
	case in.Delivery == "pickup":
		s.ShippingNote = "Recogés tu pedido, sin costo de envío."
	case q.FreeShipping:
		s.ShippingNote = "Envío gratis."
	default:
		s.ShippingNote = "Se coordina el envío por Correos de CR."
		if q.ShippingFee > 0 {
			s.ShippingNote = fmt.Sprintf("Envío por Correos de CR: ₡%d, se coordina y se suma al total.", q.ShippingFee)
		}
	}
	if !q.MadeToOrder && !q.FreeShipping {
		s.PaymentMode, s.PayNow = "full", q.Subtotal
	} else {
		s.PaymentMode = "split"
		s.PayNow = (q.Subtotal + 1) / 2
		s.PayLater = q.Subtotal - s.PayNow
	}
	return s
}

// CreateOrder validates, prices (server side) and stores an order in one transaction.
// The customer never sends prices.
func (s *Store) CreateOrder(ctx context.Context, raw OrderInput) (OrderSummary, error) {
	in, err := ValidateOrder(raw)
	if err != nil {
		return OrderSummary{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return OrderSummary{}, err
	}
	defer tx.Rollback(ctx)
	q, _, err := s.quote(ctx, tx, in.Items)
	if err != nil {
		return OrderSummary{}, &ValidationError{err.Error()}
	}
	sum := summarize(q, in)
	day := time.Now().In(crTime)
	var n int
	if err := tx.QueryRow(ctx, `INSERT INTO order_counters(day, n) VALUES($1,1)
		ON CONFLICT(day) DO UPDATE SET n = order_counters.n + 1 RETURNING n`, day.Format("2006-01-02")).Scan(&n); err != nil {
		return OrderSummary{}, err
	}
	sum.Code = OrderCode(day, n)
	var id int
	if err := tx.QueryRow(ctx, `INSERT INTO orders(code, customer_name, phone, delivery, province, canton, address, notes,
		photo_later, subtotal, free_shipping, payment_mode, pay_now, pay_later, made_to_order, lead_days, files_ok)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17) RETURNING id`,
		sum.Code, in.Name, in.Phone, in.Delivery, in.Province, in.Canton, in.Address, in.Notes,
		sum.PhotoLater, sum.Subtotal, sum.FreeShipping, sum.PaymentMode, sum.PayNow, sum.PayLater, sum.MadeToOrder, sum.LeadDays, !hasDesign(sum.Lines)).Scan(&id); err != nil {
		return OrderSummary{}, err
	}
	for i, l := range sum.Lines {
		if _, err := tx.Exec(ctx, `INSERT INTO order_items(order_id, position, product_code, product_name, qty, unit_price, line_total, design_id, size_key)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, id, i, l.Code, l.Name, l.Qty, l.Unit, l.Total, l.Design, l.Size); err != nil {
			return OrderSummary{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return OrderSummary{}, err
	}
	return sum, nil
}

// Costa Rica has no daylight saving time, so a fixed offset is exact (and the runtime image has no tzdata).
var crTime = time.FixedZone("CST", -6*3600)

// OrderCode formats VX-YYMMDD-NNN.
func OrderCode(day time.Time, n int) string {
	return fmt.Sprintf("VX-%s-%03d", day.Format("060102"), n)
}
