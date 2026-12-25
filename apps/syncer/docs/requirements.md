# App: Syncer + Catalog (design v0.4)

Date: 2026-12-24. Location: `apps/syncer/` (shown in the main app's Apps tab). Go backend, Postgres, nginx, Docker Compose.
v0.4 replaces the v0.3 folder-upload design (local `category/model/` folders, image processing, private STL storage). The Syncer no longer copies files: it **reads sources (URLs)** and keeps metadata and links.

## 1. Decisions (Pablo, 2026-12-24)

- Step 1 of the Syncer = read the source URLs and generate the model documents/tables (the proof of concept in `sources/fuentes/`).
- A **source** is a row: incremental code, URL, description (plus an adapter `kind`). The source code goes into every Vortex Code.
- **Vortex Code**: `vtx<source>-<category:03d>-<number:03d>`: source without padding, category and number zero-padded to 3 digits. Example: `vtx1-001-001` and `vtx2-001-002`, `vtx12-030-105` (two sources, same category, number is consecutive **per category** across sources).
- Source categories can repeat across sources. Models of the same generic category are mixed in one category; the source code tells where each came from.
- **Generic categories = the THEME** of a model (what it represents), a **fixed list of 14**, codes 1..14 (seeded by `api/migrate.go`): 1 Animales, 2 Personajes y franquicias, 3 Videojuegos, 4 Películas y series, 5 Vehículos, 6 Hogar y decoración, 7 Utilidad y organización, 8 Iluminación, 9 Navidad, 10 Halloween y terror, 11 Deportes, 12 Fantasía y criaturas, 13 Juegos y juguetes, 14 Fan art y otros. The categories of each source are not copied: the editable mapping table (`category_map`) translates a source category to one of them (several source categories can map to one). Generic buckets such as "otros modelos" are categorised model by model from the name. The button "Suggest categories by keywords" (and every sync, for new models) applies the keyword rules in `api/classify.go`; what no rule recognises stays without category (no code) until mapped by hand.
- **Product type = the FORMAT** of the piece (Llavero, Imán, Lámpara, Soporte, Articulado, Maceta, Figura, or empty). Separate attribute, detected from the name with keywords, editable by hand (`PATCH /api/admin/models/{id} {productType}`; a hand edit is kept by later syncs). **Tags = free labels** (the source category name and the franchise keyword when recognised). Neither type nor tags are part of the Vortex Code, which only uses the category. Example: a bee keychain = category Animales + type Llavero + tags `abejas`. The public API filters with `GET /api/catalog?category=<code or slug>&type=<type>`.
- New code format applies to everything except **lithophanes** (customised in the app). Lamps etc. do carry it.
- **Existence key** = (source, source category, model name). Found → keep its code. Not found → add it with the next number of its category.
- **License field**: camelCase values: `Com` (the source explicitly allows selling), `NotCom` (the source explicitly forbids it), `NotSet` (nothing said, default); the feed may send them in any case, `_`/`-` ignored. **Brands and characters default to `NotCom`**: hidden from the site but always available on direct request.
- The model's **STL URL** (as given by the source) is stored, so nothing has to be downloaded by hand. The image URL and the page URL are stored too. Nothing is downloaded or copied.
- **Sync** reads all enabled sources concurrently (goroutines), compares by the existence key, and shows source > categories > models. **New models are highlighted; models that existed but are gone from the source are shown in red and become `Discontinued`** (never deleted; they come back to `active` if they reappear).
- **Update catalog** button (one transaction): adds to the `catalog` table the active models that are not there and removes the rows whose model is `Discontinued`; everything else is untouched. Answer `{added, removed}`. The catalog table is the one used to load all categories and models.
- **Enabled switches (manual)**: every model and every generic category has an `enabled` flag, edited by hand (checkbox in the UI; `PATCH /api/admin/models/{id} {enabled?, license?}`, `PATCH /api/admin/categories/{id} {enabled}`). A sync never changes it. **Enabled wins over the license**: a disabled model or category is never public, even if it is `Com` (e.g. Christmas models disabled from January). The license only matters among enabled items.
- Public site: only catalog rows that are enabled, whose model is enabled and active, `Com`, in an enabled category. STL URLs are never public.

## 2. Data model

`source`, `category` (generic; `code`, `last_number`), `category_map` (source + category key → generic category), `model` (one row per source model: source_category, name, category_id, model_number, `code`, license + evidence + `license_locked`, stl_url, image_url, page_url, status `active|discontinued`, `created_run`, `last_run`), `catalog` (code, model_id, enabled, added_at), `sync_run`. Tables are created by `api/migrate.go` on start; the first start on a v0.3 database replaces the old folder-upload tables (they only held test data). Login tables stay in `db/init/001_schema.sql`.

- A model whose source category is not mapped yet has **no code** (shown as "no category"). Mapping it (one by one, or "create generic categories for every unmapped one") hands out the numbers.
- Re-mapping a category re-codes its models, and is refused if any of them is already in the catalog.
- A manual license edit sets `license_locked`; later syncs keep it.
- An empty answer from a source is treated as an error, so a broken source never discontinues everything.
- Numbers are handed out after the rows are saved, category by category in ascending order, one short transaction each (no deadlock between sources sharing a category).

## 3. Source adapters (`api/adapters.go`)

- `feed`: any URL serving `{"models":[{category,name,ref,license,licenseEvidence,stlUrl,imageUrl,pageUrl}]}` (or a bare array). Used for sources that need a prepared feed.
- `blacknet3d`: public catalog API (titles, categories, cover images; STL link = `/api/library/download/<id>`, needs the member login to open).
- Pending adapters: Maestro 3D (member area; declares its own license per model), Método 3D (Drive links), Vyral (`https://www.vyralstlapp.site/`). They need an access decision from Pablo (login) before they can be read.

## 4. API

Public: `GET /api/catalog`. Auth: `POST /api/auth/login|logout`, `GET /api/auth/me`. Admin (session + `X-Requested-With: vortex`):
`GET/POST /api/admin/sources`, `PATCH /api/admin/sources/{id}`, `DELETE /api/admin/sources/{id}[?force=1]` (removes models, mappings and catalog rows; 409 if it has catalog rows and no `force`), `GET /api/admin/sources/{id}/categories|models`, `POST /api/admin/sync`, `GET /api/admin/sync/status`, `GET/POST /api/admin/categories`, `PUT /api/admin/category-map`, `POST /api/admin/category-map/auto`, `PATCH /api/admin/models/{id}`, `POST /api/admin/catalog/promote`, `GET /api/admin/catalog`, `PATCH /api/admin/catalog/{code}`.

## 5. UI

Tabs: **Sources & sync** (sources table, "Sync all", live progress per source, then source > category > model tree with new = green, discontinued = red, license selector per model, generic-category selector per source category, "Update catalog (add new, remove discontinued)"), **Categories** (generic categories), **Catalog**.

## 5b. Big tables: paging, search, indexes

- `GET /api/admin/catalog?q=&category=<code>&type=&license=&status=&page=&pageSize=` pages and filters on the **server** (`{rows, total, page, pageSize, categories, types}`; pageSize 25/50/100, max 200). The Catalog tab shows the image of each model (56 px thumbnail, lazy), a search box (debounce 300 ms), filters and prev/next.
- Search = `LIKE '%text%'` on `model.name_key` (case and accents ignored, the term goes through `normKey`), the Vortex Code and the tags. `%`, `_` and `\` typed by the user are escaped.
- Indexes (idempotent, in `api/migrate.go`): `pg_trgm` GIN indexes on `model.name_key`, `model.code`, `catalog.code`; btree on `model(status)`, `model(category_id)`, `model(product_type)`, `model(license)`, `catalog(model_id)`.
- In the Sources tab a source's models are listed 100 per category ("Show more") and a search box filters them in the browser.

## 5c. Source kinds, manual categories, sync selection

- **Kinds** (dropdown labels): `feed` Feed (JSON), `html` Web page (HTML), `blacknet3d` BlackNet3D, `vyral` Vyral. A `feed` URL that answers with a web page is rejected with "the URL returned a web page, not JSON (kind feed)". The kind of an existing source can be corrected with `PATCH /api/admin/sources/{id} {kind}` (the source code, its id, never changes).
- **`vyral`**: reads the public page https://www.vyralstlapp.site/, finds its JS bundle and extracts the packs it embeds (`{id:"stl-...",title,imageUrl,fileCount,description,externalUrl}`): 181 entries, each one a Google Drive **folder** (stlUrl = the folder, pageUrl = the site; 4 entries have no link). Category of the source = "Vyral packs"; the generic category comes from the keyword rules on the title; brand / character titles are `NotCom`. No login, nothing downloaded. Limit: if the site changes its bundle the adapter reports it instead of returning an empty list.
- **`html`** (generic web page): takes the links of the HTML the server sends that point to Google Drive folders/files, Mega, Dropbox, MediaFire or `.stl/.zip/.3mf/.rar/.7z/.obj` files. Name = link text (or title/alt/file name); image = the `<img>` inside the link or right before it; source category = nearest heading (h1-h4) above. Limits: no JavaScript is run (a page drawn by JS, like Vyral's, gives "no model links found"), no pagination, no login.
- **BlackNet3D has no description** (its catalog API only gives id, job code, title, category, image, publication date and `is_free`; no per-model endpoint), so the categories of its "otros modelos" cannot come from a description: they come from the model name (`api/classify.go`).
- **Manual category per model**: `PATCH /api/admin/models/{id} {categoryId}` and `POST /api/admin/models/categorize {ids, categoryId}` give the model a new number in that category (its code changes) and set `category_locked`: syncs, keyword rules and category maps never change it. Refused (409 / `refused` count) for models already in the catalog. UI (Sources tab, each model row): a category selector, a checkbox, "Select all shown", a category selector + "Assign to selected (n)", and the filter "Only without category".
- **Sync selection**: checkbox per source + "Sync selected", a "Sync" button per source and "Sync all sources" (`POST /api/admin/sync {sourceIds}`); the progress table only lists the sources being synced.

## 6. Open items

- [ ] **Link to a specific model in Maestro 3D.** `https://www.master3d.online/es/membros` keeps the same URL whatever model is open, so a stored link would not open the model. Needs inspection of the site (query/hash/route parameter, or the model's own page) to find a reference that loads the right model.
- [ ] Access for login-only sources (Maestro 3D, Método 3D Drive) and their adapters (Vyral is done: public bundle).
- [ ] Seed list of generic categories and the mapping from the source categories (today created from the source names with the auto button).
- [ ] Decide whether `NotSet` models should appear on the site (today only `Com` does).
- [ ] Pagination of the BlackNet3D API must be confirmed against the live API (adapter follows `?page=N`).
- [ ] Manual test by Pablo in the browser.
