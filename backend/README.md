# Backend Go

REST API Go (net/http + chi, PostgreSQL, migrasi goose, sqlc). Frontend Next.js (`../frontend`) hanya memanggil API ini. Gambaran seluruh repo ada di `../README.md`.

## Status penyimpanan

Semua 9 concept kini memakai PostgreSQL (Neon) saat `cmd/api` berjalan. Tidak ada state di memori, jadi restart (mis. Railway) tidak menghilangkan data.

| Concept | Penyimpanan | Catatan |
|---|---|---|
| authentication, cart, product, order | PostgreSQL | Checkout dan pembatalan satu transaksi (`syncs/orders_tx.go`) |
| notification, review, promotion (+ preferensi), community, sellerverification | PostgreSQL | `postgres.go` per paket; versi memori tetap ada untuk tes unit |

- `syncs.NewPostgresConcepts` merakit semuanya; `cmd/api/main.go` memakainya.
- Seed demo dijalankan terpisah: `SEED_PASSWORD=... go run ./cmd/seed` (di kontainer: `/seed`). Aman dijalankan berulang: bila data sudah ada (CONFLICT) dilewati.
- `BackfillMemberships` dijalankan saat start: pengguna terverifikasi yang domain emailnya cocok dengan komunitas tetapi belum anggota otomatis bergabung. Idempoten.
- Promosi: baris `PromotionSetting` dikunci saat memohon slot, jadi dua permohonan serentak tidak melampaui batas slot.
- Ulasan ganda dicegah indeks unik `purchasedItemId`; pengajuan verifikasi ganda dicegah kunci advisory per penjual.

## Menjalankan

```bash
cd backend
go vet ./... && go test -p 1 -race -cover ./...
# Tes integrasi PostgreSQL (syncs dan api; menghapus skema public: pakai basis data khusus tes yang namanya memuat "test"):
DATABASE_URL_TEST='postgres://postgres:postgres@localhost:5432/belio_test?sslmode=disable' go test -p 1 -race ./...
```

## Migrasi (goose)

Berkas di `migrations/` memakai format goose (`-- +goose Up` / `-- +goose Down`). Jangan mengubah migrasi yang sudah diterapkan di produksi; buat berkas baru (`goose -dir migrations create nama sql`).

- **Otomatis saat deploy:** image menjalankan `docker-entrypoint.sh`, yang memanggil `goose up` lalu `exec /api`. Bila migrasi gagal, kontainer berhenti dan deploy gagal. Matikan dengan `RUN_MIGRATIONS=false` untuk replika tambahan (jalankan migrasi sekali dari satu instans atau job terpisah, karena goose CLI tidak mengunci antar-proses).
- **Lokal:** `goose -dir migrations postgres "$DATABASE_URL" up`.
- **CI:** langkah "Uji migrasi goose" menjalankan up, down-to 0, lalu up lagi pada basis data kosong, dan membangun image.

## Menjalankan

```bash
cd backend
go vet ./... && go test -race -cover ./...
```

## sqlc (C1)

SQL ditulis di `internal/db/queries/*.sql`; kode Go dihasilkan ke `internal/db` oleh sqlc dari migrasi goose.

```
cd backend && sqlc generate   # setelah mengubah migrasi atau berkas .sql
```

Hasil generate di-commit. CI menjalankan `sqlc diff` dan gagal bila hasilnya belum diperbarui. Concept memakai `dbq "belio/internal/db"`; handler API dilarang mengimpornya (depguard `api-no-db`). Status migrasi: kueri semua concept sudah ditulis di `internal/db/queries/` (9 berkas, 127 kueri). Kode Go yang memakainya baru ada di concept `notification`; delapan concept lain masih memakai SQL tulisan tangan di `postgres.go` sampai dipindahkan satu per satu.

Catatan teknis:
- Parameter larik (`= ANY(@ids::text[])`) dihasilkan sqlc dengan `pq.Array`, jadi `github.com/lib/pq` perlu masuk `go.mod` (`go mod tidy`). Driver tetap pgx stdlib.
- Kueri yang dulu disusun dinamis (`SearchProducts`, daftar pesanan, daftar ulasan) kini bentuk statis dengan filter opsional `sqlc.narg`.
- Transaksi memakai `queries.WithTx(tx)`.
