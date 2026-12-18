# PostgreSQL 17 with the schema in db/init (applied only when the data volume is empty).
FROM postgres:17-alpine
COPY init/ /docker-entrypoint-initdb.d/
