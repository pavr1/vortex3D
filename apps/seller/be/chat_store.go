package be

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Data access for the chat tools. SECURITY: every query here reads the read-only v_chat_* views
// (sellable AND active AND licence='si'; no source_path, source_ref, costs). The only base-table access is a
// JOIN on products.embedding / kb_chunks.embedding to rank results; embeddings are never returned.
// chat_store_test.go checks the SQL text of these queries.

// ChatModel is what the chat may know about a public model. No file paths other than web images.
type ChatModel struct {
	Code         string   `json:"code"`
	Category     string   `json:"category"`
	CategoryName string   `json:"category_name"`
	Name         string   `json:"name"`
	Title        string   `json:"title,omitempty"`
	Description  string   `json:"description"`
	Size         string   `json:"size,omitempty"`
	PriceFor1    int      `json:"price_for_1_unit"`
	MadeToOrder  bool     `json:"made_to_order"`
	LeadDays     int      `json:"lead_days,omitempty"`
	Colors       int      `json:"color_count,omitempty"`
	Image        string   `json:"image,omitempty"`
	Images       []string `json:"images,omitempty"`
	Tiers        []Tier   `json:"quantity_prices,omitempty"`
}

type ChatCategory struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MadeToOrder bool   `json:"made_to_order"`
	LeadDays    int    `json:"lead_days,omitempty"`
	Notice      string `json:"notice,omitempty"`
	Models      int    `json:"models"`
	Tiers       []Tier `json:"quantity_prices,omitempty"`
}

type ChatQuote struct {
	Quote
	PaymentMode string `json:"payment_mode"` // "full" or "split" (50 % + 50 %)
	PayNow      int    `json:"pay_now"`
	PayLater    int    `json:"pay_later"`
}

type PolicyHit struct {
	Source  string  `json:"source"`
	Section string  `json:"section"`
	Content string  `json:"content"`
	Score   float64 `json:"score"`
}

// ChatBackend is what the tools need. Store implements it; tests use a fake.
type ChatBackend interface {
	SearchModels(ctx context.Context, text, category string, limit int) ([]ChatModel, error)
	ListCategories(ctx context.Context) ([]ChatCategory, error)
	GetModel(ctx context.Context, code string) (ChatModel, error)
	QuoteForChat(ctx context.Context, items []QuoteItem) (ChatQuote, error)
	SearchPolicies(ctx context.Context, topic string, limit int) ([]PolicyHit, error)
}

// Queries are constants so the tests can inspect them.
const (
	chatModelCols = `v.code, v.category, v.category_name, v.name, v.title, v.description, v.size_label,
 COALESCE(v.price, (SELECT t.unit_price FROM v_chat_tiers t WHERE t.category = v.category ORDER BY t.min_qty LIMIT 1), 0),
 v.made_to_order, v.lead_days, COALESCE(array_length(v.colors, 1), 0), v.image`

	chatSearchSQL = `SELECT ` + chatModelCols + `
FROM v_chat_products v JOIN products p ON p.code = v.code
WHERE ($2 = '' OR v.category = $2)
  AND ($3 = '' OR v.code ILIKE $3 OR v.name ILIKE $3 OR v.title ILIKE $3 OR v.description ILIKE $3
       OR COALESCE(1 - (p.embedding <=> $1::vector), 0) >= $5)
ORDER BY ($3 <> '' AND (v.code ILIKE $3 OR v.name ILIKE $3)) DESC,
         COALESCE(1 - (p.embedding <=> $1::vector), 0) DESC, v.code
LIMIT $4`

	chatGetSQL      = `SELECT ` + chatModelCols + ` FROM v_chat_products v WHERE v.code = $1`
	chatImagesSQL   = `SELECT path FROM v_chat_product_images WHERE code = $1 ORDER BY position LIMIT 4`
	chatCategorySQL = `SELECT slug, name, description, made_to_order, lead_days, notice, models FROM v_chat_categories ORDER BY slug`
	chatTiersSQL    = `SELECT category, min_qty, unit_price FROM v_chat_tiers ORDER BY category, min_qty`
	chatPolicySQL   = `SELECT c.source_key, c.section, c.content, COALESCE(1 - (k.embedding <=> $1::vector), 0)
FROM v_chat_chunks c JOIN kb_chunks k ON k.id = c.id
ORDER BY k.embedding <=> $1::vector LIMIT 12`
)

var safeImage = regexp.MustCompile(`^img/[A-Za-z0-9._/-]+\.(webp|jpg|jpeg|png)$`)

// SafeImage returns the path only if it is a web image of the store (never an STL or a local path).
func SafeImage(p string) string {
	if safeImage.MatchString(p) && !strings.Contains(p, "..") {
		return p
	}
	return ""
}

func scanChatModel(row pgx.Row) (ChatModel, error) {
	var m ChatModel
	err := row.Scan(&m.Code, &m.Category, &m.CategoryName, &m.Name, &m.Title, &m.Description, &m.Size,
		&m.PriceFor1, &m.MadeToOrder, &m.LeadDays, &m.Colors, &m.Image)
	m.Image = SafeImage(m.Image)
	return m, err
}

