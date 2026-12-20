# Build context: the apps/syncer folder (see docker-compose.yml).
FROM golang:1.26-alpine AS build
WORKDIR /src/api
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
# Pure Go (no CGO). WebP encoding runs through a WASM runtime; the "nodynamic" tag stops the webp library
# from linking libc dynamically, so the binary is fully static and the image needs no libvips.
RUN CGO_ENABLED=0 go build -tags nodynamic -trimpath -ldflags="-s -w" -o /out/api .
# The storage folder must exist and belong to the nonroot user so a fresh named volume inherits it.
RUN mkdir -p /storage

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
COPY --from=build --chown=65532:65532 /storage /app/storage
ENV PORT=8080 STORAGE_DIR=/app/storage
EXPOSE 8080
ENTRYPOINT ["/api"]
