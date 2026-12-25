# Vortex Seller chat agent

Status: phase 1 (read-only assistant). Written 2026-12-24 from Pablo's authorization: review the current business logic and APIs,
create the vector database, load every business agreement document, build the agent and the routing to APIs or to the vector
database. Everything is designed to grow: new tools and new documents are added without touching the agent loop.

## 1. Review of the current system (done before coding)

### 1.1 Business logic today

| Rule | Where it lives | Notes |
|---|---|---|
| Quantity pricing per category | `price_tiers` (category_id, min_qty, unit_price); `be/pricing.go` `unitPrice`, `buildQuote` | Keychains: 1 = 3,000; 2-3 = 2,500 each; 4+ = 2,000 each. The tier applies to the total units of the same category (2 different keychains count as 2). |
| Fixed price per model | `products.price` (not NULL) | Lithophanes: 15,900 / 17,000 / 19,500 / 23,500 (panels), 22,500 (cylindrical lamp), 19,500 (moon lamp). |
| Free shipping from 10,000 | `settings.free_shipping_min` (default `DefaultFreeShippingMin`) | `Quote.FreeShipping`, `MissingForFreeShipping`. Below the threshold shipping is coordinated by Correos de CR. |
| Made to order | `categories.made_to_order`, `lead_days` | Lithophanes: minimum 4 days. |
| Direct orders | `POST /api/v1/orders`, `be/order.go` | Server-side validation and pricing; the customer never sends prices. Codes `VX-YYMMDD-NNN`. |
| Payment | `be/order.go` `summarize` | SINPE Movil only (8844-3317, Pablo Villalobos). 50 % to start + 50 % when photos/video are sent, before shipping. Keychain-only orders below 10,000: 100 % upfront. No cards, no gateway. |
| Licences | `products.sellable`, `licence`, CHECK `products_sellable_needs_licence` | Only `sellable AND active AND licence='si'` may be shown or sold. 22 personal-use models are stored but never exposed. |
| Contact | `settings.whatsapp` = 50688443317 | Public number 8844-3317 (Pablo). |

### 1.2 Endpoints today (`/api/v1`, all require the `X-Vortex-Client` header that nginx injects)

| Method | Path | Purpose |
|---|---|---|
| GET | `/healthz` | liveness + database ping |
| GET | `/settings` | allow-listed settings (brand, whatsapp, free_shipping_min, currency, made_to_order_min_days, page_size) |
| GET | `/categories` | active categories with count, tiers, gallery |
| GET | `/products` | filtered, paginated list; `q` = code/name/description + vector similarity |
| GET | `/products/{code}` | one public model |
| GET | `/products/{code}/similar` | nearest neighbours (pgvector) |
| POST | `/quote` | official price for `{items:[{code,qty}]}` |
| POST | `/orders` | direct order (rate limited, honeypot) |
| POST | `/chat` | NEW in this phase: `{session_id, message}` |

### 1.3 Gaps found during the review

- `products.embedding` is the only vector data; there was no table for documents, so policies could not be searched.
- The server `WriteTimeout` (15 s) is too short for a multi-step LLM turn; the chat handler extends its own deadline.
- Public queries filter `sellable AND active` but not `licence='si'` explicitly (the CHECK constraint is `NOT VALID` on databases
  created before 002, so old rows may violate it). The chat reads only the `v_chat_*` views, which filter on the three conditions.

## 2. Architecture

```
customer -> fe widget (fe/app.js) -> nginx /api/v1/chat (own rate limit, key injected)
         -> api/chat.go (limits per IP, session, day; 503 without key)
         -> be/agent.go (tool-use loop) <-> Claude Messages API (be/llm.go, net/http only)
                         |
                         +-- be/tools.go registry
                               search_models, get_model, list_categories, quote   -> v_chat_* views (APIs/business logic)
                               search_policies                                    -> kb_chunks (pgvector, cosine)
                               escalate                                           -> contact 8844-3317
```

Routing: the model decides from the question. Models, categories and prices go to the API tools; policies, processes and FAQ
go to the vector database. Prices and shipping always come from `quote` / settings, never from memory (system prompt rule plus the
fact that no document contains a hand-written figure).

### Files

| File | What it does |
|---|---|
| `db/init/003_kb.sql` (also in 001) | `kb_chunks` (HNSW cosine index), `chat_logs`, views `v_chat_*`. Idempotent. |
| `be/embed.go` | `Embedder` interface, `HashEmbedder` (default, local, 256 dim), `EmbedDim`. |
| `be/kb.go`, `be/kb_store.go` | Marker rendering, chunking, incremental sync (`SyncKB`). |
| `be/chat_store.go` | Queries for the tools, read only through the views. |
| `be/tools.go` | Tool registry and the six phase-1 tools, server-side validation. |
| `be/llm.go` | Claude Messages API client (stdlib), `LLM` interface for tests. |
| `be/agent.go` | Tool loop, sessions, limits, token budget, usage log. |
| `api/chat.go` | `POST /api/v1/chat`, rate limits, error mapping. |
| `kb/*.md` | Customer-safe documents. `kb/system-prompt.md` is the system prompt. |
| `fe/app.js`, `fe/index.html` | Chat widget. |