func (s *Store) SearchModels(ctx context.Context, text, category string, limit int) ([]ChatModel, error) {
	if limit < 1 || limit > 8 {
		limit = 5
	}
	text = strings.TrimSpace(text)
	like := ""
	vec := VectorLiteral(make([]float32, EmbedDim)) // zero vector: no similarity when there is no text
	if text != "" {
		like = "%" + escapeLike(text) + "%"
		// products.embedding is always made with the built-in hash embedder (see be/embed.go).
		v := Embed(text)
		vec = VectorLiteral(v)
	}
	rows, err := s.pool.Query(ctx, chatSearchSQL, vec, category, like, limit, MinScore)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ChatModel{}
	for rows.Next() {
		m, err := scanChatModel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetModel(ctx context.Context, code string) (ChatModel, error) {
	m, err := scanChatModel(s.pool.QueryRow(ctx, chatGetSQL, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return m, ErrNotFound
	}
	if err != nil {
		return m, err
	}
	rows, err := s.pool.Query(ctx, chatImagesSQL, code)
	if err != nil {
		return m, err
	}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return m, err
		}
		if p = SafeImage(p); p != "" {
			m.Images = append(m.Images, p)
		}
	}
	rows.Close()
	tiers, err := s.chatTiers(ctx)
	if err != nil {
		return m, err
	}
	m.Tiers = tiers[m.Category]
	return m, nil
}

func (s *Store) chatTiers(ctx context.Context) (map[string][]Tier, error) {
	rows, err := s.pool.Query(ctx, chatTiersSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]Tier{}
	for rows.Next() {
		var c string
		var t Tier
		if err := rows.Scan(&c, &t.MinQty, &t.UnitPrice); err != nil {
			return nil, err
		}
		out[c] = append(out[c], t)
	}
	return out, rows.Err()
}

func (s *Store) ListCategories(ctx context.Context) ([]ChatCategory, error) {
	rows, err := s.pool.Query(ctx, chatCategorySQL)
	if err != nil {
		return nil, err
	}
	out := []ChatCategory{}
	for rows.Next() {
		var c ChatCategory
		if err := rows.Scan(&c.Slug, &c.Name, &c.Description, &c.MadeToOrder, &c.LeadDays, &c.Notice, &c.Models); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, c)
	}
	rows.Close()
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	tiers, err := s.chatTiers(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Tiers = tiers[out[i].Slug]
	}
	return out, nil
}

// QuoteForChat uses the same server quote as the store and adds the payment terms the order flow applies.
func (s *Store) QuoteForChat(ctx context.Context, items []QuoteItem) (ChatQuote, error) {
	q, err := s.Quote(ctx, items)
	if err != nil {
		return ChatQuote{}, err
	}
	sum := summarize(q, OrderInput{Delivery: "shipping"})
	return ChatQuote{Quote: q, PaymentMode: sum.PaymentMode, PayNow: sum.PayNow, PayLater: sum.PayLater}, nil
}

func (s *Store) SearchPolicies(ctx context.Context, topic string, limit int) ([]PolicyHit, error) {
	if limit < 1 || limit > 6 {
		limit = 4
	}
	v, err := s.emb.Embed(topic)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, chatPolicySQL, VectorLiteral(v))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []PolicyHit
	for rows.Next() {
		var h PolicyHit
		if err := rows.Scan(&h.Source, &h.Section, &h.Content, &h.Score); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return RerankPolicies(topic, hits, limit), nil
}

// RerankPolicies adds a small bonus for every topic word found in the chunk, so exact words win over
// the weak hash embedding. Low scores without any word match are dropped.
func RerankPolicies(topic string, hits []PolicyHit, limit int) []PolicyHit {
	var words []string
	for _, w := range strings.Fields(Normalize(topic)) {
		if len(w) >= 4 {
			words = append(words, w)
		}
	}
	for i := range hits {
		text := Normalize(hits[i].Content)
		bonus := 0.0
		for _, w := range words {
			stem := w
			if len(stem) > 5 {
				stem = stem[:len(stem)-1]
			}
			if strings.Contains(text, stem) {
				bonus += 0.15
			}
		}
		hits[i].Score += bonus
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	out := []PolicyHit{}
	for _, h := range hits {
		if len(out) >= limit {
			break
		}
		if h.Score >= 0.12 {
			out = append(out, h)
		}
	}
	return out
}

// ChatLogger stores usage rows without personal data.
type ChatLogger interface {
	LogChat(ctx context.Context, sessionHash, role, tool string, in, out int, escalated bool)
	TokensSince(ctx context.Context, t time.Time) (int, error)
}

func (s *Store) LogChat(ctx context.Context, sessionHash, role, tool string, in, out int, escalated bool) {
	_, _ = s.pool.Exec(ctx, `INSERT INTO chat_logs(session_id, role, tool, tokens_in, tokens_out, escalated) VALUES($1,$2,$3,$4,$5,$6)`,
		sessionHash, role, tool, in, out, escalated)
}

func (s *Store) TokensSince(ctx context.Context, t time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(sum(tokens_in + tokens_out), 0)::int FROM chat_logs WHERE ts >= $1`, t).Scan(&n)
	return n, err
}
