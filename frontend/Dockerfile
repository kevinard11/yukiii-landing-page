# Menyiapkan dependency Vue/Vite lalu menjalankan server development di container.
FROM node:22-alpine AS source

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .

# K3s menyajikan aset yang dibangun sekali dan disalin ke kedua node.
FROM source AS k3s
RUN npm run build
EXPOSE 5173
CMD ["npm", "run", "preview", "--", "--port", "5173", "--strictPort"]

# Build standar untuk Docker Compose tetap mendukung hot reload.
FROM source AS development
EXPOSE 5173
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
