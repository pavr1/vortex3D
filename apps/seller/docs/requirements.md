# Vortex 3D — Webapp: Requerimientos

- **Fecha:** 10 de diciembre de 2026
- **Estado:** borrador desde cero (reemplaza la versión del 7 de diciembre).
- **Alcance de este documento:** requerimientos técnicos y de catálogo. El registro de pedidos directo en la app entra desde 2026-12-24 (ver 2.4); pagos en línea y finanzas siguen fuera por ahora (el pago es por SINPE Móvil, ver `sources/politica-de-pago-vortex3d.md`).

---

## 1. Objetivo

Una página web de Vortex 3D que se vea profesional, sea interactiva y dé ganas de comprar, con un catálogo de modelos ordenado por categoría donde cada modelo tiene un código `vtx` para pedirlo exacto.

## 2. Requerimientos técnicos

### 2.1 General
- Usar tecnología actual y mantenida tanto en front end como en back end.
- Móvil primero (la mayoría llega desde Facebook, Instagram y WhatsApp).
- Español de Costa Rica.
- Que la página nunca se sienta pegada, aunque el catálogo tenga miles de modelos.

### 2.2 Back end: Go
- Propuesta de Pablo: Go con procesamiento concurrente. **Se confirma como buena opción**: goroutines baratas, un solo binario fácil de desplegar, buen manejo de miles de conexiones WebSocket y de procesamiento de imágenes en paralelo.
- Alternativas consideradas (no recomendadas aquí): Node/NestJS (menos eficiente en concurrencia y Pablo no es experto), Rust (más lento de desarrollar sin necesidad).
- Recomendación de piezas: `net/http` + router `chi`, WebSocket con `coder/websocket`, acceso a datos con `pgx` + `sqlc`, migraciones con `goose`.
- El procesamiento pesado (leer fuentes, generar miniaturas, poner el código sobre la imagen) corre en un pool de workers concurrente, nunca dentro de la petición del usuario.

### 2.3 Base de datos: PostgreSQL
- Guarda categorías, modelos, fuentes e imágenes.
- Búsqueda y filtros con índices y búsqueda de texto completo (`tsvector`) y `pg_trgm` para tolerar errores de escritura.
- Las imágenes viven en disco o almacenamiento de objetos; en la base solo la ruta.

### 2.4 Front end
Pablo no es experto, así que se proponen opciones:

| Opción | Qué es | Pros | Contras |
|---|---|---|---|
| **A. Next.js (React) + Tailwind + shadcn/ui + Framer Motion** | El estándar actual | Más ejemplos y componentes listos, mejor aspecto profesional con poco esfuerzo, animaciones fáciles | Más pesado |
| B. SvelteKit + Tailwind | Más liviano y rápido | Código más simple, muy fluido | Menos componentes listos |
| C. Astro + islas interactivas | Muy rápido para contenido | Carga casi instantánea | Menos natural para la interacción en vivo |

**Recomendación: opción A.** Resultado visual más pulido con menos trabajo, y Claude puede escribirlo y mantenerlo.

Experiencia deseada:
- Efectos en los controles: botones y tarjetas con hover, transiciones suaves, filtros animados, esqueletos de carga (skeletons).
- Rejilla de modelos con tarjetas grandes de imagen, vista de detalle con galería y el código `vtx` bien visible y botón de copiar.
- Botón "Pedir este modelo" que abre el formulario de pedido directo con el modelo ya agregado (decisión de Pablo, 2026-12-24: el pedido se registra en la app, ya no se arma por WhatsApp). El contacto público es el 8844-3317 (WhatsApp/teléfono personal de Pablo).
- Modo claro/oscuro opcional, identidad con el logo y los colores de Vortex 3D.

### 2.5 Carga de datos por oleadas (WebSocket)
- El catálogo se envía por WebSocket en lotes (por ejemplo de 20 a 50 modelos), empezando por lo que el usuario ve primero.
- El cliente va pintando cada lote conforme llega, sin bloquear la pantalla (virtualización de la lista).
- Las imágenes se piden bajo demanda (lazy loading) en formato WebP en varios tamaños, con miniatura liviana primero.
- Los filtros y la búsqueda reinician el flujo y piden solo los resultados pedidos.
- Si el WebSocket falla, el sitio cae a una API HTTP paginada normal.
- Nota: un WebSocket es ideal para el flujo en vivo; para el primer vistazo y para buscadores (SEO) las páginas clave también se generan en el servidor.

