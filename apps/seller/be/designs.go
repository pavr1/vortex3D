package be

import (
	"context"
	"regexp"
	"time"
)

// designIDRe: id del diseño de litofanía; lo genera el navegador del cliente (letras y números).
var designIDRe = regexp.MustCompile(`^[a-z0-9]{12,32}$`)

// ValidDesignID dice si s es un id de diseño aceptable.
func ValidDesignID(s string) bool { return designIDRe.MatchString(s) }

func hasDesign(lines []QuoteLine) bool {
	for _, l := range lines {
		if l.Design != "" {
			return true
		}
	}
	return false
}

// DesignLine es la línea de un pedido a la que pertenece un diseño.
type DesignLine struct {
	Position int
	Name     string
	SizeKey  string // forma.tamaño.caras[.orientación]
	Qty      int
}

// OrderDesign busca, en el pedido code, la línea con ese diseño. ErrNotFound si no existe.
func (s *Store) OrderDesign(ctx context.Context, code, design string) (DesignLine, error) {
	var d DesignLine
	err := s.pool.QueryRow(ctx, `SELECT i.position, i.product_name, i.size_key, i.qty
		FROM order_items i JOIN orders o ON o.id=i.order_id
		WHERE o.code=$1 AND i.design_id=$2`, code, design).Scan(&d.Position, &d.Name, &d.SizeKey, &d.Qty)
	if err != nil {
		return d, ErrNotFound
	}
	return d, nil
}

// MarkFilesIfComplete marca el pedido como completo cuando todos sus diseños ya tienen archivos.
// done dice cuáles diseños (por id) ya están guardados.
func (s *Store) MarkFilesIfComplete(ctx context.Context, code string, done func(design string) bool) (bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT i.design_id FROM order_items i JOIN orders o ON o.id=i.order_id WHERE o.code=$1 AND i.design_id<>''`, code)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	all := true
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return false, err
		}
		if !done(d) {
			all = false
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	rows.Close()
	if all {
		if _, err := s.pool.Exec(ctx, `UPDATE orders SET files_ok=true WHERE code=$1`, code); err != nil {
			return false, err
		}
	}
	return all, nil
}

// AdminLine y AdminOrder son la vista del pedido para Pablo (no se exponen sin ADMIN_TOKEN).
type AdminLine struct {
	Position int    `json:"position"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Qty      int    `json:"qty"`
	Total    int    `json:"total"`
	Design   string `json:"design,omitempty"`
}

type AdminOrder struct {
	Code      string      `json:"code"`
	Status    string      `json:"status"`
	Name      string      `json:"name"`
	Phone     string      `json:"phone"`
	Delivery  string      `json:"delivery"`
	Province  string      `json:"province"`
	Canton    string      `json:"canton"`
	Address   string      `json:"address"`
	Notes     string      `json:"notes"`
	Subtotal  int         `json:"subtotal"`
	PayNow    int         `json:"pay_now"`
	FilesOK   bool        `json:"files_ok"`
	CreatedAt time.Time   `json:"created_at"`
	Lines     []AdminLine `json:"lines"`
}

// AdminOrders lista los últimos pedidos (más nuevos primero).
func (s *Store) AdminOrders(ctx context.Context, limit int) ([]AdminOrder, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `SELECT id, code, status, customer_name, phone, delivery, province, canton, address, notes, subtotal, pay_now, files_ok, created_at
		FROM orders ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminOrder
	ids := []int{}
	for rows.Next() {
		var o AdminOrder
		var id int
		if err := rows.Scan(&id, &o.Code, &o.Status, &o.Name, &o.Phone, &o.Delivery, &o.Province, &o.Canton, &o.Address, &o.Notes, &o.Subtotal, &o.PayNow, &o.FilesOK, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.Lines = []AdminLine{}
		out = append(out, o)
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i, id := range ids {
		lr, err := s.pool.Query(ctx, `SELECT position, product_code, product_name, qty, line_total, design_id FROM order_items WHERE order_id=$1 ORDER BY position`, id)
		if err != nil {
			return nil, err
		}
		for lr.Next() {
			var l AdminLine
			if err := lr.Scan(&l.Position, &l.Code, &l.Name, &l.Qty, &l.Total, &l.Design); err != nil {
				lr.Close()
				return nil, err
			}
			out[i].Lines = append(out[i].Lines, l)
		}
		lr.Close()
	}
	return out, nil
}
