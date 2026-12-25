# Vortex Syncer

Reads the model sources (URLs), keeps one table of models with Vortex Codes (`vtx<source>-<category:03d>-<number:03d>`, e.g. `vtx1-001-001`) and licenses (`Com`, `NotCom`, `NotSet`), and groups models in 14 generic categories (theme) with a product type (format) and tags, updates the catalog (adds missing, removes Discontinued). Design and decisions: `docs/requirements.md`.

## Run

```
cp .env.example .env     # then change the passwords
docker compose up --build
```

Open http://localhost:8082 and log in with `ADMIN_USER` / `ADMIN_PASSWORD` (the admin is created on first start only).

| Service | What it is |
|---|---|
| `db` | PostgreSQL 17 (login tables in `db/init/`; catalog tables are created by the API on start) |
| `api` | Go: sources, concurrent sync, codes, licenses, catalog, auth |
| `fe` | nginx: UI (`fe/index.html`, `fe/app.js`) and `/api` proxy |

## Tests

```
cd api && go vet ./... && go test ./...
```
