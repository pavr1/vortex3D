# Vortex Seller (la tienda la ven como "Vortex 3D")

Catálogo dinámico: PostgreSQL con vectores + API REST en Go + tienda web. Todo corre con Docker Compose.

```
seller/
├── db/    PostgreSQL 17 + pgvector: esquema (init/), datos iniciales (seed/catalog.json)
├── be/    Go (librería): negocio y datos: consultas, búsqueda vectorial, precios por cantidad, carga inicial
├── api/   Go (servicio): API REST pública de solo lectura + cotización; usa be
├── fe/    Tienda web (HTML/JS) servida por nginx, que reenvía /api al servicio api
└── docker-compose.yml   db + api + fe
```

## Correr en local
Requiere Docker Desktop.
```bash
docker compose up --build
```
Abrir http://localhost:8080. La primera vez carga el catálogo (68 modelos) en la base. Los datos quedan en el volumen `dbdata`
(`docker compose down -v` los borra). Para recargar el catálogo desde `db/seed/catalog.json`: `SEED_MODE=always docker compose up --build`.

## API (`/api/v1`, sin login)
| Método | Ruta | Para qué |
|---|---|---|
| GET | `/settings` | marca, WhatsApp, envío gratis, tamaño de página |
| GET | `/categories` | categorías con conteo, precios por cantidad, aviso y galería |
| GET | `/products?category=&q=&featured=1&sort=name\|name_desc\|random\|featured&limit=&offset=` | lista paginada; `q` busca por código, nombre, descripción y por similitud (vectores) |
| GET | `/products/{code}` | un modelo (`vtx-##-###`) |
| GET | `/products/{code}/similar` | modelos parecidos (pgvector) |
| POST | `/quote` `{"items":[{"code","qty"}]}` | total del pedido calculado con los precios de la base |

Solo se ven los modelos con `sellable = true` y `active = true`; los de licencia personal quedan en la base pero nunca salen.

## Seguridad: "solo el UI puede llamar la API"
- La API exige la cabecera `X-Vortex-Client` con la clave `API_KEY`; sin ella o con otra clave responde 403. Si llega `Origin`, debe estar en `ALLOWED_ORIGINS`.
- La clave **no está en el código del navegador**: nginx (servicio `fe`) la agrega al reenviar `/api`, y el servicio `api` no publica puertos, solo la red interna de Docker lo alcanza.
- nginx limita a 20 peticiones/s por IP. Límite honesto: quien visite la tienda puede llamar `/api` a través del sitio (es un catálogo público); la protección evita llamadas directas, otros orígenes y scripts que no pasen por la tienda.
- En un servidor real: copiar `.env.example` a `.env` y cambiar `API_KEY` y `DB_PASSWORD`; agregar HTTPS (por ejemplo Caddy delante de `fe`).

## Búsqueda vectorial
`be/embed.go` convierte nombre + categoría en un vector de 256 dimensiones (palabras y trigramas de letras, sin servicios externos) que se guarda en `products.embedding` (índice HNSW). Sirve para tolerar errores de escritura ("perrito" → perros) y para "También te pueden gustar". Si luego se usa un modelo de lenguaje real, solo cambia `Embed` y la dimensión en `db/init/001_schema.sql`.

## Catálogo y códigos
`db/seed/build_seed.py` genera `catalog.json` desde `Vortex 3D/sources/Catalogo/*/info.txt` y los JSON de litofanías. Los códigos `vtx-##-###` ya asignados no cambian.
Las 22 modelos de uso personal (`sellable=false`) tienen código reservado y no tienen imagen publicada.

## Pruebas
```bash
(cd be && go test ./...) && (cd api && go test ./...)
```
