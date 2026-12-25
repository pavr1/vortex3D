# Contexto de build: la carpeta seller/ (necesita ../be). Ver docker-compose.yml.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY be/ be/
COPY api/ api/
WORKDIR /src/api
RUN go mod download && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api .

RUN mkdir -p /cachedir

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build --chown=65532:65532 /cachedir /cache
COPY --from=build /out/api /api
COPY db/seed/catalog.json /seed/catalog.json
COPY kb/ /kb/
ENV PORT=8080 SEED_FILE=/seed/catalog.json KB_DIR=/kb MEDIA_DIR=/cache
EXPOSE 8080
ENTRYPOINT ["/api"]
