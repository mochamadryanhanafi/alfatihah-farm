#!/usr/bin/env bash
# afms.sh — menjalankan seluruh lingkungan pengembangan AFMS (PostgreSQL + API Go + Web SvelteKit) dengan Docker.
# Jalankan dari root repo:  ./afms.sh help
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

# Git Bash (Windows) mengubah path seperti /v1/... menjadi path Windows; matikan untuk perintah docker.
export MSYS_NO_PATHCONV=1

C_RESET=$'\033[0m'; C_BOLD=$'\033[1m'; C_RED=$'\033[31m'; C_GREEN=$'\033[32m'; C_YELLOW=$'\033[33m'
info() { printf '%s==>%s %s\n' "$C_GREEN" "$C_RESET" "$*"; }
warn() { printf '%s!!%s  %s\n' "$C_YELLOW" "$C_RESET" "$*" >&2; }
die()  { printf '%sgalat:%s %s\n' "$C_RED" "$C_RESET" "$*" >&2; exit 1; }

need_docker() {
  command -v docker >/dev/null 2>&1 || die "docker tidak ditemukan. Pasang Docker Desktop / Docker Engine + plugin compose."
  docker compose version >/dev/null 2>&1 || die "'docker compose' (v2) tidak tersedia."
}
compose() { docker compose "$@"; }

rand_hex() { # $1 = jumlah byte
  if command -v openssl >/dev/null 2>&1; then openssl rand -hex "$1"
  else head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; fi
}

load_env() {
  [[ -f .env ]] || die ".env belum ada. Jalankan: ./afms.sh init"
  set -a; # shellcheck disable=SC1091
  . ./.env; set +a
}

env_get() { grep -E "^$1=" .env | head -1 | cut -d= -f2-; }

cmd_init() {
  if [[ -f .env ]]; then
    warn ".env sudah ada; tidak diubah."
  else
    cp .env.example .env
    sed -i "s/CHANGE_ME_DB/$(rand_hex 16)/; s/CHANGE_ME_DEV/$(rand_hex 8)/; s/CHANGE_ME_EDGE/$(rand_hex 24)/; s/CHANGE_ME_SIGN/$(rand_hex 32)/" .env
    info ".env dibuat dengan rahasia acak."
    printf '    Kata sandi akun contoh (dev): %s%s%s  → lihat juga .env (AFMS_DEV_PASSWORD)\n' "$C_BOLD" "$(env_get AFMS_DEV_PASSWORD)" "$C_RESET"
  fi
  echo "    Berikutnya: ./afms.sh up"
}

cmd_up() {
  need_docker; load_env
  info "Membangun & menjalankan (db, api, web)…"
  compose up -d --build "$@"
  cmd_migrate
  cmd_status
}

cmd_down()    { need_docker; compose down "$@"; }
cmd_restart() { need_docker; load_env; compose restart "$@"; }
cmd_build()   { need_docker; load_env; compose build "$@"; }
cmd_logs()    { need_docker; compose logs -f --tail=100 "$@"; }
cmd_ps()      { need_docker; compose ps; }

cmd_status() {
  load_env
  echo
  echo "  Web : http://localhost:${WEB_PORT:-5173}"
  echo "  API : http://localhost:${API_PORT:-8080}/v1/health"
  echo "  DB  : postgres://${DB_USER:-afms}:***@localhost:${DB_PORT:-5432}/${DB_NAME:-afms}"
  echo "  Akun contoh: superadmin@afms.test · manager@afms.test · abk@afms.test · finance@afms.test (sandi: AFMS_DEV_PASSWORD di .env)"
  echo "  Farm contoh: 01930000-0000-7000-8000-000000000001 (header X-Farm-Id)"
}

psql_db() { compose exec -T db psql -U "${DB_USER:-afms}" -d "${DB_NAME:-afms}" -v ON_ERROR_STOP=1 "$@"; }

cmd_psql() {
  need_docker; load_env
  compose exec db psql -U "${DB_USER:-afms}" -d "${DB_NAME:-afms}" "$@"
}

