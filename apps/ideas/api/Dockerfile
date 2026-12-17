# Contexto de build: la carpeta ideas/ (necesita ../be). Ver docker-compose.yml.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY be/ be/
COPY api/ api/
WORKDIR /src/api
RUN go mod download && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/api"]
