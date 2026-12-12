# Siapkan dependency bersama untuk Compose dan build image K3s.
FROM golang:1.26-alpine AS source

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Kompilasi untuk K3s saat Docker membangun image, sebelum pod mulai.
FROM source AS build
RUN CGO_ENABLED=0 go build -trimpath -o /usr/local/bin/kevinside .

# Image Alpine ringan membawa binary serta CA sistem untuk koneksi TLS.
FROM alpine:3.23 AS k3s
WORKDIR /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/local/bin/kevinside /usr/local/bin/kevinside
EXPOSE 8080
CMD ["/usr/local/bin/kevinside"]

# Compose tetap menjalankan source yang dipasang dari laptop.
FROM source AS development
EXPOSE 8080
CMD ["go", "run", "."]
