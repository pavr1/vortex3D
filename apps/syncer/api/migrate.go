package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

// Schema v2 (design v0.4). The first start on a database that still has the v1 folder-upload tables
// replaces them: v1 held only test data and its model codes (vtx-CCC-NNN) no longer exist.
const schemaV2 = `
CREATE TABLE IF NOT EXISTS source (
  id            serial PRIMARY KEY,               -- the source code used inside Vortex Codes
  name          text NOT NULL,
  url           text NOT NULL,
  kind          text NOT NULL DEFAULT 'feed',
  description   text NOT NULL DEFAULT '',
  enabled       boolean NOT NULL DEFAULT true,
  last_run_id   bigint,
  last_sync_at  timestamptz,
  last_error    text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS category (              -- generic categories, shared by every source
  id          serial PRIMARY KEY,
  code        int NOT NULL UNIQUE,                 -- the category part of the Vortex Code
  slug        text NOT NULL UNIQUE,
  title       text NOT NULL,
  last_number int NOT NULL DEFAULT 0,              -- last model number handed out in this category
  enabled     boolean NOT NULL DEFAULT true,
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- Several source categories can point to one generic category (mapping source -> generic).
CREATE TABLE IF NOT EXISTS category_map (
  source_id   int NOT NULL REFERENCES source(id) ON DELETE CASCADE,
  source_key  text NOT NULL,                       -- normKey of the category name inside the source
  category_id int NOT NULL REFERENCES category(id),
  PRIMARY KEY (source_id, source_key)
);

CREATE TABLE IF NOT EXISTS sync_run (
  id          bigserial PRIMARY KEY,
  started_at  timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  summary     jsonb NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS model (
  id              bigserial PRIMARY KEY,
  source_id       int NOT NULL REFERENCES source(id) ON DELETE CASCADE,
  source_category text NOT NULL,
  category_key    text NOT NULL,
  name            text NOT NULL,
  name_key        text NOT NULL,
  source_ref      text NOT NULL DEFAULT '',
  category_id     int REFERENCES category(id),     -- NULL until the source category is mapped
  model_number    int,                             -- NULL until category_id is set and a number is handed out
  code            text UNIQUE,                     -- vtx<source>-<category:03d>-<number:03d>
  license         text NOT NULL DEFAULT 'NotSet' CHECK (license IN ('Com','NotCom','NotSet')),
  enabled         boolean NOT NULL DEFAULT true,   -- manual switch, never touched by a sync; wins over the license
  license_evidence text NOT NULL DEFAULT '',
  product_type    text NOT NULL DEFAULT '',        -- format: Llavero, Lámpara... (detected from the name, editable)
  category_locked boolean NOT NULL DEFAULT false,      -- category chosen by hand: keyword rules and category maps never change it
  product_type_locked boolean NOT NULL DEFAULT false, -- set when edited by hand: syncs keep it
  tags            text[] NOT NULL DEFAULT '{}',     -- free labels: source category, franchise
  license_locked  boolean NOT NULL DEFAULT false,  -- set when Pablo edits the license by hand: syncs keep it
  stl_url         text NOT NULL DEFAULT '',
  image_url       text NOT NULL DEFAULT '',
  page_url        text NOT NULL DEFAULT '',
  extra           jsonb NOT NULL DEFAULT '{}',
  status          text NOT NULL DEFAULT 'active' CHECK (status IN ('active','discontinued')),
  created_run     bigint,
  last_run        bigint,
  first_seen      timestamptz NOT NULL DEFAULT now(),
  last_seen       timestamptz NOT NULL DEFAULT now(),
  UNIQUE (source_id, category_key, name_key),
  UNIQUE (category_id, model_number)
);
CREATE INDEX IF NOT EXISTS model_source ON model(source_id, category_key);

-- The catalog: what the site loads. Rows are only ever ADDED by "move to catalog".
CREATE TABLE IF NOT EXISTS catalog (
  code        text PRIMARY KEY REFERENCES model(code) ON UPDATE CASCADE,
  model_id    bigint NOT NULL UNIQUE REFERENCES model(id) ON DELETE CASCADE,
  enabled     boolean NOT NULL DEFAULT true,
  added_at    timestamptz NOT NULL DEFAULT now()
);
`

func (a *App) migrate(ctx context.Context) error {
	var legacy bool
	if err := a.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='model' AND column_name='folder_name')`).Scan(&legacy); err != nil {
		return err
	}
	if legacy {
		log.Print("migrating: replacing the v1 folder-upload tables with the v2 source tables")
		if _, err := a.pool.Exec(ctx, `DROP TABLE IF EXISTS model_image, model_file, model, category, license CASCADE; DROP SEQUENCE IF EXISTS category_code_seq`); err != nil {
			return err
		}
	}
	if _, err := a.pool.Exec(ctx, schemaV2); err != nil {
		return err
	}
	if _, err := a.pool.Exec(ctx, schemaShow); err != nil {
		return err
	}
	if _, err := a.pool.Exec(ctx, upgradeV2b); err != nil {
		return err
	}
	return a.upgradeV3(ctx)
}

// upgradeV2b is idempotent. It upgrades databases created by the first v2 build:
//  1. license values become camelCase (COM, NOT_COM, Not_Set -> Com, NotCom, NotSet);
//  2. model codes become vtx<source>-<category:03d>-<number:03d> (catalog.code follows by ON UPDATE CASCADE).
const upgradeV2b = `
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'model_license_check' AND pg_get_constraintdef(oid) LIKE '%NOT_COM%') THEN
    ALTER TABLE model DROP CONSTRAINT model_license_check;
    UPDATE model SET license = CASE license WHEN 'COM' THEN 'Com' WHEN 'NOT_COM' THEN 'NotCom' WHEN 'Not_Set' THEN 'NotSet' ELSE license END;
    ALTER TABLE model ADD CONSTRAINT model_license_check CHECK (license IN ('Com','NotCom','NotSet'));
  END IF;
