#!/usr/bin/env bash
# Deploy AFMS produksi (pembuatan pertama ATAU membangun ulang semua layanan dari keadaan saat ini).
# Jalankan dari akar repo di VPS:  ./deploy/deploy.sh
#
# TIDAK menjalankan `git pull` — skrip ini hanya membangun & menyalakan compose dari berkas yang SUDAH ADA
# di direktori ini. Untuk menarik rilis terbaru dari git lalu deploy, pakai ./deploy/redeploy.sh.
#
# Profil reverse proxy: PROFILE=caddy (bawaan) atau PROFILE=tunnel (Cloudflare Tunnel, lihat DEPLOY-VPS.md §Tunnel).
set -euo pipefail

cd "$(dirname "$0")/.."
ENV_FILE="${ENV_FILE:-.env.prod}"
PROFILE="${PROFILE:-caddy}"
COMPOSE=(docker compose -f docker-compose.prod.yml --env-file "$ENV_FILE")

[ -f "$ENV_FILE" ] || { echo "Berkas $ENV_FILE tidak ada. Salin dari .env.prod.example dan isi dulu (lihat DEPLOY-VPS.md §1)." >&2; exit 1; }

echo "[$(date -Is)] memeriksa konfigurasi compose…"
"${COMPOSE[@]}" --profile "$PROFILE" config >/dev/null

echo "[$(date -Is)] membangun & menyalakan layanan (profil: $PROFILE)…"
"${COMPOSE[@]}" --profile "$PROFILE" up -d --build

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

"${COMPOSE[@]}" ps
cat <<'EOF'

Selesai. Langkah selanjutnya (sekali saja, bila ini pemasangan pertama):
  docker compose -f docker-compose.prod.yml --env-file .env.prod --profile tools run --rm bootstrap
Lihat DEPLOY-VPS.md §3 untuk akun admin pertama dan §4 untuk uji asap lengkap.
EOF
