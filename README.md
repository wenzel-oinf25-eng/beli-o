# Beli-O

Marketplace komunitas kampus. Monorepo dengan dua bagian yang dipisahkan tegas:

- **`backend/`** — REST API Go (`net/http` + chi), PostgreSQL, migrasi goose, sqlc. Semua aturan bisnis dan seluruh akses basis data ada di sini.
- **`frontend/`** — Next.js (App Router) + TypeScript. Hanya presentasi: tidak punya akses basis data, semua data lewat `/api/v1` ke API Go.

```
Peramban ──► Next.js (:3000) ──/api/v1/*──► API Go (:8080) ──► PostgreSQL
                  (rewrite di next.config.ts; cookie sesi HttpOnly milik API Go berlaku di origin Next.js)
```

## Mulai cepat (Docker)

```bash
docker compose up --build
```

Urutannya: `db` → `api` (menerapkan migrasi goose, lalu start) → `seed` (data demo, aman diulang) dan `app`. Buka http://localhost:3000.

Akun demo (kata sandi `SEED_PASSWORD`, bawaan lokal `demo-lokal-12345`, ubah lewat `SEED_PASSWORD=... docker compose up`):

| Peran | Email |
|---|---|
| Admin | `admin@belio.test` |
| Penjual | `sari@kampus.ac.id`, `rudi@kampus.ac.id` |
| Pembeli | `bima@kampus.ac.id`, `citra@kampus.ac.id` |

Email verifikasi belum dikirim; pada mode demo (`EXPOSE_VERIFICATION_TOKEN=true`) halaman daftar menampilkan tombol "Verifikasi sekarang".

## Pengembangan tanpa Docker

```bash
# Terminal 1: API Go (butuh PostgreSQL; salin backend/.env.example dan isi)
cd backend
goose -dir migrations postgres "$DATABASE_URL" up
SEED_PASSWORD='kata-sandi-demo' go run ./cmd/seed     # sekali saja, aman diulang
go run ./cmd/api

# Terminal 2: frontend
cd frontend
cp .env.example .env        # API_URL=http://localhost:8080
npm install
npm run dev
```

## Struktur

| Jalur | Isi |
|---|---|
| `backend/cmd/api`, `backend/cmd/seed` | Biner API dan seed data demo |
| `backend/internal/concepts/<nama>` | 9 concept (authentication, community, product, cart, order, promotion, review, sellerverification, notification); concept tidak saling impor |
| `backend/internal/syncs` | Satu-satunya tempat concept digabung, termasuk transaksi checkout dan pembatalan |
| `backend/internal/api` | Rute HTTP, validasi, sesi, CSRF, batas laju |
| `backend/internal/db`, `internal/db/queries` | SQL (sqlc) dan kode hasil generate |
| `backend/migrations` | Migrasi goose |
| `frontend/src/app`, `src/components`, `src/lib` | Halaman, komponen, klien API (`client-api.ts`), i18n |
| `frontend/tests/e2e` | Playwright |
| `docs/` | Dokumen rancangan, API, tes, deployment |

## Perintah

| Perintah | Fungsi |
|---|---|
| `cd backend && go vet ./... && go test -p 1 -race ./...` | Tes backend (tes PostgreSQL dilewati tanpa `DATABASE_URL_TEST`) |
| `cd backend && sqlc generate` | Hasilkan kode dari `internal/db/queries` dan migrasi |
| `cd backend && sh scripts/check-concept-tests.sh` | Periksa jumlah dan penamaan tes per concept |
| `cd frontend && npm run lint` | ESLint; melarang mengimpor Prisma, `pg`, next-auth |
| `cd frontend && npm run typecheck` | TypeScript |
| `cd frontend && npm run test:cov` | Vitest (`src/lib`) dengan cakupan |
| `cd frontend && npm run e2e` | Playwright; butuh tumpukan penuh berjalan (`docker compose up`) dan data seed |

## Variabel lingkungan

