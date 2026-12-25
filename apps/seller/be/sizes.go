package be

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// SizePrice es un tamaño con su precio (tabla size_prices). Aplica a los modelos del Syncer que no son llaveros.
type SizePrice struct {
	Label string `json:"label"`
	Cm    int    `json:"cm"`
	Price int    `json:"price"`
}

// DefaultSize es el tamaño que se usa si el pedido no indica ninguno.
const DefaultSize = "S"

var defaultSizes = []SizePrice{{"S", 10, 15900}, {"M", 15, 17000}, {"L", 20, 19500}, {"XL", 30, 23500}}

// isSized: los modelos del Syncer que no son llaveros se venden por tamaño.
func isSized(origin, productType string) bool {
	return origin == "syncer" && !strings.EqualFold(strings.TrimSpace(productType), "llavero")
}

var sizeCache struct {
	sync.Mutex
	at   time.Time
	list []SizePrice
}

// Sizes devuelve los tamaños ordenados (caché de 30 s; si la tabla falla usa los precios de Finanzas (sources/propuesta-precios-vortex3d.md, 2026-12-24)).
func (s *Store) Sizes(ctx context.Context) []SizePrice {
	sizeCache.Lock()
	defer sizeCache.Unlock()
	if sizeCache.list != nil && time.Since(sizeCache.at) < 30*time.Second {
		return sizeCache.list
	}
	rows, err := s.pool.Query(ctx, `SELECT label, cm, price FROM size_prices ORDER BY sort`)
	if err != nil {
		if sizeCache.list != nil {
			return sizeCache.list
		}
		return defaultSizes
	}
	defer rows.Close()
	var out []SizePrice
	for rows.Next() {
		var z SizePrice
		if rows.Scan(&z.Label, &z.Cm, &z.Price) == nil {
			out = append(out, z)
		}
	}
	if len(out) == 0 {
		return defaultSizes
	}
	sizeCache.list, sizeCache.at = out, time.Now()
	return out
}

// decorate pone los tamaños y el precio "desde" (el del primer tamaño) a los productos por tamaño.
func (s *Store) decorate(ctx context.Context, ps []Product) {
	var sizes []SizePrice
	for i := range ps {
		if !ps[i].sized {
			continue
		}
		if sizes == nil {
			sizes = s.Sizes(ctx)
		}
		ps[i].Sizes = sizes
		ps[i].Price = sizes[0].Price
		ps[i].FixedPrice = false
	}
}

// findSize busca un tamaño por etiqueta (sin distinguir mayúsculas); vacío = tamaño por defecto.
func findSize(sizes []SizePrice, label string) (SizePrice, error) {
	if strings.TrimSpace(label) == "" {
		label = DefaultSize
	}
	for _, z := range sizes {
		if strings.EqualFold(z.Label, strings.TrimSpace(label)) {
			return z, nil
		}
	}
	return SizePrice{}, fmt.Errorf("tamaño inválido: %s", label)
}
