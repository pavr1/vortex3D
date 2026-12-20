# Vortex Syncer

Syncs a local models folder (`category/model/` with `info.json`, images and an STL) with the server catalog. Design and decisions: `docs/requirements.md`.

## Run

```
cp .env.example .env     # then change the passwords
docker compose up --build
```

Open http://localhost:8082 (Chrome) and log in with `ADMIN_USER` / `ADMIN_PASSWORD` (the admin is created on first start only).

| Service | What it is |
|---|---|
| `db` | PostgreSQL 17, schema in `db/init/` (applied on an empty volume) |
| `api` | Go: sync plan/apply, image processing (WebP + thumbnail), auth, catalog, STL download |
| `fe` | nginx: UI (`fe/index.html`, `fe/app.js`), `/images/` from the shared volume, `/api` proxy |

Volumes: `dbdata` (Postgres) and `storage` (`public/images`, `private/stl`, `staging`). Back both up together.

## Tests

```
cd api && go test ./...
```

## info.json (provisional)

```json
{ "vortexCode": "vtx-001-007", "category": "Category title", "title": "...", "description": "...", "license": "CODE", "stl": "path/model.stl" }
```