### 2.6 Página principal (dashboard)
- El enlace de Vortex 3D abre directo la **página principal**, que funciona como dashboard del catálogo.
- Muestra información de las **categorías** (nombre, cantidad de modelos y una imagen representativa) para entrar a cada una.
- **Banners** con los modelos en tendencia y más fáciles de vender: llaveros, lámparas, litofanías, etc. Rotan solos y se pueden cambiar.
- Los modelos destacados se marcan en el catálogo (campo "destacado") y Pablo decide cuáles salen en los banners.
- Búsqueda por código `vtx` y filtros visibles desde la página principal.
- **Categoría activa configurable:** al cargar, la página muestra "Todas" (ALL) o una categoría específica. Pablo configura cuál es la categoría por defecto, para cambiarla por temporada (Navidad, Halloween, San Valentín, etc.).
- **Lista de modelos** debajo, con los modelos de la categoría seleccionada.
- **Búsqueda** tipo "like" (coincidencia parcial) por código, nombre y descripción.
- **Carga por chunks** de 20, 50 o 100 modelos (tamaño configurable). Al llegar al final de la lista se cargan los siguientes automáticamente (scroll infinito).
- **Cada tarjeta de modelo** trae: foto del modelo, botón **Detalles** y botón **+** para agregar al carrito.
- **Detalles** abre una ventana (modal) con la información del modelo, sus fotos, código `vtx`, categoría y tamaños/precios.
- **Carrito:** acumula los modelos elegidos con tamaño y cantidad.
- **Pedidos directos (decidido 2026-12-24):** al terminar el carrito, el cliente llena un formulario (nombre, teléfono, dirección o recoger, notas) y la app guarda un **pedido** en las tablas `orders` y `order_items` de la base de datos, con un código corto (VX-AAMMDD-NNN), las líneas (código `vtx`, cantidad, precio calculado por el servidor), los datos del cliente y su estado. Ya no se arma el pedido desde WhatsApp. Pablo ve y gestiona los pedidos desde la base de datos; no hay consulta pública de pedidos. Política de pago (50 % al iniciar, 50 % al enviar fotos y video, llaveros menores a ₡10,000 al 100 %, adelanto no reembolsable, saldo en 3 días): `sources/politica-de-pago-vortex3d.md`. Envío gratis desde ₡10,000.

## 3. Catálogo de modelos

### 3.1 Contexto
Pablo tiene muchos modelos comprados de varias fuentes. Muchos **no se pueden comercializar** (licencia personal). El catálogo debe registrar eso para vender solo lo permitido.

### 3.2 Organización
- Carpetas por categoría, y un documento por categoría con la lista de sus modelos.
- Carpeta de trabajo de la app: `Vortex 3D/apps/webapp/sources/`.
- Cada categoría tiene un código numérico de 2 dígitos.

### 3.3 Código del modelo
- Formato: **`vtx-##-###`**
  - `##` = código de categoría (01, 02, ...).
  - `###` = consecutivo del modelo dentro de la categoría (001, 002, ...).
- Se genera automáticamente y **nunca cambia ni se reutiliza**, aunque el modelo se borre.
- Ejemplo: `vtx-03-014` = categoría 03, modelo número 14.

### 3.4 Datos de cada modelo
| Campo | Descripción |
|---|---|
| Código | `vtx-##-###`, autogenerado |
| Nombre | Nombre del modelo |
| Descripción | Texto corto |
| Categoría | Con su código `##` |
| ¿Se puede comercializar? | Sí / No / Por verificar |
| Source | De dónde viene (tienda o paquete) y ruta del archivo en la Mac |
| Imágenes | Al menos una por modelo |
| Destacado | Sí / No: si sale en los banners de la página principal |

### 3.5 Imágenes
- Al menos una imagen por modelo.
- Cada imagen lleva **el código `vtx` impreso** para que el cliente pida el modelo exacto.
- Se conserva la imagen original sin código y se genera la versión con código (tamaños web en WebP).

### 3.6 Búsqueda y filtros
- Buscar por código, nombre y descripción.
- Filtrar por categoría, por source y por si se puede comercializar.
- El público solo ve los modelos marcados como comercializables; los demás quedan en el documento interno.

### 3.7 Documento por categoría
Un archivo por categoría (por ejemplo `01-animales.md`) con una tabla: código, nombre, descripción, comercializable, source e imagen. Sirve de respaldo legible y de fuente para cargar la base de datos.

## 4. Licencias de las herramientas (revisado 10 dic 2026)

