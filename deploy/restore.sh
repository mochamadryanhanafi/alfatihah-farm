#!/usr/bin/env bash
# Pulihkan basis data dari dump backup.sh.  Pakai:  ./deploy/restore.sh backups/afms-db-YYYYMMDD-HHMMSS.dump
# MENGHAPUS isi basis data sekarang. Uji dulu di VPS uji, bukan langsung di produksi.
set -euo pipefail

cd "$(dirname "$0")/.."
DUMP="${1:?pakai: ./deploy/restore.sh <berkas.dump>}"
ENV_FILE="${ENV_FILE:-.env.prod}"
COMPOSE=(docker compose -f docker-compose.prod.yml --env-file "$ENV_FILE")
[ -s "$DUMP" ] || { echo "berkas dump tidak ada/kosong: $DUMP" >&2; exit 1; }
set -a; . "./$ENV_FILE"; set +a

echo "Ini akan MENGGANTI seluruh isi basis data '${DB_NAME:-afms}' dengan $DUMP."
read -r -p "Ketik PULIHKAN untuk lanjut: " ok
[ "$ok" = "PULIHKAN" ] || { echo "dibatalkan"; exit 1; }

"${COMPOSE[@]}" stop api
"${COMPOSE[@]}" exec -T db pg_restore -U "${DB_USER:-afms}" -d "${DB_NAME:-afms}" --clean --if-exists --no-owner <"$DUMP"
"${COMPOSE[@]}" up -d api
echo "selesai. Pulihkan unggahan (jika perlu):"
echo "  docker run --rm -v afms-prod_uploads:/data -v \"\$PWD/backups:/in\" alpine sh -c 'cd /data && tar xzf /in/<arsip-unggahan>.tar.gz'"
