#!/usr/bin/env bash
# Rilis berikutnya di VPS: tarik kode terbaru dari git, bangun ulang image yang berubah, nyalakan ulang,
# lalu uji sehat. Pengganti langkah manual di DEPLOY-VPS.md §7.
# Jalankan dari akar repo di VPS:  ./deploy/redeploy.sh
#
# Variabel:
#   SKIP_BACKUP=1   lewati backup otomatis sebelum rilis (bawaan: backup jalan bila ada commit baru)
#   PROFILE=tunnel  pakai profil Cloudflare Tunnel, bukan caddy (bawaan)
set -euo pipefail

cd "$(dirname "$0")/.."
ENV_FILE="${ENV_FILE:-.env.prod}"
PROFILE="${PROFILE:-caddy}"
COMPOSE=(docker compose -f docker-compose.prod.yml --env-file "$ENV_FILE")

[ -f "$ENV_FILE" ] || { echo "Berkas $ENV_FILE tidak ada." >&2; exit 1; }

# Tolak jalan bila ada perubahan lokal belum commit — mencegah perubahan yang diedit langsung di server
# tertimpa/hilang diam-diam oleh git pull.
if [ -n "$(git status --porcelain)" ]; then
	echo "Ada perubahan lokal belum commit di repo ini. Commit atau 'git stash' dulu, lalu jalankan lagi." >&2
	git status --short
	exit 1
fi

before="$(git rev-parse HEAD)"
echo "[$(date -Is)] git pull (fast-forward saja)…"
git pull --ff-only
after="$(git rev-parse HEAD)"

if [ "$before" = "$after" ]; then
	echo "Tidak ada rilis baru (sudah di commit terbaru: ${after:0:12})."
else
	echo "Rilis baru: ${before:0:12} → ${after:0:12}"
	echo "Berkas yang berubah:"
	git --no-pager diff --stat "$before" "$after"

	if [ "${SKIP_BACKUP:-0}" != "1" ]; then
		echo "[$(date -Is)] backup sebelum rilis (lewati dengan SKIP_BACKUP=1)…"
		./deploy/backup.sh
	fi
fi

echo "[$(date -Is)] membangun & menyalakan ulang layanan (profil: $PROFILE)…"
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
	echo "(migrasi database jalan otomatis sebelum API baru; 'logs migrate' bila ini gagal setelah rilis bermigrasi)" >&2
	exit 1
fi

"${COMPOSE[@]}" ps
echo "[$(date -Is)] selesai."
