# Deploy AFMS ke VPS

Topologi: **web** di Cloudflare Workers · **API Go + PostgreSQL** di VPS (Docker) · **Caddy** di VPS untuk HTTPS · aplikasi Android memanggil API langsung lewat HTTPS.

```
Android ──HTTPS──▶ Caddy ──▶ API ──▶ PostgreSQL
Browser ─▶ Worker (web) ──HTTPS──▶ Caddy ──▶ API
```

> **Status jujur:** paket ini ditulis dan sebagian diuji (perintah `bootstrap` lolos uji terhadap PostgreSQL asli; skrip lolos pemeriksaan sintaks). **Compose produksi, Caddy, backup/restore, dan deploy Worker belum pernah dijalankan di server sungguhan.** Jalankan dulu di VPS uji dan laporkan galat yang muncul.

## 0. Prasyarat
- VPS Linux (disarankan ≥ 2 vCPU, 2 GB RAM, 20 GB disk) dengan Docker Engine + plugin Compose.
- Dua nama domain: API (mis. `api.domainanda.id`) dan web. DNS A record API → IP VPS.
- Port **80 dan 443** terbuka; **5432 tidak** dibuka.
- Akun Cloudflare + `wrangler login` di mesin Anda untuk deploy web.

## 1. Siapkan berkas
```bash
git clone <repo> /opt/afms && cd /opt/afms
cp .env.prod.example .env.prod
chmod 600 .env.prod
```
Isi `.env.prod`. Rahasia, satu perintah per nilai:
```bash
openssl rand -hex 32   # DB_PASSWORD
openssl rand -hex 32   # AFMS_FILE_SIGNING_KEY  (jangan diganti setelah dipakai)
openssl rand -hex 32   # AFMS_EDGE_SECRET       (sama dengan secret Worker, langkah 5)
```
Wajib diisi: `DB_PASSWORD`, `API_DOMAIN`, `AFMS_PUBLIC_BASE_URL` (https), `AFMS_FILE_SIGNING_KEY`, `AFMS_EDGE_SECRET`, dan isian `AFMS_BOOTSTRAP_*`. Compose menolak start bila yang wajib kosong.

Periksa sebelum jalan:
```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod --profile caddy config >/dev/null && echo OK
```

## 2. Jalankan
```bash
./deploy/deploy.sh
```
Ini membangun image, menyalakan semua layanan (urutan otomatis: PostgreSQL sehat → `migrate` sekali → `api` → `caddy`), lalu menunggu `/v1/health` sampai sehat (gagal dengan pesan jelas bila 60 detik belum sehat — cek `docker compose ... logs migrate`/`logs api`). Profil Cloudflare Tunnel: `PROFILE=tunnel ./deploy/deploy.sh` (lihat §Tunnel).

Tanpa skrip (manual, setara):
```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod --profile caddy up -d --build
docker compose -f docker-compose.prod.yml --env-file .env.prod ps
```

## 3. Buat akun admin pertama
Produksi **tidak punya akun contoh**. Perintah ini membuat 1 farm, peran Super Admin, dan 1 akun, dari `AFMS_BOOTSTRAP_*`:
```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod --profile tools run --rm bootstrap
```
- Aman diulang: tidak membuat ganda dan **tidak menimpa kata sandi** akun yang sudah ada (ganti lewat aplikasi/web).
- Setelah berhasil, **hapus nilai `AFMS_BOOTSTRAP_ADMIN_PASSWORD` dari `.env.prod`**.
- **Satu akun per peran (opsional):** isi `AFMS_BOOTSTRAP_ROLE_ACCOUNTS=farm_manager=a@x.id,abk=b@x.id,finance=c@x.id` (email nyata Anda). `bootstrap` membuat peran + akunnya dengan kata sandi **acak** yang **dicetak sekali** di layar: simpan saat itu juga. Tidak ada kata sandi bawaan di kode atau repo. Izin sesuai `RBAC.md` §2; izin yang kelak Anda ubah di web **tidak ditimpa** bila `bootstrap` dijalankan ulang.
- Peran `management`, `cold_storage`, `auditor` tidak dibuat otomatis: izinnya masih keputusan produk. Buat lewat web bila perlu.

