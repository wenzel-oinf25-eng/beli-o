# Backend Go (migrasi bertahap dari Next.js + Prisma)

Menurut dokumen tugas, backend harus berupa REST API Go (net/http + chi, PostgreSQL, migrasi goose) dan frontend Next.js yang hanya memanggil API itu.

## Status penyimpanan

Semua 9 concept kini memakai PostgreSQL (Neon) saat `cmd/api` berjalan. Tidak ada state di memori, jadi restart (mis. Railway) tidak menghilangkan data.

| Concept | Penyimpanan | Catatan |
|---|---|---|
| authentication, cart, product, order | PostgreSQL | Checkout dan pembatalan satu transaksi (`syncs/orders_tx.go`) |
| notification, review, promotion (+ preferensi), community, sellerverification | PostgreSQL | `postgres.go` per paket; versi memori tetap ada untuk tes unit |

- `syncs.NewPostgresConcepts` merakit semuanya; `cmd/api/main.go` memakainya.
- Seed demo (`SEED_DEMO=true`) aman dijalankan berulang: bila data sudah ada (CONFLICT) dilewati.
- `BackfillMemberships` dijalankan saat start: pengguna terverifikasi yang domain emailnya cocok dengan komunitas tetapi belum anggota otomatis bergabung. Idempoten.
- Promosi: baris `PromotionSetting` dikunci saat memohon slot, jadi dua permohonan serentak tidak melampaui batas slot.
- Ulasan ganda dicegah indeks unik `purchasedItemId`; pengajuan verifikasi ganda dicegah kunci advisory per penjual.

## Menjalankan

```bash
cd backend
go vet ./... && go test -race -cover ./...
# Tes integrasi PostgreSQL (menghapus skema public: pakai basis data khusus tes yang namanya memuat "test"):
DATABASE_URL_TEST='postgres://postgres:postgres@localhost:5432/belio_test?sslmode=disable' go test -race ./internal/syncs/
```

Migrasi baru: `migrations/202612100001_membership_notification_indexes.sql` (indeks; aman dijalankan ulang). Terapkan dengan goose atau tempel bagian `Up` di SQL editor Neon.

## Menjalankan

```bash
cd backend
go vet ./... && go test -race -cover ./...
```
