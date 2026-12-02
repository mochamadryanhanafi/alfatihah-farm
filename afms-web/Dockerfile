# Server pengembangan web (Vite). Produksi web = Cloudflare Workers (`bun run deploy`), bukan image ini.
# Runtime tetap Node (wrangler/workerd dirancang untuk Node); Bun dipakai sebagai pemasang paket & penjalan skrip.
FROM node:22-bookworm-slim
WORKDIR /app
# workerd (runtime Workers untuk `vite dev` dengan adapter-cloudflare) menolak start tanpa sertifikat CA sistem.
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && update-ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && test -s /etc/ssl/certs/ca-certificates.crt
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt \
    SSL_CERT_DIR=/etc/ssl/certs
COPY --from=oven/bun:1 /usr/local/bin/bun /usr/local/bin/bun
COPY package.json bun.lock* ./
RUN bun install
COPY . .
EXPOSE 5173
# `bun install` tiap start: volume node_modules (docker-compose.yml) bisa lebih tua dari package.json.
CMD ["sh", "-c", "bun install && exec bun run dev --host 0.0.0.0 --port 5173"]
