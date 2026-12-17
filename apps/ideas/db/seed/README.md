# Importar las ideas viejas (una sola vez)

Hasta ahora las ideas viven en la base propia del artifact "Vortex 3D nube" (colección `ideas`).
Para pasarlas a PostgreSQL:

1. Exporta la colección `ideas` de la cuenta que tiene los datos a un arreglo JSON
   (`db_list("ideas")` o una copia de los documentos). Cada idea puede venir así:
   `{"texto": "...", "creada": "2026-12-13T15:04:05.000Z", "ejecutada": null, "estado": "pendiente"}`
   o envuelta como `{"id": "...", "data": { ...lo anterior... }}`.
2. Guárdalo aquí como `ideas-export.json` (está en `.gitignore`: no se sube a GitHub).
3. `docker compose up --build`. Al arrancar, la API importa el archivo **solo si la tabla `idea` está vacía**
   y lo registra en el log (`docker compose logs api`). Si no existe el archivo, no hace nada.

Conversión: `texto`→`text`, `creada`→`created_at`, `ejecutada`→`executed_at`,
`estado`→`status` (`pendiente`→`pending`, `implementada`→`implemented`, `cancelada`→`cancelled`).
Una idea sin estado cuenta como pendiente; una implementada sin fecha de ejecución usa la de creación.
Si alguna fila es inválida, no se importa nada (todo o nada) y la API no arranca hasta corregir el archivo.
