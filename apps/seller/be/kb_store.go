package be

import (
	"context"
	"encoding/json"
	"strings"
)

// Store side of the knowledge base. Everything customer-facing is read from the v_chat_* views.

// LoadKBData reads the live values used by document markers (public data only).
func (s *Store) LoadKBData(ctx context.Context) (KBData, error) {
	d := KBData{Settings: map[string]json.RawMessage{}, Tiers: map[string][]Tier{}, LeadDays: map[string]int{}, Prices: map[string]int{}}
	rows, err := s.pool.Query(ctx, `SELECT key, value FROM v_chat_settings`)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var k string
		var v []byte
		if err := rows.Scan(&k, &v); err != nil {
			rows.Close()
			return d, err
		}
		d.Settings[k] = v
	}
	rows.Close()
	if rows.Err() != nil {
		return d, rows.Err()
	}
	rows, err = s.pool.Query(ctx, `SELECT category, min_qty, unit_price FROM v_chat_tiers ORDER BY category, min_qty`)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var c string
		var t Tier
		if err := rows.Scan(&c, &t.MinQty, &t.UnitPrice); err != nil {
			rows.Close()
			return d, err
		}
		d.Tiers[c] = append(d.Tiers[c], t)
	}
	rows.Close()
	rows, err = s.pool.Query(ctx, `SELECT slug, lead_days FROM v_chat_categories`)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var c string
		var n int
		if err := rows.Scan(&c, &n); err != nil {
			rows.Close()
			return d, err
		}
		d.LeadDays[c] = n
	}
	rows.Close()
	rows, err = s.pool.Query(ctx, `SELECT code, category, price FROM v_chat_products`)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var code, cat string
		var price *int
		if err := rows.Scan(&code, &cat, &price); err != nil {
			return d, err
		}
		switch {
		case price != nil:
			d.Prices[code] = *price
		case len(d.Tiers[cat]) > 0:
			d.Prices[code] = d.Tiers[cat][0].UnitPrice // tiers are ordered by min_qty
		}
	}
	return d, rows.Err()
}

// KBDim returns the dimension of kb_chunks.embedding (for vector columns, atttypmod is the dimension).
func (s *Store) KBDim(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT atttypmod FROM pg_attribute WHERE attrelid = 'kb_chunks'::regclass AND attname = 'embedding'`).Scan(&n)
	return n, err
}

func (s *Store) KBHashes(ctx context.Context) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT source_key, section, content_hash FROM kb_chunks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var a, b, h string
		if err := rows.Scan(&a, &b, &h); err != nil {
			return nil, err
		}
		out[ChunkKey(a, b)] = h
	}
	return out, rows.Err()
}

func (s *Store) KBUpsert(ctx context.Context, c Chunk, hash string, vec []float32) error {
	_, err := s.pool.Exec(ctx, `
INSERT INTO kb_chunks(source_key, section, content, lang, embedding, content_hash)
VALUES($1,$2,$3,$4,$5::vector,$6)
ON CONFLICT (source_key, section) DO UPDATE SET content=EXCLUDED.content, lang=EXCLUDED.lang,
 embedding=EXCLUDED.embedding, content_hash=EXCLUDED.content_hash, updated_at=now()`,
		c.SourceKey, c.Section, c.Content, c.Lang, VectorLiteral(vec), hash)
	return err
}

func (s *Store) KBDelete(ctx context.Context, keys []string) error {
	for _, k := range keys {
		p := strings.SplitN(k, "\x00", 2)
		if len(p) != 2 {
			continue
		}
		if _, err := s.pool.Exec(ctx, `DELETE FROM kb_chunks WHERE source_key=$1 AND section=$2`, p[0], p[1]); err != nil {
			return err
		}
	}
	return nil
}

// SyncKB loads the documents in dir into kb_chunks (only what changed is re-embedded).
func (s *Store) SyncKB(ctx context.Context, dir string) (KBReport, error) {
	return SyncKB(ctx, dir, s, s, s.emb)
}
