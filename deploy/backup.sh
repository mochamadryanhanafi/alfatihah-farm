#!/usr/bin/env bash
# Backup AFMS produksi: dump PostgreSQL (format custom) + arsip volume unggahan, lalu hapus yang lebih tua dari N hari.
# Jalankan dari akar repo di VPS:  ./deploy/backup.sh
# Jadwal harian (crontab -e):      15 2 * * * cd /opt/afms && ./deploy/backup.sh >> backups/backup.log 2>&1
# PENTING: salin folder backups/ ke tempat LAIN (bukan VPS yang sama) — backup di mesin yang sama tidak melindungi
# dari kehilangan VPS. Contoh: rclone/rsync ke penyimpanan objek atau server lain.
set -euo pipefail

cd "$(dirname "$0")/.."
ENV_FILE="${ENV_FILE:-.env.prod}"
COMPOSE=(docker compose -f docker-compose.prod.yml --env-file "$ENV_FILE")
OUT="${BACKUP_DIR:-backups}"
KEEP_DAYS="${KEEP_DAYS:-14}"
PROJECT="${COMPOSE_PROJECT_NAME:-afms-prod}"

[ -f "$ENV_FILE" ] || { echo "berkas $ENV_FILE tidak ada" >&2; exit 1; }
set -a; . "./$ENV_FILE"; set +a

mkdir -p "$OUT"
chmod 700 "$OUT"
ts="$(date +%Y%m%d-%H%M%S)"
db_file="$OUT/afms-db-$ts.dump"
up_file="$OUT/afms-uploads-$ts.tar.gz"

echo "[$(date -Is)] dump basis data → $db_file"
"${COMPOSE[@]}" exec -T db pg_dump -U "${DB_USER:-afms}" -d "${DB_NAME:-afms}" -Fc >"$db_file.tmp"
# Dump kosong/rusak = gagal, jangan tinggalkan berkas yang tampak sah.
if [ ! -s "$db_file.tmp" ]; then rm -f "$db_file.tmp"; echo "dump kosong" >&2; exit 1; fi
mv "$db_file.tmp" "$db_file"

echo "[$(date -Is)] arsip unggahan → $up_file"
docker run --rm -v "${PROJECT}_uploads:/data:ro" -v "$PWD/$OUT:/out" alpine \
  tar czf "/out/$(basename "$up_file")" -C /data .

chmod 600 "$db_file" "$up_file"
find "$OUT" -maxdepth 1 -type f \( -name 'afms-db-*.dump' -o -name 'afms-uploads-*.tar.gz' \) -mtime +"$KEEP_DAYS" -print -delete
echo "[$(date -Is)] selesai: $(du -h "$db_file" | cut -f1) basis data, $(du -h "$up_file" | cut -f1) unggahan"