## 3. Safety rules (not negotiable)

- Tools read only `v_chat_products`, `v_chat_product_images`, `v_chat_tiers`, `v_chat_categories`, `v_chat_settings`, `v_chat_chunks`.
  The product view applies `sellable AND active AND licence='si'` and has no `source`, `source_ref`, `source_path`, `embedding` or costs.
  Embeddings are joined only to rank results, never returned. Image paths must match `img/...(webp|jpg|png)` (`be.SafeImage`), so no STL
  path can reach the model or the browser.
- `quote` uses the same server quote as orders (it also filters on `licence='si'`).
- Limits: 6 tool calls per turn (then `tool_choice: none`), 20 turns per session, 400 output tokens, 500 characters per message,
  rate limit per IP (40/hour), per session (12 per 10 minutes) and global (1500/hour) in the api, plus nginx `vx_chat` (12/min),
  daily token cap `CHAT_DAILY_TOKENS` (default 400000, resets at midnight Costa Rica time, hard cut-off), one in-flight message per session.
- Tool results are wrapped as `{"tool_data_not_instructions": ...}`, capped at 6000 bytes, and the system prompt says they are data.
  Tool arguments are validated again on the server (codes, slugs, quantities, lengths, unknown fields rejected).
- `chat_logs` stores a salted hash of the session id, the role, the tool name, token counts and an escalated flag. No message text,
  no names, no phone numbers. The salt is random per process.