- **API Go** (`backend/.env.example`): `DATABASE_URL`, `FRONTEND_ORIGIN`, `COOKIE_SECURE`, `COOKIE_SAMESITE`, `TRUST_PROXY`, `EXPOSE_VERIFICATION_TOKEN`, `RUN_MIGRATIONS`, `AUTH_PER_MINUTE`, `PORT`. `SEED_PASSWORD` hanya dibaca oleh `cmd/seed`.
- **Frontend** (`frontend/.env.example`): `API_URL`, dibaca saat build.

Panduan lengkap produksi ada di `docs/deployment.md`.

## Tes

- **Unit concept:** tiap concept punya minimal 5 fungsi tes dengan subtes `requires_...` dan `effects_...`, dijaga `scripts/check-concept-tests.sh`.
- **Integrasi:** tes `internal/syncs` dan `internal/api/api_postgres_test.go` berjalan di atas PostgreSQL asli dengan migrasi goose. Set `DATABASE_URL_TEST` ke basis data khusus tes (namanya wajib memuat `test`; tes **menghapus skema `public`**):

  ```bash
  cd backend
  DATABASE_URL_TEST='postgres://postgres:postgres@localhost:5432/belio_test?sslmode=disable' go test -p 1 -race ./...
  ```

  `-p 1` wajib karena paket `api` dan `syncs` memakai basis data yang sama.
- **E2E:** Playwright berjalan terhadap Next.js yang meneruskan ke API Go. CI menjalankannya lewat `docker compose` (`.github/workflows/compose.yml`).
- Rencana tes dan pemetaan ke persyaratan: `docs/test-plan.md`.

### Ringkasan cakupan

Angka terbaru dihasilkan CI pada setiap push dan tampil di **ringkasan job** (tab *Summary* pada run GitHub Actions); berkas mentahnya diunggah sebagai artifact `backend-coverage` dan `coverage`. Ambang backend 80% total (CI gagal di bawahnya). Untuk menghitung secara lokal:

```bash
cd backend
DATABASE_URL_TEST=... go test -p 1 -coverpkg=./internal/concepts/...,./internal/syncs/...,./internal/api/... -coverprofile=cover.out ./internal/...
go tool cover -func=cover.out | tail -1     # total
sh scripts/coverage-summary.sh              # per paket, format Markdown
cd ../frontend && npm run test:cov          # cakupan src/lib
```

## CI

| Workflow | Isi |
|---|---|
| `backend.yml` | golangci-lint, `sqlc diff`, `go vet`, uji migrasi (up, down, up), pemeriksaan tes per concept, `go test -race` dengan cakupan 80%, build image, `govulncheck` |
| `ci.yml` | Frontend: lint, tipe, Vitest, build, `npm audit` |
| `compose.yml` | `docker compose up`, uji asap, lalu Playwright terhadap tumpukan penuh |

## Dokumen

Di `docs/`: `api-table.md`, `permission-table.md`, `architecture.md`, `concepts-8.md`, `table-concept-map.md`, `style-guide.md`, `test-plan.md`, `deployment.md`, `design-change-log.md`, `openapi.json`, `erd.md`, `lighthouse/`, `usability/`, `pembagian-tugas.md`, `ai-log.md`, `ai-use-report.md`.

> Beberapa dokumen perancangan lama (`architecture.md`, `table-concept-map.md`, `pembagian-tugas.md`, `erd.md`) ditulis saat aplikasi masih Next.js + Prisma dan menyebut `src/concepts`, `prisma/`. Isi concept dan aturan bisnisnya masih berlaku, tetapi lokasi kode dan skemanya sekarang di `backend/` (lihat tabel struktur di atas dan `backend/migrations`).

## Tautan dan tim

- Aplikasi (frontend): https://beli-o.vercel.app
- API Go: diisi setelah layanan dideploy (lihat `docs/deployment.md`); health check `GET /healthz`
- Anggota dan peran: `docs/pembagian-tugas.md`