### 3b. Data contoh di produksi (opsional, untuk uji aplikasi)
```bash
AFMS_CONFIRM_SEED_DEMO=yes docker compose -f docker-compose.prod.yml --env-file .env.prod --profile tools run --rm seed-demo
```
- Membuat farm terpisah **"Farm Contoh"** berisi data fiktif (ternak, kandang, penjualan, dll). **Farm asli tidak disentuh** dan laporan/stok/nomor dokumennya tidak bercampur. Sengaja tidak dimasukkan ke farm asli.
- Tidak membuat akun contoh yang bisa login: akun `@afms.test` dibuat nonaktif. Semua pengguna aktif yang sudah ada otomatis menjadi anggota Farm Contoh (peran sama), lalu memilihnya lewat pengalih farm. **Jalankan `bootstrap` dulu** agar ada pengguna.
- Tidak menimpa izin peran yang sudah Anda ubah. Aman diulang.
- **Backup dulu** (`./deploy/backup.sh`) sebelum menjalankannya.

### 3c. Menghapus Farm Contoh
```bash
./deploy/backup.sh
# Dry-run: hanya menampilkan jumlah baris yang akan dihapus per tabel.
docker compose -f docker-compose.prod.yml --env-file .env.prod run --rm --no-deps api purge-demo
# Hapus sungguhan (satu transaksi; gagal di tengah = tidak ada yang terhapus).
docker compose -f docker-compose.prod.yml --env-file .env.prod run --rm --no-deps -e AFMS_CONFIRM_PURGE_DEMO=yes api purge-demo --commit
```
- Menghapus farm **"Farm Contoh"** (id `01930000-0000-7000-8000-000000000001`) beserta seluruh datanya, akses pengguna ke farm itu, dan akun pemilik data contoh `@afms.test` (nonaktif). Setiap DELETE dibatasi `farm_id` Farm Contoh; **farm asli tidak disentuh**. Menolak berjalan bila farm dengan id itu bukan bernama "Farm Contoh".
- Web menampilkan **data dummy** (bertanda "Data dummy", tanpa aksi, tidak pernah ditulis ke database) di halaman yang data aslinya belum ada sama sekali; begitu data asli pertama dicatat, dummy hilang dengan sendirinya.

## 4. Uji asap (wajib sebelum dipakai)
```bash
curl -fsS https://API_DOMAIN/v1/health                         # {"status":"ok"}
curl -fsS https://API_DOMAIN/v1/meta                           # versi server
curl -sS -X POST https://API_DOMAIN/v1/auth/login -H 'content-type: application/json' \
  -d '{"email":"EMAIL_ADMIN","password":"SANDI_ADMIN"}'        # harus mengembalikan access_token
curl -sI https://API_DOMAIN/v1/health | grep -i strict-transport # HSTS ada
docker compose -f docker-compose.prod.yml --env-file .env.prod logs api | grep -i peringatan
```
Peringatan yang **wajar**: `sslmode=disable` (PostgreSQL hanya di jaringan internal Docker). Peringatan lain berarti ada yang belum diisi.

Pastikan juga: `nc -zv IP_VPS 5432` dari luar **gagal** (basis data tidak terbuka).

## 5. Web (Cloudflare Workers)
1. Di `afms-web/wrangler.jsonc` ganti `AFMS_API_BASE_URL` dari `https://api.example.com` ke alamat API Anda.
2. ```bash
   cd afms-web
   bunx wrangler secret put AFMS_EDGE_SECRET    # tempel nilai yang SAMA dengan .env.prod
   bun run deploy
   ```
3. Login di web dengan akun admin langkah 3. Isi `AFMS_WEB_URL` di `.env.prod` dengan alamat web, lalu `up -d` ulang.

## 6. Backup (jangan dilewati)
Dijalankan API sendiri setiap hari mulai **02.00 WIB**, atau lewat tombol di web **Pengaturan → Backup** (izin `system.backup`; bawaan hanya Super Admin). Halaman itu menampilkan riwayat dan sebab bila gagal. Isinya mencakup semua farm:

| | Di VPS (volume `backups`) | Di Google Drive |
|---|---|---|
| Basis data | `database/afms-db-….sql.gz`, 14 hari terakhir | satu berkas per backup, tidak dihapus |
| Foto/bukti unggahan | `foto/`, satu salinan, hanya ditambah | `afms-foto-….tar.gz` berisi foto yang **baru** sejak kiriman sebelumnya |