END $$;
ALTER TABLE model ALTER COLUMN license SET DEFAULT 'NotSet';
ALTER TABLE model ADD COLUMN IF NOT EXISTS enabled boolean NOT NULL DEFAULT true;
ALTER TABLE model ADD COLUMN IF NOT EXISTS product_type text NOT NULL DEFAULT '';
ALTER TABLE model ADD COLUMN IF NOT EXISTS product_type_locked boolean NOT NULL DEFAULT false;
ALTER TABLE model ADD COLUMN IF NOT EXISTS category_locked boolean NOT NULL DEFAULT false;
ALTER TABLE model ADD COLUMN IF NOT EXISTS tags text[] NOT NULL DEFAULT '{}';
CREATE INDEX IF NOT EXISTS model_category ON model(category_id);
CREATE INDEX IF NOT EXISTS model_product_type ON model(product_type);
CREATE INDEX IF NOT EXISTS model_status ON model(status);
CREATE INDEX IF NOT EXISTS model_license ON model(license);
CREATE INDEX IF NOT EXISTS catalog_model ON catalog(model_id);
DO $$ BEGIN
  -- trigram indexes make the catalog search (ILIKE '%text%') fast; skipped if the extension cannot be created
  CREATE EXTENSION IF NOT EXISTS pg_trgm;
  CREATE INDEX IF NOT EXISTS model_namekey_trgm ON model USING gin (name_key gin_trgm_ops);
  CREATE INDEX IF NOT EXISTS model_code_trgm ON model USING gin (code gin_trgm_ops);
  CREATE INDEX IF NOT EXISTS catalog_code_trgm ON catalog USING gin (code gin_trgm_ops);
EXCEPTION WHEN OTHERS THEN RAISE NOTICE 'pg_trgm not available: %', SQLERRM;
END $$;
CREATE TABLE IF NOT EXISTS meta (key text PRIMARY KEY, done_at timestamptz NOT NULL DEFAULT now());
-- lpad() would TRUNCATE numbers longer than 3 digits (1000 -> 100), so pad by hand.
UPDATE model m SET code = 'vtx' || m.source_id || '-' || repeat('0', greatest(0, 3 - length(c.code::text))) || c.code || '-' || repeat('0', greatest(0, 3 - length(m.model_number::text))) || m.model_number
  FROM category c
  WHERE c.id = m.category_id AND m.model_number IS NOT NULL
    AND m.code IS DISTINCT FROM 'vtx' || m.source_id || '-' || repeat('0', greatest(0, 3 - length(c.code::text))) || c.code || '-' || repeat('0', greatest(0, 3 - length(m.model_number::text))) || m.model_number;
`

// upgradeV3 (idempotent, each part runs once, tracked in the meta table):
//  1. "categories_v3": the 136 categories named after the source are replaced by the fixed generic list
//     (seedCategories). Test data only: the catalog is emptied and every model is recoded.
//  2. "model_meta_v1": product type and tags are computed for the existing models.
//  3. After either of them, every source is mapped again with the keyword rules.
//
// The seed itself is also re-applied on every start (ON CONFLICT DO NOTHING).
func (a *App) upgradeV3(ctx context.Context) error {
	done := func(key string) bool {
		var ok bool
		a.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM meta WHERE key=$1)`, key).Scan(&ok)
		return ok
	}
	changed := false
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if !done("categories_v3") {
		log.Print("migrating: replacing source-named categories by the 14 generic ones")
		for _, q := range []string{
			`DELETE FROM catalog`,
			`UPDATE model SET category_id=NULL, model_number=NULL, code=NULL`,
			`DELETE FROM category_map`,
			`DELETE FROM category`,
		} {
			if _, err := tx.Exec(ctx, q); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO meta(key) VALUES ('categories_v3')`); err != nil {
			return err
		}
		changed = true
	}
	if err := seedCats(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if !done("model_meta_v1") {
		if err := a.backfillModelMeta(ctx); err != nil {
			return err
		}
		a.pool.Exec(ctx, `INSERT INTO meta(key) VALUES ('model_meta_v1')`)
		changed = true
	}
	if changed {
		rows, err := a.pool.Query(ctx, `SELECT id FROM source ORDER BY id`)
		if err != nil {
			return err
		}
		var ids []int
		for rows.Next() {
			var id int
			rows.Scan(&id)
			ids = append(ids, id)
		}
		rows.Close()
		for _, id := range ids {
			if _, err := a.autoMapSource(ctx, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedCats(ctx context.Context, tx pgx.Tx) error {
	for _, c := range seedCategories {
		if _, err := tx.Exec(ctx, `INSERT INTO category(code, slug, title) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, c.Code, slugify(c.Title), c.Title); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) backfillModelMeta(ctx context.Context) error {
	rows, err := a.pool.Query(ctx, `SELECT id, name, source_category, product_type_locked FROM model`)
	if err != nil {
		return err
	}
	b := &pgx.Batch{}
	for rows.Next() {
		var id int64
		var name, cat string
		var locked bool
		rows.Scan(&id, &name, &cat, &locked)
		if locked {
			b.Queue(`UPDATE model SET tags=$2 WHERE id=$1`, id, buildTags(cat, name))
		} else {
			b.Queue(`UPDATE model SET tags=$2, product_type=$3 WHERE id=$1`, id, buildTags(cat, name), detectProductType(name, cat))
		}
	}
	rows.Close()
	br := a.pool.SendBatch(ctx, b)
	defer br.Close()
	for i := 0; i < b.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}
