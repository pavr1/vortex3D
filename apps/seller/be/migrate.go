package be

import "context"

// Migrate deja la base al día sin borrar nada. Es idempotente: se puede correr en cada arranque.
// El esquema inicial (db/init) solo corre con el volumen vacío; esto cubre las bases que ya existen.
func (s *Store) Migrate(ctx context.Context) error {
	stmts := []string{
		`ALTER TABLE categories ALTER COLUMN code TYPE text`,
		`ALTER TABLE categories ADD COLUMN IF NOT EXISTS origin text NOT NULL DEFAULT 'seed'`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS product_type text NOT NULL DEFAULT ''`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS tags text[] NOT NULL DEFAULT '{}'`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS remote_image text NOT NULL DEFAULT ''`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS page_url text NOT NULL DEFAULT ''`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS origin text NOT NULL DEFAULT 'seed'`,
		`CREATE INDEX IF NOT EXISTS products_type_idx ON products (product_type) WHERE sellable AND active`,
		`CREATE INDEX IF NOT EXISTS products_tags_idx ON products USING gin (tags)`,
		`CREATE INDEX IF NOT EXISTS products_origin_idx ON products (origin)`,
		// precio por tipo de producto (llavero, figura...) para los modelos que llegan del Syncer
		`CREATE TABLE IF NOT EXISTS type_tiers (
			product_type text NOT NULL,
			min_qty      int  NOT NULL CHECK (min_qty >= 1),
			unit_price   int  NOT NULL CHECK (unit_price >= 0),
			PRIMARY KEY (product_type, min_qty))`,
		// llaveros del Syncer: misma escala por cantidad que los llaveros de siempre
		`INSERT INTO type_tiers VALUES ('Llavero',1,3000),('Llavero',2,2500),('Llavero',4,2000) ON CONFLICT DO NOTHING`,
		// precio por tamaño de los modelos del Syncer que no son llaveros
		`CREATE TABLE IF NOT EXISTS size_prices (
			label text PRIMARY KEY,
			cm    int  NOT NULL CHECK (cm > 0),
			price int  NOT NULL CHECK (price >= 0),
			sort  int  NOT NULL)`,
		`INSERT INTO size_prices(label,cm,price,sort) VALUES ('S',10,15900,1),('M',15,17000,2),('L',20,19500,3),('XL',30,23500,4) ON CONFLICT DO NOTHING`,
		// precios de Finanzas (2026-12-24): sustituye los viejos 8500/13500/23500/45000 solo si siguen intactos
		`UPDATE size_prices SET price = CASE label WHEN 'S' THEN 15900 WHEN 'M' THEN 17000 WHEN 'L' THEN 19500 WHEN 'XL' THEN 23500 END
		 WHERE (label,price) IN (('S',8500),('M',13500),('L',23500),('XL',45000))`,
		// envío (2026-12-25): gratis desde ₡10,000; debajo se cobran ₡4,000. Solo cambia el valor viejo (8000) si sigue intacto
		// diseño de litofanía ligado a cada línea del pedido (fotos y encuadre subidos aparte)
		`ALTER TABLE order_items ADD COLUMN IF NOT EXISTS design_id text NOT NULL DEFAULT ''`,
		`ALTER TABLE order_items ADD COLUMN IF NOT EXISTS size_key text NOT NULL DEFAULT ''`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS files_ok boolean NOT NULL DEFAULT true`,
		`INSERT INTO settings(key,value) VALUES ('shipping_fee','4000'::jsonb) ON CONFLICT DO NOTHING`,
		`UPDATE settings SET value='10000'::jsonb WHERE key='free_shipping_min' AND value='8000'::jsonb`,
	}
	for _, q := range stmts {
		if _, err := s.pool.Exec(ctx, q); err != nil {
			return err
		}
	}
	// pg_trgm acelera la búsqueda parcial por nombre; si no se puede crear, la búsqueda sigue funcionando
	_, _ = s.pool.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS pg_trgm`)
	_, _ = s.pool.Exec(ctx, `CREATE INDEX IF NOT EXISTS products_name_trgm ON products USING gin (name gin_trgm_ops)`)
	return nil
}