Salinan di VPS tidak melindungi bila VPS hilang, jadi pasang juga Google Drive.

### 6a. Memasang Google Drive (sekali)
VPS mengirim lewat Google Apps Script (`deploy/drive-penerima.gs`), sehingga hanya bisa menambah berkas ke satu folder, tidak bisa membaca atau menghapus isi Drive.

1. **Tutup folder Drive**: Bagikan → Akses umum → **Dibatasi**. Backup berisi data customer, transaksi, akun, dan foto; penerima menolak folder yang terbuka lewat tautan.
2. Web → Pengaturan → Backup → kartu Google Drive → **Buat Kunci**, lalu salin (jangan tutup halamannya).
3. Dengan akun pemilik folder, buka script.google.com → New project → tempel isi `deploy/drive-penerima.gs`.
4. Project Settings → Script properties → tambah `SECRET` = kunci tadi.
5. Di editor pilih fungsi `cekFolder` → Run → izinkan akses. Log harus menampilkan "Folder siap dipakai".
6. Deploy → New deployment → Web app → *Execute as*: **Me**, *Who has access*: **Anyone** → salin URL yang berakhiran `/exec`. (Siapa pun boleh memanggil, tetapi tanpa kunci ditolak.)
7. Kembali ke halaman Backup: tempel URL, isi password akun Anda, **Simpan**.
8. Tekan **Backup Sekarang**; kolom Google Drive harus "Terkirim".

Kunci tersimpan di basis data dalam bentuk tersandi (turunan `AFMS_FILE_SIGNING_KEY`); bila nilai itu berganti atau dipulihkan di server baru, isi ulang di halaman Backup. Alternatif tanpa web: `BACKUP_DRIVE_URL` dan `BACKUP_DRIVE_SECRET` di `.env.prod` (kunci dari `openssl rand -hex 32`), lalu `up -d api`. Nilai di `.env.prod` menang dan mengunci isian di web, sehingga tujuan backup hanya bisa diganti lewat server.

Bila isi `drive-penerima.gs` berubah, buat versi baru lewat Deploy → Manage deployments (URL tetap). URL baru = semua foto dikirim ulang.

### 6b. Memulihkan
Uji minimal sekali, ke basis data terpisah (bukan yang dipakai aplikasi):
```bash
C="docker compose -f docker-compose.prod.yml --env-file .env.prod"
$C cp api:/data/backups ./backups                       # ambil salinan dari VPS (atau unduh dari Drive)
$C exec -T db sh -c 'createdb -U "$POSTGRES_USER" afms_uji'
gunzip -c afms-db-….sql.gz | $C exec -T db sh -c 'psql -q -U "$POSTGRES_USER" -d afms_uji -v ON_ERROR_STOP=1'
$C exec -T db sh -c 'dropdb -U "$POSTGRES_USER" afms_uji'
```
- Foto dari Drive: ekstrak **semua** `afms-foto-*.tar.gz` ke satu folder; susunannya sama dengan volume `uploads`.
- Berkas `.part01`, `.part02`, … disatukan dulu: `cat NAMA.part* > NAMA`.

`deploy/backup.sh` dan `restore.sh` tetap ada untuk backup manual ke folder `backups/` (dipakai `redeploy.sh` sebelum rilis).

### 6c. Email pengirim (undangan, kode, lupa password)
Diatur di web **Pengaturan → Email** (izin `system.email`; bawaan hanya Super Admin). Tidak ada isian baru di `.env.prod`. Selama belum diatur, semuanya berjalan seperti sebelumnya: tautan undangan disampaikan manual.

1. Siapkan akun email khusus sistem. Untuk Gmail/Google Workspace: nyalakan verifikasi 2 langkah, lalu buat **App Password** (sandi akun biasa ditolak Google). Server `smtp.gmail.com`, port `587` atau `465`.
2. Isi halaman Email, masukkan password akun AFMS Anda, **Simpan**, lalu **Kirim Email Percobaan** dan pastikan emailnya benar-benar masuk (periksa juga spam).
3. Nyalakan **Wajib verifikasi email dan ganti password saat login pertama**.
4. Biarkan **Wajib kode email saat ubah password** mati sampai aplikasi Android versi baru terpasang di semua HP.

