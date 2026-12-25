-- Vortex Seller: esquema inicial. Se ejecuta una sola vez, cuando el volumen de datos está vacío.
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE settings (
  key   text PRIMARY KEY,
  value jsonb NOT NULL
);

CREATE TABLE categories (
  id             serial PRIMARY KEY,
  code           char(2)  NOT NULL UNIQUE,          -- "01", "02": parte ## del código vtx-##-###
  slug           text     NOT NULL UNIQUE,
  name           text     NOT NULL,
  description    text     NOT NULL DEFAULT '',
  sort           int      NOT NULL DEFAULT 0,
  made_to_order  boolean  NOT NULL DEFAULT false,   -- hecha a pedido (litofanías)
  lead_days      int      NOT NULL DEFAULT 0,       -- días mínimos de entrega
  notice         text,                              -- aviso que se muestra en la categoría
  active         boolean  NOT NULL DEFAULT true
);

-- Precio por cantidad a nivel de categoría (llaveros: 1 -> 3000, 2 -> 2500, 4 -> 2000).
CREATE TABLE price_tiers (
  category_id int NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
  min_qty     int NOT NULL CHECK (min_qty >= 1),
  unit_price  int NOT NULL CHECK (unit_price >= 0),
  PRIMARY KEY (category_id, min_qty)
);

CREATE TABLE products (
  id           serial PRIMARY KEY,
  code         text    NOT NULL UNIQUE,             -- vtx-##-###, nunca cambia ni se reutiliza
  category_id  int     NOT NULL REFERENCES categories(id),
  name         text    NOT NULL,
  title        text,
  description  text    NOT NULL DEFAULT '',
  size_label   text,
  price        int,                                 -- precio fijo; NULL = usa price_tiers de la categoría
  colors       text[]  NOT NULL DEFAULT '{}',
  facts        text[]  NOT NULL DEFAULT '{}',
  image        text,                                -- ruta de la imagen principal
  illustrative boolean NOT NULL DEFAULT false,      -- imagen ilustrativa, no foto real
  sellable     boolean NOT NULL DEFAULT false,      -- licencia comercial: solo estos se ven en público
  licence      text    NOT NULL DEFAULT 'verificar' CHECK (licence IN ('si','no','verificar')),
  featured     boolean NOT NULL DEFAULT false,
  active       boolean NOT NULL DEFAULT true,
  source       text,
  source_ref   text,
  source_path  text,
  embedding    vector(256),                         -- búsqueda por similitud
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT products_sellable_needs_licence CHECK (NOT sellable OR licence = 'si')
);
CREATE INDEX products_category_idx ON products (category_id) WHERE sellable AND active;
CREATE INDEX products_embedding_idx ON products USING hnsw (embedding vector_cosine_ops);

CREATE TABLE product_images (
  product_id   int  NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  position     int  NOT NULL DEFAULT 0,
  path         text NOT NULL,
  illustrative boolean NOT NULL DEFAULT false,
  PRIMARY KEY (product_id, position)
);

-- Galería de ejemplos de una categoría (fotos reales de litofanías).
CREATE TABLE category_media (
  category_id  int  NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
  position     int  NOT NULL DEFAULT 0,
  path         text NOT NULL,
  caption      text NOT NULL DEFAULT '',
  illustrative boolean NOT NULL DEFAULT false,
  PRIMARY KEY (category_id, position)
);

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
  files_ok      boolean NOT NULL DEFAULT true,     -- false while lithophane photos/framing are still to be uploaded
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
  design_id    text NOT NULL DEFAULT '',            -- lithophane design (photos + framing) uploaded after the order
  size_key     text NOT NULL DEFAULT '',
  PRIMARY KEY (order_id, position)
);

-- Chat agent tables and read-only views (see also 003_kb.sql, the idempotent copy for older databases).
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS kb_chunks (
  id           serial PRIMARY KEY,
  source_key   text NOT NULL,                       -- document name, e.g. "payment"
  section      text NOT NULL,                       -- section heading (unique inside a document)
  content      text NOT NULL,                       -- rendered text (markers already replaced with live values)
  lang         text NOT NULL DEFAULT 'es',
  embedding    vector(256) NOT NULL,
  content_hash text NOT NULL,                       -- sha256 of embedder name + dimension + section + content
  updated_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (source_key, section)
);
CREATE INDEX IF NOT EXISTS kb_chunks_embedding_idx ON kb_chunks USING hnsw (embedding vector_cosine_ops);

-- Usage log. No message text, no names, no phone numbers: session_id is a salted hash, not the browser id.
CREATE TABLE IF NOT EXISTS chat_logs (
  id         bigserial PRIMARY KEY,
  session_id text NOT NULL,
  ts         timestamptz NOT NULL DEFAULT now(),
  role       text NOT NULL CHECK (role IN ('user','assistant','tool')),
  tool       text NOT NULL DEFAULT '',
  tokens_in  int  NOT NULL DEFAULT 0,
  tokens_out int  NOT NULL DEFAULT 0,
  escalated  boolean NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS chat_logs_ts_idx ON chat_logs (ts DESC);

-- Read-only views for the chat tools. They apply sellable AND active AND licence='si' and leave out
-- source, source_ref, source_path, embedding and anything about costs. The tools never read base tables.
CREATE OR REPLACE VIEW v_chat_products AS
SELECT p.code, c.slug AS category, c.name AS category_name, p.name, COALESCE(p.title,'') AS title,
       p.description, COALESCE(p.size_label,'') AS size_label, p.price, p.colors,
       COALESCE(p.image,'') AS image, p.illustrative, c.made_to_order, c.lead_days
FROM products p JOIN categories c ON c.id = p.category_id
WHERE p.sellable AND p.active AND p.licence = 'si' AND c.active;

CREATE OR REPLACE VIEW v_chat_product_images AS
SELECT p.code, i.position, i.path
FROM product_images i JOIN products p ON p.id = i.product_id JOIN categories c ON c.id = p.category_id
WHERE p.sellable AND p.active AND p.licence = 'si' AND c.active;

CREATE OR REPLACE VIEW v_chat_tiers AS
SELECT c.slug AS category, t.min_qty, t.unit_price
FROM price_tiers t JOIN categories c ON c.id = t.category_id
WHERE c.active;

CREATE OR REPLACE VIEW v_chat_categories AS
SELECT c.slug, c.name, c.description, c.made_to_order, c.lead_days, COALESCE(c.notice,'') AS notice,
       (SELECT count(*) FROM products p WHERE p.category_id = c.id AND p.sellable AND p.active AND p.licence = 'si') AS models
FROM categories c WHERE c.active;

CREATE OR REPLACE VIEW v_chat_settings AS
SELECT key, value FROM settings
WHERE key IN ('brand','whatsapp','free_shipping_min','currency','made_to_order_min_days');

CREATE OR REPLACE VIEW v_chat_chunks AS
SELECT id, source_key, section, content, lang FROM kb_chunks;
