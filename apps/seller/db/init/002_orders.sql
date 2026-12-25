-- Idempotent migration for databases created before direct orders existed.
-- Fresh databases already get these objects from 001_schema.sql; running this again changes nothing.
-- Manual run on an existing database:
--   docker compose exec -T db psql -U vortex -d seller -f /docker-entrypoint-initdb.d/002_orders.sql

-- Direct orders (see also 002_orders.sql, the idempotent copy for databases created before orders existed).
-- Only the data needed to prepare and deliver the order is kept; no IP, no user agent.
CREATE TABLE IF NOT EXISTS order_counters (
  day date PRIMARY KEY,
  n   int  NOT NULL
);

CREATE TABLE IF NOT EXISTS orders (
  id            serial PRIMARY KEY,
  code          text NOT NULL UNIQUE,              -- VX-YYMMDD-NNN
  status        text NOT NULL DEFAULT 'new' CHECK (status IN ('new','confirmed','in_progress','ready','shipped','delivered','cancelled')),
  customer_name text NOT NULL CHECK (char_length(customer_name) BETWEEN 2 AND 80),
  phone         text NOT NULL CHECK (phone ~ '^[1-9][0-9]{7}$'),
  delivery      text NOT NULL CHECK (delivery IN ('shipping','pickup')),
  province      text NOT NULL DEFAULT '' CHECK (char_length(province) <= 40),
  canton        text NOT NULL DEFAULT '' CHECK (char_length(canton) <= 40),
  address       text NOT NULL DEFAULT '' CHECK (char_length(address) <= 200),
  notes         text NOT NULL DEFAULT '' CHECK (char_length(notes) <= 500),
  photo_later   boolean NOT NULL DEFAULT false,    -- lithophane: customer sends the photo afterwards
  subtotal      int NOT NULL CHECK (subtotal >= 0),
  free_shipping boolean NOT NULL,
  payment_mode  text NOT NULL CHECK (payment_mode IN ('full','split')),
  pay_now       int NOT NULL CHECK (pay_now >= 0),
  pay_later     int NOT NULL CHECK (pay_later >= 0),
  made_to_order boolean NOT NULL DEFAULT false,
  lead_days     int NOT NULL DEFAULT 0,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS orders_created_idx ON orders (created_at DESC);

CREATE TABLE IF NOT EXISTS order_items (
  order_id     int  NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  position     int  NOT NULL,
  product_code text NOT NULL,                      -- snapshot: no FK, the catalogue can change later
  product_name text NOT NULL,
  qty          int  NOT NULL CHECK (qty BETWEEN 1 AND 99),
  unit_price   int  NOT NULL CHECK (unit_price >= 0),
  line_total   int  NOT NULL CHECK (line_total >= 0),
  PRIMARY KEY (order_id, position)
);

-- Licence guard. NOT VALID checks new and updated rows without failing on old data; run
--   ALTER TABLE products VALIDATE CONSTRAINT products_sellable_needs_licence;
-- after fixing any existing rows.
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'products_sellable_needs_licence') THEN
    ALTER TABLE products ADD CONSTRAINT products_sellable_needs_licence CHECK (NOT sellable OR licence = 'si') NOT VALID;
  END IF;
END $$;