Bila percobaan gagal karena "tidak dapat dihubungi", kemungkinan penyedia VPS memblokir port email keluar. Coba port lain (465, 587, 2525) atau minta penyedia membukanya.

Password email tersimpan tersandi (turunan `AFMS_FILE_SIGNING_KEY`). Bila nilai itu berganti, email berhenti dipakai dan kedua kewajiban ikut mati sampai passwordnya diisi ulang, jadi tidak ada yang terkunci.

**Darurat:** server email mati dan pengguna tidak bisa menerima kode, sementara halaman Email juga tidak bisa dibuka:
```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod exec db psql -U afms -d afms \
  -c "UPDATE email_settings SET require_first_login = false, require_change_code = false;"
```
Jangan membagikan password email, isi `.env.prod`, atau tangkapan layar basis data ke grup.

## 7. Rilis berikutnya
```bash
./deploy/redeploy.sh
```
`git pull --ff-only` → **backup otomatis** (bila ada commit baru; lewati dengan `SKIP_BACKUP=1`) → bangun ulang image yang berubah → nyalakan ulang → tunggu `/v1/health` sehat. Menolak jalan bila ada perubahan lokal belum commit di server (`git status` kotor) — commit/`git stash` dulu. `migrate` jalan lagi otomatis sebelum API baru.

Tanpa skrip (manual, setara minus backup otomatis & uji sehat):
```bash
git pull
docker compose -f docker-compose.prod.yml --env-file .env.prod --profile caddy up -d --build
```

## 8. Yang masih perlu Anda putuskan / pantau
| Hal | Keadaan |
|---|---|
| Backup di luar VPS | Google Drive lewat menu Backup (§6a), setelah dipasang |
| Pemantauan uptime/alarm | Belum ada; pasang pemantau eksternal ke `/v1/health` |
| Log | JSON ke stdout (`docker compose logs`); rotasi pakai pengaturan Docker (`max-size`) |
| Penyimpanan unggahan | Volume Docker lokal; ikut backup. Cloudflare R2 belum dibuat |
| Ukuran server | Belum diukur; belum ada uji beban |
| Cloudflare di depan API (proxy oranye) | Tidak diatur di paket ini; IP klien akan perlu `CF-Connecting-IP` + rentang Cloudflare di `AFMS_TRUSTED_PROXIES` |
| Cloudflare Tunnel sebagai pengganti Caddy | Ada (profil `tunnel`, lihat bawah). Belum pernah dijalankan; tag image `cloudflared` perlu diperiksa |

### Jalur Tunnel (bila port 80/443 sudah dipakai proyek lain)
1. Dasbor Cloudflare → Zero Trust → Networks → Tunnels → buat tunnel → salin **token** ke `CLOUDFLARE_TUNNEL_TOKEN` di `.env.prod`.
2. Di tunnel itu tambah *Public hostname*: `api.domainanda.id` → Service `HTTP` `api:8080`.
3. Jalankan dengan `--profile tunnel` (bukan `caddy`): `$C --profile tunnel up -d --build`.
4. `AFMS_PUBLIC_BASE_URL` tetap `https://api.domainanda.id`. IP klien dibaca dari `CF-Connecting-IP` karena `cloudflared` ada di subnet tepercaya.
| Izin peran `management`/`cold-storage`/`auditor` | Keputusan produk terbuka |

## 9. Pemecahan masalah singkat
| Gejala | Cek |
|---|---|
| `up` gagal: variabel kosong | Isi nilai yang disebut pesan di `.env.prod` |
| `migrate` gagal | `logs migrate`; pastikan `db` sehat |
| Caddy tidak mendapat sertifikat | DNS belum mengarah ke VPS / port 80 tertutup |
| Login 429 untuk semua orang | IP klien tidak terbaca: periksa `AFMS_TRUSTED_PROXIES` sama dengan subnet di compose |
| URL unduhan tidak terbuka | `AFMS_PUBLIC_BASE_URL` salah/bukan https |
| Web: galat 502/gagal terhubung | `AFMS_API_BASE_URL` di Worker; `AFMS_EDGE_SECRET` harus sama di kedua sisi |