# Menerapkan berkas afms-api/migrations/*.sql yang belum tercatat di tabel schema_migrations (berurutan).
cmd_migrate() {
  need_docker; load_env
  info "Menunggu PostgreSQL siap…"
  local i
  for i in $(seq 1 30); do
    compose exec -T db pg_isready -U "${DB_USER:-afms}" -d "${DB_NAME:-afms}" >/dev/null 2>&1 && break
    sleep 1
    [[ $i -eq 30 ]] && die "PostgreSQL tidak siap."
  done
  psql_db -q -c "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now());" >/dev/null
  local f name applied count=0
  shopt -s nullglob
  for f in afms-api/migrations/*.sql; do
    name="$(basename "$f")"
    applied="$(psql_db -tA -c "SELECT 1 FROM schema_migrations WHERE name = '${name}'")"
    if [[ "$applied" == "1" ]]; then continue; fi
    info "Migrasi: ${name}"
    psql_db < "$f" >/dev/null
    psql_db -q -c "INSERT INTO schema_migrations (name) VALUES ('${name}')" >/dev/null
    count=$((count + 1))
  done
  info "Migrasi selesai (${count} baru)."
}

cmd_db_reset() {
  need_docker; load_env
  if [[ "${1:-}" != "--yes" ]]; then
    read -r -p "Ini MENGHAPUS seluruh data database lokal. Ketik 'hapus' untuk lanjut: " ans
    [[ "$ans" == "hapus" ]] || die "dibatalkan."
  fi
  compose rm -sf db >/dev/null
  docker volume rm "$(env_get COMPOSE_PROJECT_NAME)_pgdata" >/dev/null 2>&1 || docker volume rm afms_pgdata >/dev/null 2>&1 || true
  compose up -d db
  cmd_migrate
}

cmd_test() {
  need_docker
  info "Tes API (gofmt, vet, test)…"
  compose --profile tools run --rm api-test
}

cmd_web_check() {
  need_docker
  info "Pemeriksaan web (svelte-check, vitest)…"
  compose --profile tools run --rm web-check
}

cmd_validate_dummy() {
  command -v node >/dev/null 2>&1 || die "node tidak ditemukan (dibutuhkan untuk validate.js)."
  node dummy-data/validate.js
}

# Menyalin kontrak API dan catatan perubahan ke paket-android/ dan ke proyek Android. Hanya dokumen, bukan kode.
# Berkas tujuan yang pernah disunting tangan tidak ditimpa: isinya tidak dikenal git repo ini.
cmd_android() {
  local mode="${1:-}" src="afms-api/docs"
  [[ -z "$mode" || "$mode" == "--check" ]] || die "pilihan tidak dikenal: $mode (hanya --check)"
  local app="${AFMS_ANDROID_DIR:-../../AndroidStudioProjects/alfatihahfarm}"
  local targets=("paket-android/$src") files=() stale=() edited=() t f
  if [[ -d "$app/docs/paket-android" ]]; then targets+=("$app/docs/paket-android/$src")
  else warn "proyek Android tidak ditemukan di $app; hanya paket-android/ yang diperiksa. Atur AFMS_ANDROID_DIR."; fi

  for f in API-CONVENTIONS MOBILE-ALIGNMENT MOBILE-API-MAP OPEN-QUESTIONS PERMISSIONS; do files+=("$f.md"); done
  for f in "$src"/endpoints/*.md "$src"/perubahan-android/*.md; do files+=("${f#"$src"/}"); done

  for t in "${targets[@]}"; do
    for f in "${files[@]}"; do
      [[ -f "$src/$f" ]] || die "berkas sumber tidak ada: $src/$f"
      if [[ -f "$t/$f" ]]; then
        diff -q --strip-trailing-cr "$src/$f" "$t/$f" >/dev/null && continue
        git cat-file -e "$(tr -d '\r' < "$t/$f" | git hash-object --stdin)" 2>/dev/null || edited+=("$t/$f")
      fi
      stale+=("$t|$f")
    done
  done

  if (( ${#edited[@]} )); then
    printf '    %s\n' "${edited[@]}" >&2
    die "berkas di atas disunting langsung di tujuan; tidak ada yang disalin. Pindahkan suntingannya, hapus berkas itu, lalu ulangi."
  fi
  if (( ${#stale[@]} == 0 )); then info "Dokumen Android sudah sama dengan repo API."; return; fi
  if [[ "$mode" == "--check" ]]; then
    printf '    %s\n' "${stale[@]/|//}"
    die "${#stale[@]} berkas belum disalin. Jalankan: ./afms.sh android"
  fi
  for f in "${stale[@]}"; do
    t="${f%%|*}"; f="${f#*|}"
    mkdir -p "$(dirname "$t/$f")"
    cp "$src/$f" "$t/$f"
    tr -d '\r' < "$src/$f" | git hash-object -w --stdin >/dev/null # dikenali pada penyalinan berikutnya walau belum di-commit
    echo "    $t/$f"
  done
  info "${#stale[@]} berkas disalin."
}

cmd_clean() {
  need_docker
  read -r -p "Hapus kontainer, volume (termasuk DATABASE), dan image lokal AFMS? [y/N] " ans
  [[ "$ans" == "y" || "$ans" == "Y" ]] || die "dibatalkan."
  compose --profile tools down -v --rmi local --remove-orphans
}

cmd_help() {
  cat <<EOF
${C_BOLD}afms.sh${C_RESET} — lingkungan pengembangan AFMS (Docker)

  init               buat .env (rahasia acak)
  up [layanan…]      bangun & jalankan db, api, web; terapkan migrasi; tampilkan alamat
  down               hentikan semua (data DB tetap)
  restart [layanan]  restart layanan
  build [layanan]    bangun ulang image
  ps | status        daftar kontainer | alamat & akun contoh
  logs [layanan]     ikuti log (db | api | web)
  psql [args…]       masuk ke psql di kontainer db
  migrate            terapkan afms-api/migrations/*.sql yang belum tercatat
  db-reset [--yes]   HAPUS data DB lalu migrasi ulang
  test               gofmt + go vet + go test (API) di kontainer
  web-check          svelte-check + vitest (web) di kontainer
  validate-dummy     periksa dummy-data/ (butuh node lokal)
  android [--check]  salin kontrak API & catatan perubahan ke folder Android (--check: hanya periksa)
  clean              hapus kontainer + volume + image lokal
EOF
}

main() {
  local c="${1:-help}"; shift || true
  case "$c" in
    init) cmd_init ;;
    up) cmd_up "$@" ;;
    down) cmd_down "$@" ;;
    restart) cmd_restart "$@" ;;
    build) cmd_build "$@" ;;
    ps) cmd_ps ;;
    status) cmd_status ;;
    logs) cmd_logs "$@" ;;
    psql) cmd_psql "$@" ;;
    migrate) cmd_migrate ;;
    db-reset) cmd_db_reset "$@" ;;
    test) cmd_test ;;
    web-check) cmd_web_check ;;
    validate-dummy) cmd_validate_dummy ;;
    android) cmd_android "$@" ;;
    clean) cmd_clean ;;
    help|-h|--help) cmd_help ;;
    *) cmd_help; die "perintah tidak dikenal: $c" ;;
  esac
}
main "$@"
