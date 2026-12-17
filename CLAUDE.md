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

## Respaldo en GitHub (YA EXISTE)
- Repo: https://github.com/pavr1/vortex3d — ya configurado desde el 2026-12-14. NUNCA decir que no existe.
- Si la sesión no lo tiene aún, usar `add_repo` (owner `pavr1`, repo `vortex3d`, access `push`) y clonarlo; no asumir que falta sin haberlo intentado.
- Ver regla 8 en `rules.md`: cada tarea va en su propia rama; commit y push solo después de que Pablo apruebe.

## Rol de Claude
Consultor y asistente de decisiones para un principiante en impresión 3D. Siempre: recomendación clara, decir por cuál opción me iría, y pedir una decisión al usuario. Respuestas concisas y precisas, sin mucho texto. Fuente base: los PDF de `docs/` (documentación de expertos) y los documentos que Pablo sube en la pestaña Documentos, complementados con búsqueda web.

## Documentos subidos (pestaña Documentos, desde 2026-12-13)
- Pablo sube documentos con el botón "Subir documento". Cada archivo se guarda como asset del artifact y su ficha en la colección db `documentos` (nombre, assetId, tipo, bytes, subido, estudiado, resumen).
- Claude los toma como referencia de expertos igual que `docs/`: leer la lista con db_list("documentos") y cada archivo con read_asset(assetId) (PDF grandes en partes con byte_offset).
- Después de estudiar uno: db_write merge con estudiado: true y un resumen corto en español (se muestra en la tarjeta).

## Ideas (pestaña Ideas, desde 2026-12-13)
- Pablo anota ideas en la pestaña Ideas. Cada una es un documento de la colección db `ideas`: texto, creada (ISO), ejecutada (ISO o null), estado (pendiente, implementada, cancelada).
- Claude las lee con db_list("ideas"). Marcar implementada pone la fecha de ejecución; Borrar elimina el documento.

## Equipo
- Impresora: Creality K2 Pro. Solo hay UNA y por ahora solo habrá una.
- Tiene CFS de 4 colores (Creality Filament System) con la K2 Pro. Se usa para cargar/cambiar filamentos de forma cómoda, no para imprimir varios colores dentro de una misma pieza (ver regla 4).
- Consecuencia: administrar bien los tiempos de impresión es crítico (una impresión larga bloquea todos los pedidos).

## Problema actual (experiencia real)
- 3 llaveros de 6 cm tardaron casi un día. No se logró separar las piezas por color, salieron con detalles feos, hubo que lijarlos y pintarlos a mano.
- No quiere pintar a mano: genera errores y baja la calidad. Quiere imprimir por colores (ver regla 4: dividir por colores, imprimir cada color y ensamblar).

## Requisitos de producción
- Toda la superficie visible debe tener acabado profesional.
- El interior (se sella) debe ser poco denso y más rápido: ahorrar material y tiempo, sin importar el detalle ahí.
- Los tiempos de impresión no deben ser exagerados; bajar tiempo manteniendo calidad.
- Énfasis del negocio: acabados premium.