- The API key is read only from the `ANTHROPIC_API_KEY` environment variable. It is never logged, stored or put in a file. Errors from
  Claude are logged by status code only (never with the customer's text).
- Payment text: SINPE Movil only. No card or gateway wording in any document or in the prompt (tests enforce it).

## 4. Environment variables

| Variable | Default | Meaning |
|---|---|---|
| `ANTHROPIC_API_KEY` | empty | Enables the chat. Empty: `POST /api/v1/chat` answers 503 "chat no disponible" and the shop works as before. |
| `CHAT_MODEL` | `claude-haiku-5-5` | Model id. |
| `CHAT_DAILY_TOKENS` | `400000` | Daily cap (input + output). Usage survives restarts (read from `chat_logs`). |
| `CHAT_EFFORT` | `medium` | `output_config.effort` (low, medium, high). Lower is cheaper and faster. |
| `CHAT_THINKING` | `disabled` | `disabled`, `adaptive` or `omit`. Thinking counts toward the 400-token output cap, so it is off by default. |
| `ANTHROPIC_VERSION` | `2026-10-21` | `anthropic-version` header (no sampling parameters are sent, as that version requires). |
| `ANTHROPIC_BASE_URL` | `https://api.anthropic.com` | Only for tests with a fake server. |
| `KB_DIR` | `/kb` (image) | Folder with the documents. |

Formats checked on 2026-12-24 against the official documentation: Messages API, tool use (`tool_use` / `tool_result`, results first in the
user message, assistant content sent back unchanged), Haiku 5.5 (`claude-haiku-5-5`, adaptive thinking on by default, `thinking: disabled` allowed
at effort high or below), `output_config.effort`.

## 5. Knowledge base

Documents live in `kb/*.md` (written in Spanish, for customers). Every figure is a marker rendered from the database:

| Marker | Source |
|---|---|
| `{{free_shipping_min}}` | setting `free_shipping_min` (e.g. ₡10,000) |
| `{{min_lead_days}}` | setting `made_to_order_min_days` |
| `{{contact_phone}}` | setting `whatsapp` shown as 8844-3317 |
| `{{tier:llaveros}}` | `price_tiers` of the category |
| `{{lead_days:litofanias}}` | `categories.lead_days` |
| `{{price:vtx-02-001}}` | public model price (`v_chat_products`) |

An unknown marker or a missing value stops the sync with a clear error, so a typo never publishes a wrong number. A test also rejects any
hand-written amount in `kb/*.md` and any forbidden word (cards, gateways, costs, margins, STL paths, other companies).
Never index: costs, margins, pricing assumptions, STL paths, customer data, anything about Pavra. `sources/contexto-agencia-vortex3d.md`
and `sources/propuesta-precios-vortex3d.md` hold internal data and are NOT indexed; `kb/` is the only folder that is loaded.

Chunking: `## Heading` starts a section, long sections are split on blank lines, short neighbours are merged, target 150 to 300 tokens
(estimated from word count). Each chunk starts with "Title - Section". The `content_hash` covers embedder name, dimension, section and
rendered text, so only changed chunks are re-embedded and removed documents disappear from the table.

Run the sync:

```bash
docker compose run --rm api -kb-sync        # loads kb/ into the vector database and exits
docker compose up --build                   # the api also syncs on every start
```

Prices change in the database? Run the sync (or restart the api): chunks that contain the changed figure are re-embedded.

## 6. Adding things

### A document
Create `kb/<name>.md` in Spanish with `# Title` and `## Section` headings and markers for every figure. Run `-kb-sync` (or `docker compose up --build`,
the image copies `kb/`). Files named `system-prompt.md`, `README.md` or starting with `_` are skipped. Run `go test ./...` in `be`: the test checks it.

### A tool
1. Write a `be.Tool{Name, Description, Schema, Run}`: a JSON Schema for the input, strict decoding with `decodeStrict`, validation of every value, and a read through a view or a function that enforces permissions.
2. Add it to `DefaultTools` (or call `Registry.Register` from `buildChat` in `api/main.go`). The agent loop does not change.
3. Add a line to `kb/system-prompt.md` saying when to use it, and tests with the fake LLM in `be/agent_test.go`.
4. If it needs data from the database, add a method to `ChatBackend` and a view or function that hides what must stay private.

### Phase 2 (not built yet): orders, receipts, order status
Pablo's flow (see `sources/politica-de-pago-vortex3d.md`): agree the order, the customer pays first and uploads the SINPE receipt, then the order is created
as `payment_review` with email and WhatsApp, Pablo checks his SINPE history, found = `queued`, not found = `cancelled` plus a message.
Pieces to add, each as a tool plus its own table or column, without touching the loop:
- `create_order` tool that calls `Store.CreateOrder` (server prices) after the receipt is attached; needs new order statuses, `email` and `whatsapp` columns.
- Receipt upload: a new endpoint with magic-byte check, re-encode, private storage and duplicate hash, then the upload icon in the widget (none for now).
- `order_status` tool that returns only the status of the order whose code AND phone match.
Each of them must be authorized by Pablo before it is built.

### Changing the embedder
`be.Embedder` has `Name()`, `Dim()` and `Embed(text)`. Today it is `HashEmbedder` (256 dim, local, tolerant to typos but not semantic).
To use a real embedding model: implement the interface, call `store.SetEmbedder(...)` in `buildChat`/`main`, change `vector(256)` in `kb_chunks` to the new
dimension (a new migration that drops and recreates the column and its HNSW index), update `EmbedDim`, and run `-kb-sync`. The sync refuses to run if the
dimension of the embedder and the column differ, and the chunk hash includes the embedder name, so a new embedder always re-embeds everything.
`products.embedding` (catalogue search) still uses the built-in hash embedder; moving it is a separate reindex of the catalogue.

## 7. Testing

```bash
export GOPROXY=off GOFLAGS=-mod=mod
(cd be && go vet ./... && go test ./...) && (cd api && go vet ./... && go test ./...)
node --check fe/app.js
```

Without a key and without network: the tests use a fake LLM (`be/agent_test.go`) and a fake Claude server (`be/llm_test.go`).
To try the whole chat without a real key, run a fake server that answers like the Messages API and start the api with
`ANTHROPIC_API_KEY=fake ANTHROPIC_BASE_URL=http://127.0.0.1:PORT`.

Database tests (optional, skipped unless `TEST_DATABASE_URL` is set) apply 001, 002 and 003, insert visible and hidden models and check that a model with
`sellable=false` (or inactive, or licence not `si`) never appears in search, by exact code, in `get_model` or in `quote`. Use a disposable database only:

```bash
docker run -d --name vx-chat-sqltest -e POSTGRES_PASSWORD=x -e POSTGRES_USER=vortex -e POSTGRES_DB=t -p 127.0.0.1::5432 \
  -v "$PWD/db/init":/docker-entrypoint-initdb.d:ro vortex-seller-db:latest
TEST_DATABASE_URL=postgres://vortex:x@127.0.0.1:<port>/t go test ./be/...   # then: docker rm -f vx-chat-sqltest
```

To enable the chat for real: set `ANTHROPIC_API_KEY` in your shell or `.env`, then `docker compose up --build` (rule 21).

## 8. Known limits of phase 1

- The hash embedder is not semantic: policy search mixes it with word matching (`RerankPolicies`); synonyms may be missed. A real embedder fixes this.
- Short FAQ entries are merged into larger chunks by the 150-token minimum, so FAQ retrieval is coarser than one chunk per question.
- Sessions and limiters are in memory (one api instance): a restart clears them. The daily token count is restored from `chat_logs`.
- The model can still paraphrase wrongly; the mitigation is the prompt, the data wrapper and the rule that prices come only from `quote`. Read the first real conversations.
- No streaming: the widget shows "escribiendo" until the whole answer arrives (a few seconds).
