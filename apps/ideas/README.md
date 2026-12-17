# Vortex Ideas

Lista de ideas del proyecto, guardada en PostgreSQL: se anotan, se marcan como pendientes, implementadas o canceladas, y se borran.
API REST en Go + pantalla web. Todo corre con Docker Compose. Mismo patrón que `apps/seller`.

```
ideas/
├── db/    PostgreSQL 17: esquema (init/001_schema.sql) y carpeta seed/ para importar las ideas viejas
├── be/    Go (librería): reglas (estados, fechas), validación y consultas
├── api/   Go (servicio): API REST /api/admin/ideas; usa be
├── fe/    Pantalla (HTML/JS) servida por nginx, que reenvía /api al servicio api
├── docs/  requirements.md
└── docker-compose.yml   db + api + fe
```

## Correr en local
Requiere Docker Desktop.
```bash
docker compose up --build
```
Abrir http://localhost:8081. Los datos quedan en el volumen `dbdata` (`docker compose down -v` los borra).
El puerto solo se abre en tu compu (`127.0.0.1`).

## API (`/api/admin/ideas`)
| Método | Ruta | Para qué |
|---|---|---|
| GET | `/api/admin/ideas?status=pending\|implemented\|cancelled` | lista (ya ordenada por grupo); sin `status` trae todas |
| POST | `/api/admin/ideas` `{"text"}` | crea una idea pendiente (1 a 2000 caracteres) |
| PATCH | `/api/admin/ideas/{id}` `{"text"?,"status"?}` | edita el texto y/o cambia el estado |
| DELETE | `/api/admin/ideas/{id}` | borra |

Pasar a `implemented` fija la fecha de ejecución; volver a `pending` o `cancelled` la borra.
Probar con curl desde la compu (la clave la pone nginx; directo a la API hay que mandarla):
```bash
curl -s localhost:8081/api/admin/ideas
curl -s -X POST -d '{"text":"mi idea"}' localhost:8081/api/admin/ideas
```

## Seguridad (lo que hay y lo que falta)
- La API exige la cabecera `X-Vortex-Client` con `API_KEY`; sin ella o con otra clave responde 403. Si llega `Origin`, debe estar en `ALLOWED_ORIGINS`.
- La clave **no está en el código del navegador**: nginx la agrega al reenviar `/api`, y el servicio `api` no publica puertos.
- nginx limita a 20 peticiones/s por IP y el cuerpo a 64 KB.
- **Falta el login.** Quien pueda abrir la pantalla puede leer y cambiar las ideas. Por eso el puerto está atado a `127.0.0.1`. Antes de abrirla a una red hay que poner delante el login de admin compartido (ver `apps/syncer/docs/requirements.md`).
- En un servidor real: copiar `.env.example` a `.env` y cambiar `API_KEY` y `DB_PASSWORD`.

## Importar las ideas que hoy están en el artifact
Ver `db/seed/README.md`: se guarda un `ideas-export.json` en `db/seed/` y la API lo importa una sola vez, solo si la tabla está vacía.

## Pruebas
```bash
(cd be && go test ./...) && (cd api && go test ./...)
```
Con base de datos real (publicar antes el puerto 5432 del servicio `db` en `docker-compose.yml`):
```bash
cd be && IDEAS_TEST_DB=postgres://vortex:vortex-dev-password@localhost:5432/ideas go test ./...
```
Las pruebas con base borran las ideas de esa base: usa una de pruebas.
