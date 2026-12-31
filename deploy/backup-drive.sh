#!/usr/bin/env bash
# Dump SQL basis data AFMS produksi → gzip → folder Google Drive (lewat deploy/drive-penerima.gs).
# Jalankan dari akar repo di VPS:  ./deploy/backup-drive.sh      Pemasangan & jadwal harian: DEPLOY-VPS.md §6b.
# Hanya basis data; foto/bukti unggahan tidak ikut. Tidak meninggalkan salinan di VPS dan tidak menghapus apa pun di Drive.
set -euo pipefail
umask 077

cd "$(dirname "$0")/.."
ENV_FILE="${ENV_FILE:-.env.prod}"
COMPOSE=(docker compose -f docker-compose.prod.yml --env-file "$ENV_FILE")
MAX_B64=$((48 * 1024 * 1024)) # Apps Script menerima paling besar 50 MB per kiriman.

gagal() { echo "[$(date -Is)] GAGAL: $*" >&2; exit 1; }
nilai() { sed -n "s/^$1=//p" "$ENV_FILE" | tail -n 1 | tr -d "\r\"'"; }

[ -f "$ENV_FILE" ] || gagal "berkas $ENV_FILE tidak ada"
url="$(nilai BACKUP_DRIVE_URL)"
secret="$(nilai BACKUP_DRIVE_SECRET)"
[[ "$url" == http* ]] || gagal "BACKUP_DRIVE_URL belum diisi di $ENV_FILE"
[[ "$secret" =~ ^[A-Za-z0-9]{32,}$ ]] || gagal "BACKUP_DRIVE_SECRET belum diisi di $ENV_FILE (openssl rand -hex 32)"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
name="afms-db-$(TZ=WIB-7 date +%Y%m%d-%H%M%S).sql.gz"

# shellcheck disable=SC2016 # variabel dibaca di dalam kontainer db.
"${COMPOSE[@]}" exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' >"$tmp/db.sql" \
	|| gagal "pg_dump gagal"
# Dump yang terpotong tidak punya baris penutup ini.
tail -n 10 "$tmp/db.sql" | grep -q 'PostgreSQL database dump complete' || gagal "dump tidak lengkap"
gzip -9 "$tmp/db.sql"
md5="$(md5sum "$tmp/db.sql.gz" | cut -d' ' -f1)"
base64 -w0 "$tmp/db.sql.gz" >"$tmp/b64"
[ "$(wc -c <"$tmp/b64")" -le "$MAX_B64" ] || gagal "dump terlalu besar untuk Apps Script (batas 50 MB per kiriman)"

# Kunci dikirim di isi permintaan (dari berkas), bukan di URL atau argumen, supaya tidak terlihat di log/ps.
{ printf '{"secret":"%s","name":"%s","md5":"%s","data":"' "$secret" "$name" "$md5"; cat "$tmp/b64"; printf '"}'; } >"$tmp/kirim.json"
# Apps Script membalas lewat pengalihan 302; -L tanpa -X agar curl mengikutinya dengan GET.
curl -sS -L --connect-timeout 20 --max-time 300 --retry 3 --retry-delay 30 --retry-connrefused \
	-H 'Content-Type: application/json' --data-binary "@$tmp/kirim.json" -o "$tmp/balasan" "$url" || gagal "Google tidak dapat dihubungi"
grep -q "\"ok\":true,\"md5\":\"$md5\"" "$tmp/balasan" || gagal "ditolak: $(head -c 300 "$tmp/balasan" | tr '\n' ' ')"

echo "[$(date -Is)] terkirim ke Drive: $name ($(du -h "$tmp/db.sql.gz" | cut -f1))"
