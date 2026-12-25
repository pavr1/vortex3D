@rules.md

# MANDATORY: one branch per task or session

`rules.md` is the main rules file (read it first). Rule 8 there applies to EVERY task or session, with no exceptions, for code and documentation alike:

1. Create a new branch from `main` before touching any file.
2. Make the changes on that branch.
3. Let Pablo test them manually and wait for his approval or rejection.
4. If approved: `git commit` and `git push` (no Pull/Merge Requests).
5. If rejected: rework on the same branch and wait for a new approval.

Never commit or push a change Pablo has not approved.

# Vortex 3D - Contexto del proyecto

Negocio de impresión 3D de Pablo (Costa Rica). Este repo (https://github.com/pavr1/vortex3D) es el respaldo en GitHub del trabajo hecho en los artifacts de Claude. Nunca decir que no existe; si la sesión no lo tiene, usar `add_repo` (owner `pavr1`, repo `vortex3d`, access `push`) y clonarlo. El flujo de trabajo para todo cambio (rama, prueba manual, aprobación, commit y push) está en la regla 8 de `rules.md`.

## Estructura del repo
- `apps/index.html` — panel principal "Vortex 3D nube" y entrada del artifact (pestañas Directorio, Apps, Catálogo, Documentos, Ideas, Precios, Respaldos). Dentro de `apps/` también viven lo que el panel lee: `manifest.json` e imágenes `Vortex3D-*.jpg`. Sus links a las apps son `merger/index.html` y `seller/index.html`.
- Raíz (no son apps, por eso están fuera de `apps/`; el panel los lee con `../`): `Logo/`, `docs/` (PDF de expertos), `sources/` (`catalogo.json`, `perfiles/`, `repo-tree.json`), `portal/` (contenedor que sirve `apps/index.html`, el link principal; no es una app), `respaldos/`, `shared/` (encabezado compartido), `Litofanías/` (kit y generador), `STLs/`, `CLAUDE.md`, `rules.md`.
- `tools/generar_manifest.py` regenera `apps/manifest.json` (rutas desde la raíz del repo, solo archivos versionados). Lo corre solo el workflow `.github/workflows/actualizar-manifest.yml` (diario 11:17 UTC, a mano desde Actions, y en cada push a `main`) y sube el cambio a `main` si hay diferencias. Local: `python tools/generar_manifest.py`.
- `apps/merger/` — Vortex Merger (genera el panel de litofanía y separa por color).
- `apps/seller/` — Vortex Seller, tienda para clientes (Go + frontend + Postgres, con Docker).
- `apps/webapp/` — documentación de requisitos de la web app.
- Nota: `docs/STLMegaBundl new 2026.pdf` (~9.4 MB) no está en el repo (superaba el límite de lectura de artifacts); si se necesita, subirlo a mano desde el artifact original.

## Rol de Claude
Consultor y asistente de decisiones para un principiante en impresión 3D. Siempre: recomendación clara, decir por cuál opción me iría y pedir una decisión al usuario. Respuestas concisas y precisas. Fuente base: los PDF de `docs/` y los documentos que Pablo sube en la pestaña Documentos, complementados con búsqueda web.

## Artifacts de la nube
- **Documentos** (desde 2026-12-13): Pablo sube archivos con "Subir documento"; cada uno es un asset más su ficha en la colección db `documentos` (nombre, assetId, tipo, bytes, subido, estudiado, resumen). Claude los usa como referencia igual que `docs/`: `db_list("documentos")` y `read_asset(assetId)` (PDF grandes por partes con `byte_offset`). Tras estudiar uno: `db_write` merge con `estudiado: true` y un resumen corto en español.
- **Ideas** (desde 2026-12-13): colección db `ideas` con texto, creada (ISO), ejecutada (ISO o null) y estado (pendiente, implementada, cancelada). Leer con `db_list("ideas")`; marcar implementada fija la fecha; Borrar elimina el documento.

## Equipo y contexto de producción
- Una sola impresora: Creality K2 Pro (y por ahora solo habrá una), con CFS de 4 colores. El CFS sirve para cargar/cambiar filamentos con comodidad, no para imprimir varios colores en una pieza (regla 4). Una impresión larga bloquea todos los pedidos: administrar tiempos es crítico.
- Problema real: 3 llaveros de 6 cm tardaron casi un día, no se separaron por color, salieron con detalles feos y hubo que lijarlos y pintarlos. No quiere pintar a mano: quiere imprimir por colores y ensamblar. Pendiente: definir cómo separar un modelo en piezas por color y perfiles propios para K2 Pro.
- Requisitos: superficie visible con acabado profesional (énfasis del negocio: acabados premium); interior sellado, poco denso y rápido (ahorrar material y tiempo); tiempos de impresión razonables sin perder calidad.

## Perfiles de Creality Print (K2 Pro)
Respaldo en `sources/perfiles/` (JSON por perfil) y `respaldos/perfiles-costuras-2026-12-12/`. Claude elige el perfil según el modelo:
- **Claude HD Pro** (0.16 mm, 3 paredes, relleno 8% zig-zag con infill_combination, sin ironing, pared ext 70 mm/s, interior 300 mm/s, soportes de árbol con menos ramas): figuras y piezas de detalle fino. Prueba control PS5 (60 mm): Figuras HD Pro 1h17m / 13,05 g vs Claude HD Pro 54m / 11,16 g.
- **Claude HD Fast** (0.20 mm, 2 paredes, relleno 6%, pared ext 100 mm/s, precise_outer_wall): piezas pequeñas o delgadas, tiras y accesorios rápidos con superficie limpia. Sin ironing (solo mejora caras planas superiores; activarlo por objeto si hay una importante). Prueba Michael Jackson zombie, bandeja 1: Claude HD Pro 2h06m / 22,6 g → HD Fast 1h38m / 18,9 g (-22%).
- **Llaveros HD Pro** (0.12 mm, 3 paredes, relleno 12% zig-zag, ironing solo en la superficie superior, pared ext 60 mm/s): llaveros estándar de 6 cm. Antes 0.08 mm, causa probable de los tiempos de un día. Pendiente: prueba real comparando tiempo contra los llaveros anteriores.
- **Superficies Irregulares** (0.20 mm, 2 paredes, relleno 0%, sin soportes ni ironing, pared ext 90 mm/s): piezas grandes orgánicas/huecas (luna de lámpara), partidas en mitades planas, cada tanda < 1 día. Luna 15 cm: Claude HD Pro entera 21h31m vs Superficies Irregulares por mitad 6h14m / 55 g (≈12,5 h las dos).
- **Claude Litofanías**: solo litofanías (ver sección siguiente).
- **Figuras HD Pro**: perfil original; para figuras se usa Claude HD Pro.
- Tiempo restante tras optimizar: paredes ~38%, recorridos ~20%, soportes ~15-25%; el siguiente ahorro está en orientación y menos soportes.
- Una tanda = un color y sin torre de purga (el cuadro azul gasta filamento; asignar un solo filamento a todas las piezas).
- Soportes: separación lateral (support_object_xy_distance) = 2 mm en los perfiles principales; la vertical (Z) sigue en 0,2 mm (no subirla: la superficie se imprimiría en el aire).

## Litofanías (parámetros acordados)
- Perfil **Claude Litofanías** (0.12 mm, 2 paredes, 100% relleno zig-zag, sin soportes, brim; renombrado desde "Litofanías" el 2026-12-10). Velocidades: primera capa 20, pared ext 60, int 120, relleno/sólido 200, superior 80 (antes todo a 30-60 y una 15x10 tardaba 3h43m). Siempre con este perfil: con Claude HD Pro (8% de relleno) la malla se vio a contraluz el 2026-12-10.
- Grosor de la imagen: mínimo 0,74 mm (0,5 + 2 capas; con 0,5 lo claro quedaba transparente), máximo 2,5 mm. Nunca 1-2 capas (queda translúcido y frágil). Fondo plano y fino a 0,4 mm (sin detalle). Marco de 3 mm.
- Imagen: quitar fondo (queda blanco), blanco y negro, contraste y luz ajustados. Brillo de la piel (estándar aprobado 2026-12-10): gamma 0,85, luces altas comprimidas (rodilla 185, tope 235/255) y suavizadas; ningún brillo en blanco puro (se imprimiría como fondo de 0,4 mm y deja manchas de luz). Está en el skill preparar-litofania (paso 4b). Ejemplo: "Litofania Familia 15x10 cm espejo suave brillo.stl". Luz difusa y cálida detrás; probar primero con una prueba de 5x5 cm.
- Guardado y entrega: ver regla 6 de `rules.md`.

## STL modifications
Recipes Claude applies directly to any STL Pablo provides are in `sources/stl-config.md` (recipe 1: planet lamp cut, no extra material at the seam, script `tools/sphere_cut.py`). Read it before touching an STL; no result files are saved by default.

## Abrir un STL en Creality Print (método probado 2026-12-10)
- Nunca usar Archivo > Importar ni el panel Abrir de macOS (se trabó más de 4 min). Usar `open -a "Creality Print" "<ruta del .stl>"` (carga en < 10 s; si la app está abierta, agrega la pieza a la placa). Para litofanías Claude no lo abre: lo abre Pablo (regla 6).
- Abrir siempre el STL del tamaño elegido (prueba 5x5 = 50 x 50 mm, nunca la de 15x10 en su lugar) y confirmar el tamaño en la captura.
- Elegir perfil: clic en el desplegable Proceso, flechas hasta el perfil y Enter (el clic sobre el ítem no funciona en segundo plano). Verificar con captura. Tope ~60 s por intento.
- El skill litofonia tiene copia en `3D Printer/.claude/skills/litofonia/SKILL.md` que no se pierde con actualizaciones del plugin (editar las dos copias juntas).
