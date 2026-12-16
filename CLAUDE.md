# Vortex 3D — repositorio de respaldo

Este repo es el respaldo en GitHub del trabajo hecho en los artifacts de Claude para el proyecto Vortex 3D (negocio de impresión 3D de Pablo).

## Regla importante: flujo de trabajo por tarea

Para cada tarea o sesión, sin excepciones (aplica a código y a documentación):

1. Crear una rama nueva desde `main`.
2. Hacer los cambios en esa rama.
3. Dejar que Pablo los pruebe manualmente y esperar su aprobación o rechazo.
4. Si aprueba: `git commit` y `git push` (sin Pull/Merge Requests).
5. Si rechaza: retrabajar en la misma rama y esperar nueva aprobación.

Nunca hacer commit/push de cambios sin aprobación. Ver regla 8 en `apps/nube/rules.md`.

## Estructura

- `apps/nube/` — espejo del artifact "Vortex 3D nube" (panel principal: directorio de archivos, apps, catálogo, precios, documentos, ideas, respaldos). Contiene su propio `CLAUDE.md` y `rules.md` con el contexto del negocio y las reglas de impresión.
- `apps/catalogo/` — espejo del artifact "Catálogo" (ahora es solo una página de redirección a la pestaña Catálogo de `apps/nube`).
- `apps/catalogo-vortex-3d/` — espejo del artifact "Catálogo Vortex 3D" (hoja de precios imprimible, versión anterior).
- `apps/to-sync/` — espejo del artifact "to_sync Vortex 3D" (cola de archivos pendientes de sincronizar a la Mac de Pablo).

## Nota sobre los documentos grandes

`apps/nube/docs/STLMegaBundl new 2026.pdf` (~9.4 MB) no se pudo traer por el límite de tamaño de las herramientas de lectura de artifacts (4 MiB por archivo). El resto de los PDFs de `docs/` sí están completos. Si se necesita ese archivo en el repo, hay que subirlo manualmente desde el artifact original.
