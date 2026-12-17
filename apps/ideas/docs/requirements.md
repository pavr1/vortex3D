# App: Ideas (design v0.2 — implemented)

Date: 2026-12-16. Location: `apps/ideas/` (listed in the main app's Apps tab, like Syncer, Merger and Seller). App docs: `apps/ideas/docs/`. Same layout and conventions as `apps/seller/` (Go `be` + `api`, Postgres, nginx front end, Docker Compose). Related: `apps/syncer/docs/requirements.md` (shared admin login is planned there).

## 1. Context

Until now the main app ("Vortex 3D nube") had an **Ideas tab** that stored ideas in the artifact's own database, collection `ideas`, one document per idea: `{ texto, creada (ISO), ejecutada (ISO | null), estado: "pendiente" | "implementada" | "cancelada" }`. That data belongs to one account's artifact: it is not visible from another account or from a Go backend.

Ideas is now an **app inside `apps/`**, with its own front end, API and Postgres table. The tab is removed from the main app and replaced by an entry in the Aplicaciones list.

## 2. Decisions made

- Ideas is its own app: `apps/ideas/`. Not a top-level tab.
- Text only (no images or files). General to the whole project, not tied to a category or model.
- Admin-only; never exposed by the public catalog API.
- Independent of the folder sync: ideas have no folder and no `info.json`.
- **Own Postgres container for now** (database `ideas`), the same pattern as Seller. When the Syncer backend exists, point `DATABASE_URL` at the shared Postgres and move `db/init/001_schema.sql` into the shared migrations; nothing else changes.
- **Access control for now = Seller's pattern**: the API requires the header `X-Vortex-Client` with `API_KEY`, which nginx (not the browser code) adds when it forwards `/api`; the API publishes no port; `Origin` must be in `ALLOWED_ORIGINS`; nginx rate-limits. The front end port is bound to `127.0.0.1` only. **Limit:** anyone who can open the page can read and change ideas, so it must not be exposed to a network until the shared admin login (see the Syncer doc) protects it.

## 3. Data model (Postgres) — `db/init/001_schema.sql`

```sql
idea(
  id bigint generated always as identity primary key,
  text text not null,                          -- trimmed, 1..2000 characters
  status text not null default 'pending',      -- pending | implemented | cancelled
  created_at timestamptz not null default now(),
  executed_at timestamptz null,                -- set only while status = 'implemented'
  updated_at timestamptz not null default now(),
  check ((status = 'implemented') = (executed_at is not null)))
```

Field mapping from the old artifact data: `texto`->`text`, `creada`->`created_at`, `ejecutada`->`executed_at`, `estado`->`status` (`pendiente`->`pending`, `implementada`->`implemented`, `cancelada`->`cancelled`). The UI keeps its Spanish labels.

## 4. Rules

- New ideas start `pending` with `executed_at = null`.
- Changing to `implemented` sets `executed_at = now()` (an idea that is already implemented keeps its original date). Changing to `pending` or `cancelled` clears it. The table check makes any other combination impossible.
- Ordering (done in the API query): pending oldest first (new ones at the bottom); implemented by `executed_at` descending; cancelled by `created_at` descending. Cancelled ideas are shown collapsed.
- Delete is a hard delete, confirmed in the UI with a second click.
- Ctrl/Cmd + Enter adds the idea; the unsent draft stays in `localStorage` (`vx-idea-borrador`).
- The list is reloaded when the browser tab becomes visible again, so ideas added from another device appear.
- User text is always rendered with `textContent` (never as HTML).

## 5. API (`api/`, Go)

- `GET /healthz` (no key) database check.
- `GET /api/admin/ideas?status=` -> `{"items":[...]}` in the order above; optional status filter (invalid -> 422).
- `POST /api/admin/ideas` `{"text"}` -> 201 with the idea. Empty or >2000 characters -> 422 with a Spanish message.
- `PATCH /api/admin/ideas/{id}` `{"text"?, "status"?}` -> 200 with the idea. Nothing to change / invalid status -> 422; unknown id -> 404.
- `DELETE /api/admin/ideas/{id}` -> 204; unknown id -> 404.
- Errors are `{"error": "..."}`. Unknown JSON fields -> 400. Request bodies are limited to 64 KB. Missing/wrong key or disallowed `Origin` -> 403.

An idea looks like `{ id, text, status, created_at, executed_at, updated_at }`.

## 6. Front end (`fe/`)

`fe/index.html` + `fe/app.js`, served by nginx, with the shared header (`vx-header.js`, tab "Aplicaciones"): text box + "Agregar", then Pendientes, Implementadas and Canceladas (collapsed). Per idea: text, created date, executed date, status, actions (implemented, cancel, back to pending / restore, delete). Open it at http://localhost:8081 (`docker compose up --build`).

## 7. Migration of the old ideas

`db/seed/README.md`. Export the `ideas` collection (an array of `{texto, creada, ejecutada, estado}`, or rows wrapped as `{id, data}`) from the account that holds the data and save it as `db/seed/ideas-export.json` (git-ignored). On start the API imports it **once, only if the `idea` table is empty**; all-or-nothing, logged. A missing file is ignored.

## 8. Tests

- `be`: validation, legacy conversion, and (with `IDEAS_TEST_DB` set) the real SQL against Postgres: lifecycle and date rules, ordering and filter, and the table's consistency check.
- `api`: access guard, CRUD, error codes and limits, using an in-memory store.
- Run: `(cd be && go test ./...) && (cd api && go test ./...)`; with a database: `IDEAS_TEST_DB=postgres://vortex:vortex-dev-password@localhost:5432/ideas go test ./...` (needs the `db` port published, see `docker-compose.yml`).

## 9. Open tasks

- [ ] Put the shared admin login in front (see Syncer doc) before exposing the app beyond localhost.
- [ ] Move the table to the shared Postgres once the Syncer backend exists.
- [ ] Run the one-off import of the real ideas from the account that holds them (section 7).
- [ ] Update `CLAUDE.md` ("Ideas" section still says Claude reads `db_list("ideas")`): decide how Claude reads ideas from now on (API or database).
- [ ] Optional: edit an idea's text from the UI (the API already supports it).
