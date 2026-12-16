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
  updated_at   timestamptz NOT NULL DEFAULT now()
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
