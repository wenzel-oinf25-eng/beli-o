# Panduan deployment (C7, C9)

Tiga bagian: **PostgreSQL** (Neon atau Supabase), **API Go** (kontainer dari `backend/Dockerfile`), dan **frontend Next.js** (Vercel atau kontainer dari `frontend/Dockerfile`). Peramban hanya bicara ke origin frontend; Next.js meneruskan `/api/v1/*` ke API Go (`frontend/next.config.ts`), sehingga cookie sesi berlaku di satu origin.

## 1. Basis data

Buat proyek PostgreSQL (Neon: salin URL dengan `sslmode=require`). Tidak perlu menjalankan SQL apa pun secara manual: migrasi diterapkan otomatis oleh API saat start (bagian 2).

## 2. API Go

Bangun dan jalankan image `backend/Dockerfile` di host kontainer mana pun (Render, Fly.io, Railway, VPS). Entrypoint-nya menjalankan `goose up` terhadap `DATABASE_URL`, lalu menjalankan API. Bila migrasi gagal, kontainer berhenti dan deploy dianggap gagal, sehingga versi lama tetap melayani.

| Variabel | Nilai | Catatan |
|---|---|---|
| `DATABASE_URL` | URL PostgreSQL | wajib; dipakai migrasi dan API |
| `FRONTEND_ORIGIN` | `https://<domain-frontend>` | wajib; origin yang dilihat peramban (CORS dan CSRF) |
| `COOKIE_SECURE` | `true` | wajib di produksi (HTTPS) |
| `COOKIE_SAMESITE` | `lax` | |
| `TRUST_PROXY` | `true` | bila API hanya dijangkau lewat Next.js atau proxy tepercaya |
| `RUN_MIGRATIONS` | `true` (bawaan) | `false` untuk replika tambahan |
| `EXPOSE_VERIFICATION_TOKEN` | `false` di produksi | `true` hanya untuk demo, karena belum ada pengiriman email |

Pemeriksaan kesehatan: `GET /healthz`. Jalankan **satu** instans yang bermigrasi; goose CLI tidak mengunci antar-proses. Untuk lebih dari satu replika, setel `RUN_MIGRATIONS=false` pada replika tambahan.

### Basis data yang sudah dimigrasi manual

Bila skema sudah dibuat tanpa goose (mis. lewat SQL editor), `goose up` akan mencoba membuat ulang tabel dan gagal. Tandai migrasi yang sudah ada sekali saja:

```sql
CREATE TABLE IF NOT EXISTS goose_db_version (
  id SERIAL PRIMARY KEY, version_id BIGINT NOT NULL, is_applied BOOLEAN NOT NULL, tstamp TIMESTAMP DEFAULT now());
INSERT INTO goose_db_version (version_id, is_applied) VALUES
  (0, true), (202612080001, true), (202612080002, true), (202612100001, true);
```

Hanya lakukan ini bila ketiga migrasi memang sudah diterapkan seluruhnya.

## 3. Frontend

| Variabel | Nilai | Catatan |
|---|---|---|
| `API_URL` | `https://<domain-api>` | dibaca saat **build** (rewrite), jadi isi sebelum deploy dan deploy ulang bila berubah |

Vercel: *Root Directory* = `frontend`. Kontainer: `docker build --build-arg API_URL=https://<domain-api> -t belio-frontend ./frontend`.

## 4. Data demo (sekali saja)

```
docker run --rm -e DATABASE_URL=... -e SEED_PASSWORD="<sandi demo yang kuat>" --entrypoint /seed belio-api
```

Seed aman diulang: bila data demo sudah ada, dilewati. Pada situs publik selalu isi `SEED_PASSWORD` dengan nilai kuat.

## 5. Verifikasi setelah deploy

- [ ] `GET <api>/healthz` mengembalikan `ok`, dan log kontainer memuat `migrasi: menerapkan /migrations`.
- [ ] Daftar akun baru, lalu masuk (dengan `EXPOSE_VERIFICATION_TOKEN=true` tombol verifikasi muncul di halaman daftar).
- [ ] Keranjang, checkout, dan pesanan berjalan; cookie `belio_session` bertanda `Secure` dan `HttpOnly`.
- [ ] Lighthouse (mode seluler, jendela Incognito) pada halaman publik; simpan hasil di `docs/lighthouse/skor-deploy.md`.

## 6. Mengubah skema

1. `goose -dir backend/migrations create <nama> sql`, isi bagian `Up` dan `Down`.
2. Jalankan `sqlc generate` di `backend/` bila kueri atau skema berubah.
3. Push. CI menguji up, down, up pada basis data kosong; deploy berikutnya menerapkan migrasi otomatis.

Jangan mengedit migrasi yang sudah diterapkan di produksi; buat migrasi baru.

## 7. Rollback dan masalah umum

- **Rollback aplikasi:** deploy ulang image sebelumnya. Migrasi tidak ikut mundur; buat migrasi perbaikan ke depan.
- **Kontainer API berhenti saat start:** baca log `goose`. Penyebab umum: `DATABASE_URL` salah, atau basis data lama belum ditandai (lihat di atas).
- **Semua halaman gagal memuat data:** `API_URL` frontend salah atau kosong saat build.
- **Login berhasil tapi langsung keluar:** `COOKIE_SECURE=true` tetapi diakses lewat HTTP, atau `FRONTEND_ORIGIN` tidak sama persis dengan origin di peramban.
- **Terlalu banyak koneksi (Neon gratis):** pakai URL pooled untuk `DATABASE_URL`.
