# Kompilasi esbuild dengan toolchain yang sudah menerima patch keamanan.
FROM golang:1.26.12-alpine AS esbuild-build
ARG ESBUILD_VERSION=0.25.12
RUN CGO_ENABLED=0 GOFLAGS=-trimpath go install github.com/evanw/esbuild/cmd/esbuild@v${ESBUILD_VERSION}

# Menyiapkan dependency Vue/Vite lalu menjalankan server development di container.
FROM node:22-alpine AS source
# Ambil patch keamanan paket Alpine pada image dasar.
# hadolint ignore=DL3017
RUN apk upgrade --no-cache

WORKDIR /app

COPY package*.json ./
RUN npm ci
ARG ESBUILD_VERSION=0.25.12
RUN test "$(node -p 'require("esbuild/package.json").version')" = "${ESBUILD_VERSION}"
COPY --from=esbuild-build /go/bin/esbuild /usr/local/bin/esbuild-patched
RUN find node_modules/@esbuild -type f -name esbuild -exec cp /usr/local/bin/esbuild-patched {} \; \
    && cp /usr/local/bin/esbuild-patched node_modules/esbuild/bin/esbuild \
    && rm /usr/local/bin/esbuild-patched

COPY . .

# Runtime memakai CLI Vite langsung. npm hanya diperlukan saat build.
FROM source AS runtime
RUN rm -rf /usr/local/lib/node_modules/npm \
    && rm -f /usr/local/bin/npm /usr/local/bin/npx

# K3s menyajikan aset yang dibangun sekali dan disalin ke kedua node.
FROM runtime AS k3s
RUN node node_modules/vite/bin/vite.js build \
    && mkdir -p node_modules/.vite-temp \
    && chown node:node node_modules/.vite-temp
USER node
EXPOSE 5173
CMD ["node", "node_modules/vite/bin/vite.js", "preview", "--host", "0.0.0.0", "--port", "5173", "--strictPort"]

# Build standar untuk Docker Compose tetap mendukung hot reload.
FROM runtime AS development
EXPOSE 5173
CMD ["node", "node_modules/vite/bin/vite.js", "--host", "0.0.0.0"]
