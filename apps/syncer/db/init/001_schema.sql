-- Vortex Syncer schema. Matches apps/syncer/docs/requirements.md section 4.

CREATE TABLE admin_user (
  id            bigserial PRIMARY KEY,
  username      text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now()
);

-- Login sessions. Only the SHA-256 of the cookie token is stored.
CREATE TABLE session (
  token_hash bytea PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES admin_user(id) ON DELETE CASCADE,
  expires_at timestamptz NOT NULL
);

CREATE TABLE license (
  code        text PRIMARY KEY,          -- exactly as written in info.json
  description text NOT NULL DEFAULT '',
  commercial  boolean NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE SEQUENCE category_code_seq;

CREATE TABLE category (
  id         bigserial PRIMARY KEY,
  code       int NOT NULL UNIQUE DEFAULT nextval('category_code_seq'),   -- CCC of vtx-CCC-NNN
  slug       text NOT NULL UNIQUE,                                       -- folder name
  title      text NOT NULL,
  enabled    boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE model (
  id            bigserial PRIMARY KEY,
  category_id   bigint NOT NULL REFERENCES category(id) ON DELETE CASCADE,
  category_code int NOT NULL,
  model_number  int NOT NULL,                                            -- NNN
  folder_name   text NOT NULL,
  title         text NOT NULL,
  description   text NOT NULL DEFAULT '',
  -- No foreign key on purpose: an unknown license code is allowed and treated as non-commercial
  -- until it is added to the license table.
  license_code  text,
  stl_source    text,
  extra         jsonb NOT NULL DEFAULT '{}',
  info_hash     text NOT NULL DEFAULT '',
  enabled       boolean NOT NULL DEFAULT true,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  UNIQUE (category_id, folder_name),
  UNIQUE (category_code, model_number)
);

CREATE TABLE model_image (
  id          bigserial PRIMARY KEY,
  model_id    bigint NOT NULL REFERENCES model(id) ON DELETE CASCADE,
  position    int NOT NULL,
  sha256      text NOT NULL,
  storage_key text NOT NULL,
  thumb_key   text NOT NULL,
  is_cover    boolean NOT NULL DEFAULT false
);
CREATE INDEX model_image_model ON model_image(model_id, position);

CREATE TABLE model_file (
  id          bigserial PRIMARY KEY,
  model_id    bigint NOT NULL REFERENCES model(id) ON DELETE CASCADE,
  kind        text NOT NULL DEFAULT 'stl',
  filename    text NOT NULL,
  sha256      text NOT NULL,
  size_bytes  bigint NOT NULL,
  storage_key text NOT NULL
);
CREATE INDEX model_file_model ON model_file(model_id, kind);

CREATE TABLE setting (
  key   text PRIMARY KEY,
  value jsonb NOT NULL
);
INSERT INTO setting(key, value) VALUES ('show_non_commercial', 'true');
