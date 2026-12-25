-- Vortex Syncer: infrastructure tables only (login). The catalog tables (source, category, model, catalog...)
-- are created by the API on start (api/migrate.go), so they also reach databases that already exist.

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
