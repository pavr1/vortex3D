// Package be es la capa de negocio de Vortex Seller: acceso a PostgreSQL (con pgvector),
// búsqueda por similitud, precios por cantidad y carga de datos iniciales.
package be

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("no encontrado")

type Store struct {
	pool *pgxpool.Pool
	emb  Embedder // embedder for the knowledge base and chat search (default HashEmbedder)
}

func Open(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool, emb: HashEmbedder{}}, nil
}

// SetEmbedder replaces the knowledge-base embedder. Its dimension must match kb_chunks.embedding;
// run a KB sync afterwards (the chunk hash includes the embedder name, so everything is re-embedded).
func (s *Store) SetEmbedder(e Embedder) { s.emb = e }

func (s *Store) Embedder() Embedder { return s.emb }

func (s *Store) Close()                         { s.pool.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

type Media struct {
	Path         string `json:"path"`
	Caption      string `json:"caption"`
	Illustrative bool   `json:"illustrative"`
}

type Category struct {
	Code        string  `json:"code"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	MadeToOrder bool    `json:"made_to_order"`
	LeadDays    int     `json:"lead_days"`
	Notice      string  `json:"notice,omitempty"`
	Count       int     `json:"count"`
	Cover       string  `json:"cover"`
	FromPrice   int     `json:"from_price"`
	Tiers       []Tier  `json:"tiers"`
	Media       []Media `json:"media"`
}

type Product struct {
	Code         string      `json:"code"`
	Category     string      `json:"category"`
	CategoryName string      `json:"category_name"`
	Name         string      `json:"name"`
	Title        string      `json:"title,omitempty"`
	Description  string      `json:"description"`
	SizeLabel    string      `json:"size_label,omitempty"`
	Price        int         `json:"price"`       // precio de 1 unidad
	FixedPrice   bool        `json:"fixed_price"` // true: no cambia con la cantidad
	Colors       []string    `json:"colors"`
	Facts        []string    `json:"facts"`
	Image        string      `json:"image"`
	Images       []string    `json:"images"`
	Illustrative bool        `json:"illustrative"`
	Featured     bool        `json:"featured"`
	MadeToOrder  bool        `json:"made_to_order"`
	LeadDays     int         `json:"lead_days"`
	ProductType  string      `json:"product_type,omitempty"`
	Tags         []string    `json:"tags"`
	Sizes        []SizePrice `json:"sizes,omitempty"` // solo modelos del Syncer que no son llaveros
	sized        bool
	Score        float64 `json:"score,omitempty"`
}

type Filter struct {
	Category string
	Q        string
	Featured bool
	Type     string
	HasImage bool
	Tag      string
	Sort     string // "code" (default), "random", "featured"
	Limit    int
	Offset   int
}

const productSelect = `
SELECT p.code, c.slug, c.name, p.name, COALESCE(p.title,''), p.description, COALESCE(p.size_label,''),
  COALESCE(p.price, (SELECT t.unit_price FROM price_tiers t WHERE t.category_id=c.id ORDER BY t.min_qty LIMIT 1),
    (SELECT t.unit_price FROM type_tiers t WHERE t.product_type=p.product_type ORDER BY t.min_qty LIMIT 1), 0),
  p.price IS NOT NULL, p.colors, p.facts, COALESCE(p.image,''),
  ARRAY(SELECT i.path FROM product_images i WHERE i.product_id=p.id ORDER BY i.position),
  p.illustrative, p.featured, c.made_to_order, c.lead_days, p.product_type, p.tags,
  (p.origin='syncer' AND lower(btrim(p.product_type))<>'llavero')`

func scanProduct(row pgx.Row, extra ...any) (Product, error) {
	var p Product
	dest := []any{&p.Code, &p.Category, &p.CategoryName, &p.Name, &p.Title, &p.Description, &p.SizeLabel,
		&p.Price, &p.FixedPrice, &p.Colors, &p.Facts, &p.Image, &p.Images,
		&p.Illustrative, &p.Featured, &p.MadeToOrder, &p.LeadDays, &p.ProductType, &p.Tags, &p.sized}
	if err := row.Scan(append(dest, extra...)...); err != nil {
		return p, err
	}
	if p.Colors == nil {
		p.Colors = []string{}
	}
	if p.Facts == nil {
		p.Facts = []string{}
	}
	if p.Tags == nil {
		p.Tags = []string{}
	}
	if p.Images == nil || len(p.Images) == 0 {
		p.Images = []string{}
		if p.Image != "" {
			p.Images = []string{p.Image}
		}
	}
	return p, nil
}

// buildFilter arma los argumentos, el WHERE, la expresión de score y el ORDER BY de un listado; Products y Facets lo comparten.
func buildFilter(f Filter, fuzzy, needScore bool) (args []any, where []string, scoreExpr, order, q string) {
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	where = []string{"p.sellable", "p.active", "c.active"}
	if f.Category != "" {
		where = append(where, "c.slug = "+arg(f.Category))
	}
	if f.Featured {
		where = append(where, "p.featured")
	}
	if f.HasImage {
		where = append(where, "COALESCE(p.image,'') <> ''")
	}
	if f.Type != "" {
		where = append(where, "p.product_type = "+arg(f.Type))
	}
	if f.Tag != "" {
		where = append(where, arg(f.Tag)+" = ANY(p.tags)")
	}
	scoreExpr = "0::float8"
	order = "p.code"
	q = strings.TrimSpace(f.Q)
	if len(q) > 80 {
		q = q[:80]
	}
	if fc := fullCode(q); fc != "" {
		// código vtx completo: coincidencia exacta y única, sin búsqueda por contenido.
		where = append(where, codeNormSQL+" = "+arg(fc))
	} else if q != "" {
		toks := searchTokens(q)
		codeLike, codeMatch := "", ""
		if len(toks) == 0 || !fuzzy {
			codeLike = arg("%" + escapeLike(normCode(q)) + "%")
			codeMatch = "(" + codeNormSQL + " LIKE " + codeLike + ")"
		}
		if needScore {
			vec := arg(VectorLiteral(Embed(q)))
			scoreExpr = fmt.Sprintf("COALESCE(1 - (p.embedding <=> %s::vector), 0)::float8", vec)
		}
		if len(toks) == 0 {
			where = append(where, codeMatch)
			order = "p.code"
		} else if !fuzzy {
			// Todas las palabras deben aparecer como palabra (o prefijo de palabra) en nombre, tags, tipo o descripción.
			var conds []string
			var nameConds []string
			for _, t := range toks {
				re := arg(`\m` + t)
				conds = append(conds, searchHaystack+" ~ "+re)
				nameConds = append(nameConds, searchNameHay+" ~ "+re)
			}
			where = append(where, "("+codeMatch+" OR ("+strings.Join(conds, " AND ")+"))")
			order = "(" + codeNormSQL + " LIKE " + codeLike + ") DESC, (" + strings.Join(nameConds, " AND ") + ") DESC, score DESC, p.code"
		} else {
			var conds []string
			var sims []string
			for _, t := range toks {
				ta := arg(t)
				conds = append(conds, "word_similarity("+ta+", "+searchNameHay+") >= "+fmt.Sprintf("%.2f", FuzzyMin))
				sims = append(sims, "word_similarity("+ta+", "+searchNameHay+")")
			}
			where = append(where, "("+strings.Join(conds, " AND ")+")")
			order = strings.Join(sims, " + ") + " DESC, score DESC, p.code"
		}
	} else {
		switch f.Sort {
		case "random":
			order = "random()"
		case "featured":
			order = "p.featured DESC, p.code"
		case "name":
			order = "p.name, p.code"
		case "name_desc":
			order = "p.name DESC, p.code"
		}
	}
	return
}

// Products lista modelos públicos (vendibles y activos) con filtros, búsqueda y paginación.
// Devuelve también el total sin paginar.
func (s *Store) Products(ctx context.Context, f Filter) ([]Product, int, error) {
	fuzzy, err := s.useFuzzy(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	return s.products(ctx, f, fuzzy)
}

// useFuzzy decide si la búsqueda cae al modo tolerante a typos: solo cuando ninguna palabra coincide
// (dentro de la categoría). Productos y Facets lo usan igual, para que lista y conteos no discrepen.
func (s *Store) useFuzzy(ctx context.Context, f Filter) (bool, error) {
	q := strings.TrimSpace(f.Q)
	if q == "" || fullCode(q) != "" || len(searchTokens(q)) == 0 {
		return false, nil
	}
	g := Filter{Q: f.Q, Category: f.Category}
	args, where, _, _, _ := buildFilter(g, false, false)
	var n int
	err := s.pool.QueryRow(ctx, "SELECT count(*) FROM products p JOIN categories c ON c.id=p.category_id WHERE "+strings.Join(where, " AND "), args...).Scan(&n)
	return n == 0, err
}

func (s *Store) products(ctx context.Context, f Filter, fuzzy bool) ([]Product, int, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 20
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	args, where, scoreExpr, order, q := buildFilter(f, fuzzy, true)
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	lim, off := arg(f.Limit), arg(f.Offset)
	sql := productSelect + ", " + scoreExpr + " AS score, count(*) OVER() AS total FROM products p JOIN categories c ON c.id=p.category_id WHERE " +
		strings.Join(where, " AND ") + " ORDER BY " + order + " LIMIT " + lim + " OFFSET " + off
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Product{}
	total := 0
	for rows.Next() {
		var score float64
		var t int
		p, err := scanProduct(rows, &score, &t)
		if err != nil {
			return nil, 0, err
		}
		if q != "" {
			p.Score = score
		}
		total = t
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	s.decorate(ctx, out)
	return out, total, nil
}

// Product devuelve un modelo público por código.
func (s *Store) Product(ctx context.Context, code string) (Product, error) {
	row := s.pool.QueryRow(ctx, productSelect+" FROM products p JOIN categories c ON c.id=p.category_id WHERE p.code=$1 AND p.sellable AND p.active AND c.active", code)
	p, err := scanProduct(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	if err == nil {
		one := []Product{p}
		s.decorate(ctx, one)
		p = one[0]
	}
	return p, err
}

// Similar devuelve los modelos más parecidos (vecinos más cercanos con pgvector).
func (s *Store) Similar(ctx context.Context, code string, limit int) ([]Product, error) {
	if limit <= 0 || limit > 20 {
		limit = 6
	}
	rows, err := s.pool.Query(ctx, productSelect+`, 0::float8, 0 FROM products p JOIN categories c ON c.id=p.category_id
 WHERE p.sellable AND p.active AND c.active AND p.code <> $1 AND p.embedding IS NOT NULL
 ORDER BY p.embedding <=> (SELECT embedding FROM products WHERE code=$1) LIMIT $2`, code, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Product{}
	for rows.Next() {
		var sc float64
		var t int
		p, err := scanProduct(rows, &sc, &t)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	s.decorate(ctx, out)
	return out, nil
}

// Categories lista las categorías activas con conteo, precios por cantidad y galería.
func (s *Store) Categories(ctx context.Context) ([]Category, error) {
	rows, err := s.pool.Query(ctx, `
SELECT c.id, c.code, c.slug, c.name, c.description, c.made_to_order, c.lead_days, COALESCE(c.notice,''),
 (SELECT count(*) FROM products p WHERE p.category_id=c.id AND p.sellable AND p.active),
 COALESCE((SELECT p.image FROM products p WHERE p.category_id=c.id AND p.sellable AND p.active AND p.image IS NOT NULL ORDER BY p.featured DESC, p.code LIMIT 1),''),
 COALESCE((SELECT min(CASE WHEN p.origin='syncer' AND lower(btrim(p.product_type))<>'llavero' THEN (SELECT price FROM size_prices ORDER BY sort LIMIT 1) ELSE COALESCE(p.price,(SELECT min(t.unit_price) FROM type_tiers t WHERE t.product_type=p.product_type)) END) FROM products p WHERE p.category_id=c.id AND p.sellable AND p.active),0)
FROM categories c WHERE c.active ORDER BY c.sort, c.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	ids := map[int]*Category{}
	var order []int
	minFixed := map[int]int{}
	for rows.Next() {
		var id, mf int
		var c Category
		if err := rows.Scan(&id, &c.Code, &c.Slug, &c.Name, &c.Description, &c.MadeToOrder, &c.LeadDays, &c.Notice, &c.Count, &c.Cover, &mf); err != nil {
			return nil, err
		}
		c.Tiers, c.Media = []Tier{}, []Media{}
		out = append(out, c)
		order = append(order, id)
		minFixed[id] = mf
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, id := range order {
		ids[id] = &out[i]
	}
	tr, err := s.pool.Query(ctx, `SELECT category_id, min_qty, unit_price FROM price_tiers ORDER BY category_id, min_qty`)
	if err != nil {
		return nil, err
	}
	for tr.Next() {
		var id int
		var t Tier
		if err := tr.Scan(&id, &t.MinQty, &t.UnitPrice); err != nil {
			tr.Close()
			return nil, err
		}
		if c := ids[id]; c != nil {
			c.Tiers = append(c.Tiers, t)
		}
	}
	tr.Close()
	mr, err := s.pool.Query(ctx, `SELECT category_id, path, caption, illustrative FROM category_media ORDER BY category_id, position`)
	if err != nil {
		return nil, err
	}
	for mr.Next() {
		var id int
		var m Media
		if err := mr.Scan(&id, &m.Path, &m.Caption, &m.Illustrative); err != nil {
			mr.Close()
			return nil, err
		}
		if c := ids[id]; c != nil {
			c.Media = append(c.Media, m)
		}
	}
	mr.Close()
	for _, id := range order {
		c := ids[id]
		if c.Count == 0 {
			continue
		}
		if len(c.Tiers) > 0 {
			c.FromPrice = c.Tiers[0].UnitPrice
			for _, t := range c.Tiers {
				if t.UnitPrice < c.FromPrice {
					c.FromPrice = t.UnitPrice
				}
			}
		} else {
			c.FromPrice = minFixed[id]
		}
	}
	shown := make([]Category, 0, len(out))
	for _, c := range out {
		if c.Count > 0 {
			shown = append(shown, c)
		}
	}
	return shown, nil
}

// Settings devuelve solo los ajustes de la lista blanca publicSettings.
func (s *Store) Settings(ctx context.Context) (map[string]json.RawMessage, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, value FROM settings WHERE key = ANY($1)`, publicSettings)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]json.RawMessage{}
	for rows.Next() {
		var k string
		var v []byte
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// dbq is what both the pool and a transaction offer; lets quoting run inside an order transaction.
type dbq interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// DefaultFreeShippingMin is the fallback when the free_shipping_min setting is missing.
const DefaultFreeShippingMin = 10000

// publicSettings is the allow-list of settings keys the public API may expose.
var publicSettings = []string{"brand", "whatsapp", "free_shipping_min", "shipping_fee", "currency", "made_to_order_min_days", "page_size", "sides_mode", "sides_category", "sides_dwell"}

// Quote calcula el precio de un pedido con los precios de la base (la fuente de verdad).
func (s *Store) Quote(ctx context.Context, items []QuoteItem) (Quote, error) {
	q, _, err := s.quote(ctx, s.pool, items)
	return q, err
}

// quote prices the items and also returns the free-shipping threshold that was applied.
func (s *Store) quote(ctx context.Context, db dbq, items []QuoteItem) (Quote, int, error) {
	if len(items) == 0 || len(items) > 100 {
		return Quote{}, 0, errors.New("pedido vacío o demasiado grande")
	}
	codes := make([]string, 0, len(items))
	for _, it := range items {
		if it.Qty < 1 || it.Qty > 99 {
			return Quote{}, 0, fmt.Errorf("cantidad inválida para %s", it.Code)
		}
		codes = append(codes, it.Code)
	}
	rows, err := db.Query(ctx, `
SELECT p.code, p.name, c.slug, p.price, c.made_to_order, c.lead_days, (p.origin='syncer' AND lower(btrim(p.product_type))<>'llavero'),
 COALESCE((SELECT json_agg(json_build_object('min_qty', t.min_qty, 'unit_price', t.unit_price)) FROM price_tiers t WHERE t.category_id=c.id), '[]'::json),
 p.product_type,
 COALESCE((SELECT json_agg(json_build_object('min_qty', t.min_qty, 'unit_price', t.unit_price)) FROM type_tiers t WHERE t.product_type=p.product_type), '[]'::json)
FROM products p JOIN categories c ON c.id=p.category_id
WHERE p.code = ANY($1) AND p.sellable AND p.active AND p.licence = 'si' AND c.active`, codes)
	if err != nil {
		return Quote{}, 0, err
	}
	defer rows.Close()
	info := map[string]priceItem{}
	for rows.Next() {
		var pi priceItem
		var tj, ttj []byte
		if err := rows.Scan(&pi.Code, &pi.Name, &pi.Category, &pi.Fixed, &pi.MadeToOrder, &pi.LeadDays, &pi.Sized, &tj, &pi.Type, &ttj); err != nil {
			return Quote{}, 0, err
		}
		if err := json.Unmarshal(tj, &pi.Tiers); err != nil {
			return Quote{}, 0, err
		}
		if err := json.Unmarshal(ttj, &pi.TypeTiers); err != nil {
			return Quote{}, 0, err
		}
		info[pi.Code] = pi
	}
	if err := rows.Err(); err != nil {
		return Quote{}, 0, err
	}
	rows.Close()
	sizes := s.Sizes(ctx)
	for i, it := range items {
		p, ok := info[it.Code]
		if !ok {
			return Quote{}, 0, fmt.Errorf("modelo no disponible: %s", it.Code)
		}
		if it.Code == LithoCode {
			o, err := ParseLitho(it.Size)
			if err != nil {
				return Quote{}, 0, err
			}
			items[i].Size = o.Key()
		} else if p.Sized {
			z, err := findSize(sizes, it.Size)
			if err != nil {
				return Quote{}, 0, err
			}
			items[i].Size = z.Label
		} else {
			items[i].Size = ""
		}
	}
	free, fee := DefaultFreeShippingMin, 4000
	var raw []byte
	if err := db.QueryRow(ctx, `SELECT value FROM settings WHERE key='free_shipping_min'`).Scan(&raw); err == nil {
		_ = json.Unmarshal(raw, &free)
	}
	if err := db.QueryRow(ctx, `SELECT value FROM settings WHERE key='shipping_fee'`).Scan(&raw); err == nil {
		_ = json.Unmarshal(raw, &fee)
	}
	return buildQuote(items, info, free, fee, sizes), free, nil
}

// Búsqueda por código vtx sin importar mayúsculas ni ceros a la izquierda: vtx1-001-001 == VTX1-1-1.
// normCode quita los ceros de relleno de cada número; codeNormSQL hace lo mismo con la columna.
var codeZeros = regexp.MustCompile(`(^|[^0-9])0+([0-9])`)

func normCode(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	for { // dos pasadas: el reemplazo no se solapa entre números pegados
		n := codeZeros.ReplaceAllString(s, "$1$2")
		if n == s {
			return s
		}
		s = n
	}
}

var fullCodeRe = regexp.MustCompile(`^vtx\d*-\d+-\d+$`)

// fullCode devuelve el código normalizado si q es un código vtx completo (vtx1-003-001 == VTX1-3-1), si no "".
func fullCode(q string) string {
	n := normCode(q)
	if fullCodeRe.MatchString(n) {
		return n
	}
	return ""
}

const codeNormSQL = `regexp_replace(lower(p.code), '(^|[^0-9])0+([0-9])', '\1\2', 'g')`

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Facet es un valor de filtro con cuántos modelos lo tienen.
type Facet struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Facets devuelve los tipos y las etiquetas de la búsqueda y filtros activos (f.Q, f.Category, f.Type, f.Tag),
// con cuántos resultados REALES da cada uno, con la misma lógica de /products. Los tipos se cuentan sin el
// filtro de tipo y las etiquetas sin el de etiqueta, para poder cambiar de chip. Los de conteo 0 no salen.
func (s *Store) Facets(ctx context.Context, f Filter) (types, tags []Facet, err error) {
	types, tags = []Facet{}, []Facet{}
	fuzzy, err := s.useFuzzy(ctx, f)
	if err != nil {
		return
	}
	run := func(g Filter, sel, group, extra string, limit int) ([]Facet, error) {
		args, where, _, _, _ := buildFilter(g, fuzzy, false)
		sql := "SELECT " + sel + " AS name, count(*) FROM products p JOIN categories c ON c.id=p.category_id WHERE " + strings.Join(where, " AND ") + extra + group
		if limit > 0 {
			sql += fmt.Sprintf(" LIMIT %d", limit)
		}
		rows, err := s.pool.Query(ctx, sql, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []Facet{}
		for rows.Next() {
			var x Facet
			if err := rows.Scan(&x.Name, &x.Count); err != nil {
				return nil, err
			}
			out = append(out, x)
		}
		return out, rows.Err()
	}
	gt := Filter{Q: f.Q, Category: f.Category, Tag: f.Tag}
	if types, err = run(gt, "p.product_type", " GROUP BY 1 ORDER BY 2 DESC, 1", " AND p.product_type<>''", 0); err != nil {
		return
	}
	gg := Filter{Q: f.Q, Category: f.Category, Type: f.Type}
	// Etiquetas: se despliegan los tags de los modelos que coinciden.
	args, where, _, _, _ := buildFilter(gg, fuzzy, false)
	rows, err := s.pool.Query(ctx, `SELECT tag, count(*) FROM (SELECT unnest(p.tags) AS tag FROM products p JOIN categories c ON c.id=p.category_id WHERE `+
		strings.Join(where, " AND ")+`) t WHERE tag<>'' GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 24`, args...)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var x Facet
		if err = rows.Scan(&x.Name, &x.Count); err != nil {
			return
		}
		tags = append(tags, x)
	}
	err = rows.Err()
	return
}

// Búsqueda por palabras: texto sin acentos y en minúsculas de nombre, tags, tipo y descripción.
func foldSQL(expr string) string {
	return "lower(translate(" + expr + ", 'áéíóúüñàèìòùâêîôûÁÉÍÓÚÜÑ', 'aeiouunaeiouaeiouAEIOUUN'))"
}

var (
	searchNameHay  = foldSQL("p.name || ' ' || COALESCE(p.title,'') || ' ' || array_to_string(p.tags, ' ')")
	searchHaystack = foldSQL("p.name || ' ' || COALESCE(p.title,'') || ' ' || array_to_string(p.tags, ' ') || ' ' || p.product_type || ' ' || p.description")
)

// FuzzyMin: similitud mínima (word_similarity de pg_trgm) para aceptar un typo cuando no hay coincidencia de palabra.
const FuzzyMin = 0.6

var foldAccents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n", "à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u", "â", "a", "ê", "e", "î", "i", "ô", "o", "û", "u")

// searchTokens parte el texto en palabras alfanuméricas sin acentos ni mayúsculas.
func searchTokens(q string) []string {
	q = foldAccents.Replace(strings.ToLower(q))
	return strings.FieldsFunc(q, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') })
}