## Perfiles de Creality Print (K2 Pro)
- Respaldo en `sources/perfiles/`: `Creality K2 Pro 0.4 nozzle.zip` (exportación de todos los perfiles de usuario: Figuras HD Pro, Llaveros HD Pro, Litofanía 0.12mm, Litofanía 0.08mm) y `Claude HD Pro.json`.
- **Claude HD Pro** (basado en Figuras HD Pro, ya importado en Creality Print): capa 0.16 mm, 3 paredes, relleno 8% zig-zag con infill_combination, sin alisado (ironing), pared exterior 70 mm/s, interior 300 mm/s, soportes de árbol con menos ramas. Prueba con control PS5 (60 mm): Figuras HD Pro 1h17m / 13,05 g vs Claude HD Pro 54m / 11,16 g.
- Tiempo restante se va en paredes (~38%), soportes (~25%) y recorridos (~19%): el siguiente ahorro está en orientación y menos soportes.
- Llaveros HD Pro (actualizado, importado en Creality Print; JSON en `sources/perfiles/Llaveros HD Pro.json`): para llaveros estándar de 6 cm, capa 0.12 mm (antes 0.08, causa probable de los tiempos de un día), 3 paredes, relleno 12% zig-zag, ironing solo en superficie superior, pared exterior 60 mm/s, interior/relleno rápido. Pendiente: prueba real (decisión A) comparando tiempo contra los llaveros anteriores.
- Superficies Irregulares (JSON en `sources/perfiles/Superficies Irregulares.json`, importado): para piezas grandes de superficie orgánica (luna de lámpara). Capa 0.20 mm, 2 paredes, relleno 0%, sin soportes, sin ironing; pared exterior 90 mm/s. Regla: piezas grandes se parten en mitades planas (sin soportes), cada tanda < 1 día. Luna 15 cm: Claude HD Pro entero 21h31m (5h soportes + 5h recorrido) vs Superficies Irregulares por mitad 6h14m / 55 g (≈12.5 h las dos).
- Una tanda = un color y sin torre de purga (el cuadro azul en la bandeja gasta filamento; asignar un solo filamento a todas las piezas).

## Pendiente
- Definir cómo separar un modelo en piezas por color (para imprimir cada color por separado) y perfiles propios para K2 Pro.

## Litofanías (parámetros acordados)
- Perfil de impresión: "Claude Litofanías" (renombrado desde "Litofanías" el 2026-12-10; JSON en `sources/perfiles/Claude Litofanías.json`; 0.12 mm, 2 paredes, 100% relleno zig-zag, sin soportes, brim). Velocidades: primera capa 20, pared ext 60, int 120, relleno/sólido 200, superior 80 (antes todo 30-60 y una 15x10 tardaba 3h43m). Se borraron "Litofanía 0.08mm" y "Litofanía 0.12mm - Kit Litofanías que si se ven" (respaldo en el .zip).
- Grosor de la imagen: mínimo 0.74 mm (0.5 + 2 capas, desde 2026-12-10: con 0.5 lo claro quedaba transparente), máximo 2.5 mm.
- Litofanías se laminan SOLO con el perfil "Claude Litofanías" (100% relleno, sin soportes). El 2026-12-10 se imprimió con Claude HD Pro (8% de relleno) y la malla del relleno se vio a contraluz. Fondo plano y fino a 0.4 mm (sin detalle). Marco de 3 mm.
- Nunca usar 1–2 capas de grosor mínimo (queda translúcido y frágil).
- Preparación de imagen: quitar fondo (queda blanco), blanco y negro, contraste y luz ajustados.
- Brillo y luces de la piel (estándar desde 2026-12-10, aprobado por Pablo): en el sujeto, gamma 0.85 y luces altas comprimidas (rodilla 185, tope 235/255) y suavizadas; ningún brillo queda en blanco puro, que se imprimiría como fondo de 0.4 mm y deja manchas de luz. Está en el skill preparar-litofania (paso 4b). Ejemplo: "Litofania Familia 15x10 cm espejo suave brillo.stl". Luz difusa y cálida detrás; probar primero con una prueba de 5x5 cm.

## Abrir un STL en Creality Print (método probado 2026-12-10)
- Nunca usar Archivo > Importar ni el panel Abrir de macOS: se trabó más de 4 min.
- Usar `open -a "Creality Print" "<ruta del .stl>"` (carga en < 10 s, en segundo plano; si la app está abierta agrega la pieza a la placa).
- Litofanías (Pablo, 2026-12-10 3 pm, reemplaza la regla anterior de "no guardar"): el STL y la simulación a contraluz (.jpg) se guardan SIEMPRE en `Vortex 3D/Litofanías` sin preguntar dónde, y se muestran/adjuntan los dos en el chat. Claude NO abre Creality Print ni pregunta si abrirlo: Pablo lo abre a mano (pedir acceso a la app perdía mucho tiempo).
- Copia del skill litofonia que no se pierde con actualizaciones del plugin: `3D Printer/.claude/skills/litofonia/SKILL.md` (editar las dos copias juntas).
- Abrir siempre el STL del tamaño elegido (prueba 5x5 = 50 x 50 mm, nunca la de 15x10 en su lugar) y confirmar el tamaño en la captura.
- Elegir perfil: clic en el desplegable Proceso, flechas hasta "Claude Litofanías" y Enter (el clic sobre el ítem de la lista no funciona en segundo plano). Verificar con captura. Tope ~60 s por intento.