Regla: solo herramientas de código abierto con licencia permisiva (MIT, BSD, ISC, Apache, licencia de PostgreSQL), gratis también para uso comercial.

| Herramienta | Licencia | ¿Uso comercial gratis? |
|---|---|---|
| Go (lenguaje y librería estándar) | BSD | Sí |
| chi (router) | MIT | Sí |
| coder/websocket | ISC | Sí |
| pgx y sqlc | MIT | Sí |
| goose (migraciones) | MIT | Sí |
| PostgreSQL | Licencia PostgreSQL (tipo MIT) | Sí |
| golang.org/x/image, disintegration/imaging | BSD / MIT | Sí |
| WebP (codificación) | BSD | Sí |
| Next.js y React | MIT | Sí |
| Tailwind CSS | MIT | Sí |
| shadcn/ui | MIT | Sí |
| Motion (Framer Motion) | MIT | Sí |
| Lucide (íconos) | ISC | Sí |
| Fuentes de Google Fonts | OFL | Sí |
| SvelteKit y Astro (alternativas) | MIT | Sí |

**Cuidados:**
- Si se usa libvips para imágenes, tiene licencia LGPL: es válida para uso comercial usándola como programa o librería aparte, sin modificarla.
- El hosting no es una licencia de código, pero el plan gratis de algunos servicios (por ejemplo Vercel Hobby) **no permite uso comercial**. Para vender hay que usar un plan de pago o un servidor propio (VPS), que además corre bien Go y PostgreSQL.
- Las imágenes y las fuentes que no sean de código abierto no se usan; las fotos de los modelos son de Vortex 3D o de fuentes cuya licencia lo permita.
- Antes de publicar se corre un chequeo automático de licencias de todas las dependencias (`go-licenses` para Go y `license-checker` para el front end) para confirmar que ninguna tenga una licencia restrictiva (GPL/AGPL o de pago).
- Esto es una revisión técnica, no asesoría legal.

## 5. Hosting, dominio y Docker (decisión pendiente)

**Se decide cuando la app esté lista.** Precios de las páginas oficiales al 10 dic 2026, sin impuestos. Necesita mínimo 2 GB de RAM (Go + PostgreSQL + front end).

| Hosting | Plan | Precio/mes |
|---|---|---|
| Hetzner (Ashburn o Hillsboro, EE. UU.) | Regular Performance | desde €5.49 (confirmar RAM al contratar) |
| Vultr | 1 vCPU / 2 GB / 55 GB | $10 (1 GB = $5) |
| DigitalOcean | 1 vCPU / 2 GB / 50 GB | $12 |
| Contabo | 4 vCPU / 8 GB / 100 GB | €5.76 (contrato de 24 meses; red más lenta) |

Recomendación actual: Hetzner Ashburn.

| Dominio | Precio/año |
|---|---|
| vortex3d.com en Cloudflare | $11.17 (igual la renovación) |
| vortex3d.com en Porkbun | $11.81 |
| vortex3d.com en Namecheap | $12.28 (renovación $20.18) |
| vortex3d.cr (OVH) | ~$127 el primer año, ~$139 la renovación |

Pendiente verificar que vortex3d.com esté libre.

**Imágenes Docker (gratis):** back end `golang:1.x-alpine` (build) y `gcr.io/distroless/static` (ejecución); front end `node:lts-alpine` en modo standalone; base de datos `postgres:17-alpine` con volumen; proxy con HTTPS automático `caddy:2-alpine`. Todo con un `docker compose`.

## 6. Siguientes pasos
1. Aprobar este documento.
2. Leer todos los sources de modelos en la Mac y generar `Vortex 3D/apps/webapp/sources/` con las carpetas por categoría, los documentos y las imágenes con código.
3. Después, el esquema de la base de datos y el esqueleto del back end y del front end.

## 7. Pendientes por decidir
- Lista de categorías y su código `##`.
- Cómo se determina si un modelo es comercializable (revisar la licencia de cada source).
- Dominio y lugar donde se publica la página.

## 2.5 AI chat agent (added 2026-12-24)
Phase 1 (read-only) is specified and documented in `docs/chat-agent.md`: vector database for business documents (pgvector, `kb_chunks`), tools for models, categories, quotes and policies, limits and safety rules. Pablo's phase 2 (create the order after the customer pays by SINPE and uploads the receipt, status `payment_review`, email and WhatsApp on the order) is described there and still needs his go-ahead before it is built. Payment stays SINPE Movil only; the chat never mentions cards or gateways.
