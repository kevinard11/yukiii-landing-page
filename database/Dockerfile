FROM postgres:18-alpine AS runtime

# Backends dan migrasi dirilis dari commit yang sama agar schema cocok.
WORKDIR /docker-bootstrap
COPY [0-9][0-9][0-9]_*.sql schema_scripts.sql ensure-db.sh ./
ENTRYPOINT ["sh", "/docker-bootstrap/ensure-db.sh"]
