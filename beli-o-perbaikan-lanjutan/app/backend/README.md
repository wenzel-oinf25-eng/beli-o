# Backend Go (migrasi bertahap dari Next.js + Prisma)

Menurut dokumen tugas, backend harus berupa REST API Go (net/http + chi, PostgreSQL lewat pgx dan sqlc, migrasi goose) dan frontend Next.js yang hanya memanggil API itu.

## Sudah ada (langkah 1)

- `internal/errs`: kode galat concept dan pemetaan ke status HTTP.
- `internal/concepts/*`: **9 paket concept** (cart, community, review, notification, promotion yang sudah memuat preferensi, sellerverification, authentication, product, order) dengan aksi, `requires`, dan `effects` yang sama dengan versi TypeScript. Penyimpanan masih di memori.
- Tes tabel per klausa (`go test -race -cover ./...`): cakupan 94 sampai 100% per paket.
- `internal/concepts/arch_test.go`: aturan C2, concept tidak boleh mengimpor concept lain, syncs, api, atau integrations.
- Hash kata sandi memakai PBKDF2 dari pustaka standar Go 1.24.

## Belum ada (langkah berikutnya, urut)

1. (Selesai) Concept `order`, `product`, dan paket `internal/syncs` (S01..S37, cakupan 86%). Berbeda dari versi TypeScript, cascade dijalankan lewat metode eksplisit pada `App` (tanpa bus kejadian); rute API wajib memakai `App`, bukan concept langsung.
2. Penyimpanan PostgreSQL (tertahan: modul pgx/sqlc/goose tidak bisa diunduh di sandbox, jadi belum ada yang dikompilasi): migrasi goose dari `prisma/migrations`, query sqlc per concept, ganti penyimpanan memori.
3. Lapisan API `internal/api` dengan chi: validasi, middleware sesi (cookie HttpOnly), otorisasi peran, rate limit, header keamanan, batas ukuran body, `/healthz`, CORS.
4. Berkas OpenAPI di `docs/` dan tes integrasi `httptest` terhadap PostgreSQL.
5. Ganti PBKDF2 ke argon2id (`golang.org/x/crypto`), pasang `golangci-lint` dengan aturan `depguard`.
6. Frontend Next.js memanggil API Go (ubah semua route handler Next.js menjadi proxy atau panggilan langsung).
7. Dockerfile untuk API, CI Go penuh, deploy.

## Menjalankan

```bash
cd backend
go vet ./... && go test -race -cover ./...
```
