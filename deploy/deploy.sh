#!/usr/bin/env bash
# Deploy AFMS produksi (pembuatan pertama ATAU membangun ulang semua layanan dari keadaan saat ini).
# Jalankan dari akar repo di VPS:  ./deploy/deploy.sh
#
# TIDAK menjalankan `git pull` — skrip ini hanya membangun & menyalakan compose dari berkas yang SUDAH ADA
# di direktori ini. Untuk menarik rilis terbaru dari git lalu deploy, pakai ./deploy/redeploy.sh.
#
# Bawaan: menyalakan `api` + `web` saja (diakses langsung lewat http://IP_VPS:${WEB_PORT:-3000}/). `db`/`migrate`
# ikut jalan otomatis (keduanya dependensi `api`). TIDAK memakai Caddy/domain/HTTPS secara bawaan — hindari
# rebutan port 80/443 dengan layanan lain yang mungkin sudah ada di VPS.
#
# Variabel:
#   SERVICES="api web"   layanan yang disalakan eksplisit (bawaan). Tambah proxy: SERVICES="api web caddy"
#                         (perlu API_DOMAIN & port 80/443 bebas) atau SERVICES="api web tunnel" (Cloudflare Tunnel,
#                         perlu CLOUDFLARE_TUNNEL_TOKEN di .env.prod) — lihat DEPLOY-VPS.md §Tunnel.
set -euo pipefail

cd "$(dirname "$0")/.."
ENV_FILE="${ENV_FILE:-.env.prod}"
SERVICES="${SERVICES:-api web}"
COMPOSE=(docker compose -f docker-compose.prod.yml --env-file "$ENV_FILE")

[ -f "$ENV_FILE" ] || { echo "Berkas $ENV_FILE tidak ada. Salin dari .env.prod.example dan isi dulu (lihat DEPLOY-VPS.md §1)." >&2; exit 1; }

echo "[$(date -Is)] memeriksa konfigurasi compose…"
"${COMPOSE[@]}" config >/dev/null

echo "[$(date -Is)] membangun & menyalakan: $SERVICES…"
# shellcheck disable=SC2086 # $SERVICES sengaja dipecah jadi beberapa argumen (daftar nama layanan).
"${COMPOSE[@]}" up -d --build $SERVICES

echo "[$(date -Is)] menunggu API sehat…"
ok=0
for _ in $(seq 1 30); do
	if "${COMPOSE[@]}" exec -T api wget -qO- http://localhost:8080/v1/health >/dev/null 2>&1; then
		ok=1
		break
	fi
	sleep 2
done
if [ "$ok" != 1 ]; then
	echo "API belum sehat setelah 60 detik — periksa: docker compose -f docker-compose.prod.yml --env-file $ENV_FILE logs api" >&2
	exit 1
fi

if [[ " $SERVICES " == *" web "* ]]; then
	# Dicek dari HOST (bukan `docker compose exec web`): image web (node:bookworm-slim) tidak punya wget/curl.
	echo "[$(date -Is)] menunggu web sehat…"
	ok=0
	for _ in $(seq 1 30); do
		if curl -fsS -o /dev/null "http://127.0.0.1:${WEB_PORT:-3000}/" 2>/dev/null \
			|| wget -qO- "http://127.0.0.1:${WEB_PORT:-3000}/" >/dev/null 2>&1; then
			ok=1
			break
		fi
		sleep 2
	done
	if [ "$ok" != 1 ]; then
		echo "Web belum sehat setelah 60 detik — periksa: docker compose -f docker-compose.prod.yml --env-file $ENV_FILE logs web" >&2
		exit 1
	fi
	echo "Web siap: http://127.0.0.1:${WEB_PORT:-3000}/ dari VPS ini. Dari luar: http://IP_VPS:${WEB_PORT:-3000}/ HANYA bila WEB_BIND=0.0.0.0 di $ENV_FILE (bawaan 127.0.0.1 = hanya dari VPS sendiri)."
fi

"${COMPOSE[@]}" ps
cat <<'EOF'

Selesai. Langkah selanjutnya (sekali saja, bila ini pemasangan pertama):
  docker compose -f docker-compose.prod.yml --env-file .env.prod --profile tools run --rm bootstrap
Lihat DEPLOY-VPS.md §3 untuk akun admin pertama dan §4 untuk uji asap lengkap.
EOF
