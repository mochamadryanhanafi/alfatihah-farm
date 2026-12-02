# DEV.md — menjalankan AFMS secara lokal (Docker)

Satu perintah untuk PostgreSQL + API (Go) + Web (SvelteKit):

```sh
./afms.sh init     # sekali: buat .env (rahasia acak)
./afms.sh up       # bangun & jalankan db, api, web; terapkan migrasi; tampilkan alamat
./afms.sh help     # semua perintah
```

Butuh Docker (Desktop atau Engine) dengan `docker compose` v2. Di Windows jalankan dari **Git Bash** atau WSL.

| Layanan | Alamat | Catatan |
|---|---|---|
| Web | http://localhost:5173 | server dev Vite dengan **adapter Node** (kode `afms-web/` ter-mount, ubah → muat ulang) |
| API | http://localhost:8080/v1/health | mode `dev`, akun contoh bila `AFMS_DEV_PASSWORD` terisi |
| PostgreSQL | `localhost:5432` | volume `pgdata`; `./afms.sh psql` untuk masuk |

Port hanya dibuka ke `127.0.0.1`. Ubah port di `.env` (`WEB_PORT`, `API_PORT`, `DB_PORT`).

## Perintah yang sering dipakai
```sh
./afms.sh logs web         # ikuti log (db | api | web)
./afms.sh test             # gofmt + go vet + go test di kontainer
./afms.sh web-check        # svelte-check + vitest (web) di kontainer
./afms.sh migrate          # terapkan afms-api/migrations/*.sql yang belum tercatat
./afms.sh db-reset         # HAPUS data DB lokal, migrasi ulang (minta konfirmasi)
./afms.sh down             # hentikan; data DB tetap
./afms.sh clean            # hapus kontainer + volume + image lokal
```

Kontainer web menjalankan `bun install` setiap start, jadi paket baru di `afms-web/package.json` ikut terpasang cukup dengan `./afms.sh restart web`. Bila `node_modules` kontainer rusak: `docker compose down` lalu `docker volume rm afms_web_node_modules` dan `./afms.sh up`.

## Mengapa web di Docker memakai adapter Node
Produksi web = **Cloudflare Workers**. Tetapi `vite dev` dengan adapter Cloudflare menjalankan `workerd`, yang di Docker gagal dua kali: *No CA certificates were loaded from the system* dan *SQLITE_IOERR_SHMOPEN* (state `.wrangler/` di bind mount Windows tak mendukung SQLite WAL). Jadi di Docker: `AFMS_ADAPTER=node` (lihat `afms-web/vite.config.ts`), konfigurasi dibaca dari environment (`AFMS_API_BASE_URL=http://api:8080`). Perilaku aplikasi sama; yang tak teruji di Docker hanyalah runtime Workers — uji itu dengan `bun run dev` di host (adapter Cloudflare, `afms-web/.dev.vars`) atau `bun run deploy`.

Web di host (tanpa Docker untuk web): `./afms.sh up db api`, lalu `cd afms-web && bun install && bun run dev` dengan `afms-web/.dev.vars` berisi `AFMS_API_BASE_URL=http://localhost:8080` dan `AFMS_EDGE_SECRET=<sama dengan .env>`. Untuk adapter Node di host: `AFMS_ADAPTER=node bun run dev` dengan variabel yang sama di environment.

## Yang perlu Anda ketahui (status jujur)
- **API belum memakai PostgreSQL.** Penyimpanannya masih di memori (`AFMS_DATABASE_URL` sudah dikirim tetapi belum dibaca kode). Data hilang saat API restart. PostgreSQL dan migrasi disiapkan agar adaptor `postgres.go` nanti tinggal dipasang. API menolak `AFMS_ENV` selain `dev` sampai adaptor itu ada, jadi **belum ada compose produksi**.
- **Migrasi `0001_core.sql` belum pernah dijalankan ke PostgreSQL** pada mesin pengembangan saya (Docker tidak tersedia di sana). `./afms.sh up` menjalankannya pertama kali; bila gagal, laporkan galatnya.
- **Diuji nyata (di luar Docker):** API + web (adapter Node) — login, sesi, menu per peran, 403/404. **Belum diuji:** `docker compose up`, build image, dan migrasi di PostgreSQL.
- Pada Docker di Windows, hot-reload lewat bind mount kadang tidak mendeteksi perubahan berkas; `./afms.sh restart web` bila perlu.
- Rahasia (`.env`) diabaikan git. **Jangan** memakai nilai dev di produksi.

## Berkas
`docker-compose.yml` · `afms.sh` · `.env.example` · `afms-api/Dockerfile` · `afms-web/Dockerfile`.
