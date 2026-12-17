-- Vortex Ideas: esquema inicial. Se ejecuta una sola vez, cuando el volumen de datos está vacío.

CREATE TABLE idea (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  text        text        NOT NULL CHECK (length(btrim(text)) > 0 AND char_length(text) <= 2000),
  status      text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'implemented', 'cancelled')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  executed_at timestamptz,                         -- solo cuando status = 'implemented'
  updated_at  timestamptz NOT NULL DEFAULT now(),
  CHECK ((status = 'implemented') = (executed_at IS NOT NULL))
);

CREATE INDEX idea_status_idx ON idea (status, created_at);