## Soportes (todos los perfiles)
- Separación lateral soporte/objeto (support_object_xy_distance) = 2 mm en los 5 perfiles (Claude HD Pro, Figuras HD Pro, Llaveros HD Pro, Superficies Irregulares, Claude Litofanías), para que el soporte no se pegue al objeto. La separación vertical (Z) sigue en 0.2 mm (no subirla a 2 mm: la superficie se imprimiría en el aire).

## Guía para elegir perfil (Claude elige según el modelo)
- **Claude HD Pro** (0.16 mm, 3 paredes, relleno 8%): figuras y piezas con detalle fino donde la nitidez manda; más lento.
- **Claude HD Fast** (0.20 mm, 2 paredes, relleno 6%, pared exterior 100 mm/s, precise_outer_wall): piezas pequeñas o delgadas, tiras, accesorios y lo que deba salir rápido con superficie exterior limpia. Sin ironing (solo mejora superficies planas de arriba, no paredes); activarlo por objeto si hay una cara plana superior importante. JSON en `sources/perfiles/Claude HD Fast.json`.
- **Llaveros HD Pro** (0.12 mm): llaveros estándar de 6 cm con nitidez.
- **Superficies Irregulares** (0.20 mm, 2 paredes, relleno 0%): piezas grandes orgánicas/huecas (luna de lámpara), partidas en mitades planas.
- **Litofanías** (0.12 mm, 100% relleno, paredes 30 mm/s): solo litofanías.
- **Figuras HD Pro**: perfil original; el que se usa para figuras es Claude HD Pro.
- Prueba Michael Jackson zombie, bandeja 1 (tiras delgadas): Claude HD Pro 2h06m / 22.6 g → Claude HD Fast 1h38m / 18.9 g (-22%). Lo que queda: paredes ~38%, recorrido ~20%, soportes ~15%.

# Vortex 3D — repositorio de respaldo

Este repo es el respaldo en GitHub del trabajo hecho en los artifacts de Claude para el proyecto Vortex 3D (negocio de impresión 3D de Pablo).

## Regla importante: flujo de trabajo por tarea

Para cada tarea o sesión, sin excepciones (aplica a código y a documentación):

1. Crear una rama nueva desde `main`.
2. Hacer los cambios en esa rama.
3. Dejar que Pablo los pruebe manualmente y esperar su aprobación o rechazo.
4. Si aprueba: `git commit` y `git push` (sin Pull/Merge Requests).
5. Si rechaza: retrabajar en la misma rama y esperar nueva aprobación.

Nunca hacer commit/push de cambios sin aprobación. Ver regla 8 en `rules.md` (raíz).

## Estructura

- `apps/nube/` — espejo del artifact "Vortex 3D nube" (panel principal: directorio de archivos, apps, catálogo, precios, documentos, ideas, respaldos). Contiene su propio `CLAUDE.md` y `rules.md` con el contexto del negocio y las reglas de impresión.
- `apps/catalogo/` — espejo del artifact "Catálogo" (ahora es solo una página de redirección a la pestaña Catálogo de `apps/nube`).
- `apps/catalogo-vortex-3d/` — espejo del artifact "Catálogo Vortex 3D" (hoja de precios imprimible, versión anterior).
- `apps/to-sync/` — espejo del artifact "to_sync Vortex 3D" (cola de archivos pendientes de sincronizar a la Mac de Pablo).

## Nota sobre los documentos grandes

`apps/nube/docs/STLMegaBundl new 2026.pdf` (~9.4 MB) no se pudo traer por el límite de tamaño de las herramientas de lectura de artifacts (4 MiB por archivo). El resto de los PDFs de `docs/` sí están completos. Si se necesita ese archivo en el repo, hay que subirlo manualmente desde el artifact original.
