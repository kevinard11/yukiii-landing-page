# Siapkan dependency bersama untuk Compose dan build image K3s.
FROM golang:1.26.12-alpine AS source
# Ambil patch keamanan paket Alpine pada image dasar.
# hadolint ignore=DL3017
RUN apk upgrade --no-cache

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Kompilasi untuk K3s saat Docker membangun image, sebelum pod mulai.
FROM source AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/kevinside .

# Image Alpine ringan membawa binary serta CA sistem untuk koneksi TLS.
FROM alpine:3.23 AS k3s
# Ambil patch keamanan dari repositori Alpine 3.23 yang sama.
# hadolint ignore=DL3017
RUN apk upgrade --no-cache
WORKDIR /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/local/bin/kevinside /usr/local/bin/kevinside
USER 10001:10001
EXPOSE 8080
CMD ["/usr/local/bin/kevinside"]

# Compose tetap menjalankan source yang dipasang dari laptop.
FROM source AS development
EXPOSE 8080
CMD ["go", "run", "."]
