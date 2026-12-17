package be

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ pool *pgxpool.Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 5
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close()                         { s.pool.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

const cols = `id, text, status, created_at, executed_at, updated_at`

func scan(row pgx.Row) (Idea, error) {
	var it Idea
	err := row.Scan(&it.ID, &it.Text, &it.Status, &it.CreatedAt, &it.ExecutedAt, &it.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Idea{}, ErrNotFound
	}
	return it, err
}

// List devuelve las ideas (todas, o solo las de un estado) ya en el orden de la pantalla:
// pendientes de la más vieja a la más nueva; implementadas por fecha de ejecución, la más reciente primero;
// canceladas por fecha de creación, la más reciente primero.
func (s *Store) List(ctx context.Context, status string) ([]Idea, error) {
	if status != "" && !ValidStatus(status) {
		return nil, invalid("Estado inválido: %q.", status)
	}
	rows, err := s.pool.Query(ctx, `SELECT `+cols+` FROM idea
		WHERE $1::text = '' OR status = $1::text
		ORDER BY CASE status WHEN 'pending' THEN 0 WHEN 'implemented' THEN 1 ELSE 2 END,
		         CASE WHEN status = 'pending'     THEN created_at END ASC,
		         CASE WHEN status = 'implemented' THEN executed_at END DESC,
		         CASE WHEN status = 'cancelled'   THEN created_at END DESC,
		         id`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Idea{}
	for rows.Next() {
		it, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// Create agrega una idea nueva, siempre pendiente.
func (s *Store) Create(ctx context.Context, text string) (Idea, error) {
	text, err := CleanText(text)
	if err != nil {
		return Idea{}, err
	}
	return scan(s.pool.QueryRow(ctx, `INSERT INTO idea (text) VALUES ($1) RETURNING `+cols, text))
}

// Update cambia el texto y/o el estado (nil = no cambia). Reglas de fecha de ejecución:
// pasar a implementada la fija (si ya tenía, la conserva); pasar a pendiente o cancelada la borra.
func (s *Store) Update(ctx context.Context, id int64, text, status *string) (Idea, error) {
	if text == nil && status == nil {
		return Idea{}, invalid("No hay nada que cambiar.")
	}
	if text != nil {
		t, err := CleanText(*text)
		if err != nil {
			return Idea{}, err
		}
		text = &t
	}
	if status != nil && !ValidStatus(*status) {
		return Idea{}, invalid("Estado inválido: %q.", *status)
	}
	return scan(s.pool.QueryRow(ctx, `UPDATE idea SET
			text        = COALESCE($2::text, text),
			status      = COALESCE($3::text, status),
			executed_at = CASE WHEN $3::text IS NULL THEN executed_at
			                   WHEN $3::text = 'implemented' THEN COALESCE(executed_at, now())
			                   ELSE NULL END,
			updated_at  = now()
		WHERE id = $1 RETURNING `+cols, id, text, status))
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM idea WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) Count(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM idea`).Scan(&n)
	return n, err
}

// Import inserta ideas con sus fechas originales, todas o ninguna (una transacción).
func (s *Store) Import(ctx context.Context, ideas []Idea) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	for _, it := range ideas {
		if _, err := tx.Exec(ctx, `INSERT INTO idea (text, status, created_at, executed_at, updated_at)
			VALUES ($1, $2, $3, $4, $5)`, it.Text, it.Status, it.CreatedAt, it.ExecutedAt, it.UpdatedAt); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(ideas), nil
}
