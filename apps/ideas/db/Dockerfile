# PostgreSQL 17 con el esquema de db/init (se aplica solo cuando el volumen de datos está vacío).
FROM postgres:17-alpine
COPY init/ /docker-entrypoint-initdb.d/
