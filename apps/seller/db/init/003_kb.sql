-- Chat agent: knowledge base (vector search over business documents), chat log and read-only views.
-- Idempotent: fresh databases get the same block from 001_schema.sql; running this again changes nothing.
-- Manual run on an existing database:
--   docker compose exec -T db psql -U vortex -d seller -f /docker-entrypoint-initdb.d/003_kb.sql
-- Embedding dimension: vector(256) matches be.EmbedDim. Changing the embedder to a model with another
-- dimension needs a new column type AND a full reindex (see docs/chat-agent.md, "Changing the embedder").
-- BEGIN CHAT BLOCK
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
-- END CHAT BLOCK
