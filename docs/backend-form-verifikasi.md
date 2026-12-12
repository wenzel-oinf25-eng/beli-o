# Backend form verifikasi penjual lengkap

Menambah backend Go yang dibutuhkan form verifikasi di UI (nama toko, pemilik, WhatsApp, foto identitas, alasan, rating toko).
Semua perubahan ada di `backend/`; frontend hanya perlu memanggil kontrak di bawah.

## Kontrak API (prefiks `/api/v1`)

### `POST /seller/verification` (SELLER, 5 per menit per IP, diatur `VerificationPerMinute`)

Dua bentuk badan permintaan:

| Content-Type | Isi | Keterangan |
| --- | --- | --- |
| `multipart/form-data` (form lengkap) | `storeName` 3–80, `ownerName` 3–80, `phone` (`08…`, `62…`, `+62…`), `idType` `KTM` atau `KTP`, `reason` 20–500, `idPhoto` (wajib), `storePhoto` (opsional) | Foto JPG/PNG/WebP, maks. 4 MB per foto. Jenis diperiksa dari isi berkas (magic bytes), bukan dari `Content-Type` klien. |
| `application/json` | `{"evidenceUrl": "https://..."}` | Bentuk lama tetap diterima. |

Respons: `201 {"data":{"id"}}`; `400` isian atau foto tidak valid; `403` bukan penjual; `409` sudah ada pengajuan PENDING atau APPROVED; `429` terlalu sering.
Foto dan pengajuan disimpan dalam satu transaksi: bila gagal, tidak ada foto yatim.

### `GET /verifications/documents/{id}` (SELLER atau ADMIN)

Mengembalikan gambar (`Content-Type` sesuai isi, `Cache-Control: private, no-store`, `X-Content-Type-Options: nosniff`).
Admin boleh membuka semua; penjual hanya miliknya. `401` tanpa login, `403` pembeli, `404` bukan pemilik atau tidak ada (404, bukan 403, agar keberadaan dokumen tidak bocor).
Karena memakai cookie sesi, `<img src>` di origin yang sama bisa langsung memakainya (lewat rewrite `/api/v1/*` Next.js).

### `GET /admin/verifications?status=&email=` (ADMIN)

Tiap baris kini memuat (field baru bersifat tambahan, field lama tidak berubah):

`storeName, ownerName, phone, idType, reason, idPhotoUrl, storePhotoUrl` (kosong pada pengajuan lama berupa tautan),
`sellerName, sellerEmail, productCount` (produk ACTIVE), `storeRating {avg, count}` (rata-rata tertimbang semua ulasan produk penjual itu).
`email` menyaring potongan email tanpa membedakan huruf besar/kecil. Akun yang sudah dihapus dilewati.

### `GET /products` (publik)

Item katalog kini memuat `sellerName` dan `sellerRating {avg, count}` (dipakai tampilan moderasi admin dan kartu toko).

### `GET /seller/verification`

Tidak berubah (`{status}`). Rating toko untuk ditampilkan baca-saja di form penjual diambil dari `GET /seller/stats` (`rating`).

## Perubahan skema (migrasi goose)

- `202612110001_verification_form.sql`: tabel `VerificationDocument(id, sellerId, contentType, data BYTEA, createdAt)`; kolom baru di `SellerVerification`: `storeName, ownerName, phone, idType, reason, idDocumentId, storeDocumentId` (semua nullable agar baris lama tetap valid). `evidenceUrl` tetap NOT NULL dan berisi `/api/v1/verifications/documents/{id}` untuk pengajuan form.
- `202612110002_more_categories_communities.sql`: data saja. 21 kategori dan 25 kampus beserta domain emailnya, `ON CONFLICT DO NOTHING` sehingga aman diulang. Dipindah dari migrasi Prisma `20261211000000_more_categories` dan `20261211010000_campus_communities`.

## Perubahan concept dan sync

- `SellerVerification` (B4): state tambahan `Document` dan isian form pada `Request`; aksi baru `submitForm`, `document`, `removeDocuments`. `submit(seller, evidenceUrl)` tidak berubah.
  - `submitForm` requires: isian valid; foto identitas ada; tidak ada pengajuan PENDING atau APPROVED. effects: menambah dokumen dan pengajuan PENDING bersama-sama.
  - `document` requires: dokumen ada. `removeDocuments(seller)`: tanpa syarat.
- Sync baru (B5): `Authentication.deleteAccount` → `SellerVerification.removeDocuments` (foto ikut terhapus saat akun dihapus, minimisasi data).
- `syncs.ListVerifications` menggabungkan `SellerVerification.list` dengan `Authentication.profileOf`, `Product.listBySeller`, dan `Review.ratingSummary`; `syncs.SellerInfoOf` dipakai katalog. Concept tidak saling mengimpor (aturan depguard tetap terpenuhi).
- `Community.joinByDomain` dan `matchesDomain` kini juga cocok untuk subdomain (`student.ukwms.ac.id` cocok dengan `ukwms.ac.id`; yang terpanjang menang; `notukwms.ac.id` tidak cocok).
- `Product.addCategory` di PostgreSQL idempoten (nama sama dipakai ulang), supaya `seed` tidak bentrok dengan kategori dari migrasi. Nama kategori seed disamakan: `Fesyen`, `Perlengkapan kos`.

## Keamanan dan privasi

- Foto identitas hanya di PostgreSQL, tidak di penyimpanan publik. Disarankan menerima KTM; bila KTP, UI meminta NIK dan alamat ditutup.
- Foto tidak masuk cache (`no-store`), tidak bisa diakses pembeli atau penjual lain, dan dihapus saat akun dihapus.
- Ukuran dibatasi 4 MB per foto dan 9 MB per permintaan (`MaxBytesReader`). Satu foto 4 MB di Neon gratis memakan kuota; pantau ukuran tabel `VerificationDocument`.

## Pengujian

- `sellerverification_test.go`: `TestSubmitForm` (validasi, foto wajib, konflik, penyimpanan, hapus dokumen per penjual).
- `internal/api/verification_form_test.go`: form valid dan tidak valid (isi bukan gambar, >4 MB, telepon, alasan, jenis identitas), akses foto (admin, pemilik, pembeli, tamu, penjual lain), filter email, info penjual di katalog, hapus akun menghapus foto, batas laju.
- `internal/syncs/postgres_integration_test.go`: `TestPostgresVerificationForm` (transaksi, tidak ada foto yatim, bertahan setelah restart, hapus akun) dan `TestPostgresCommunitySubdomainAndSeededCampuses` (butuh `DATABASE_URL_TEST`).


---

## Pembaruan: integrasi UI terbaru (form NIK + KTP, chat, unggah, kampus)

UI terbaru memakai empat hal yang belum ada di backend Go. Semuanya ditambahkan tanpa mengubah frontend.

### 1. Form verifikasi versi UI (`belio-verif:v1:` + JSON)

UI mengirim `POST /seller/verification` dengan JSON `{"evidenceUrl": "belio-verif:v1:{...}"}` (nama toko, pemilik, NIK 16 digit, `ktpUrl`, `shopPhotoUrl`, WhatsApp, kategori, deskripsi, alasan, rating). Sebelumnya ditolak karena `evidenceUrl` wajib URL maksimal 500 karakter.
Kini bukti berawalan `belio-verif:v1:` diterima sampai 4000 karakter dan **divalidasi di server** (`sellerverification.ValidateEvidence`): nama toko dan pemilik 1–80, NIK tepat 16 digit, `ktpUrl` dan `shopPhotoUrl` hanya http(s), WhatsApp `08…/62…/+62…`, alasan 20–500. Tautan biasa dan bentuk multipart dari pembaruan sebelumnya tetap diterima.

### 2. Chat pembeli-penjual (concept baru `Chat`)

| Method | Path | Peran | Keterangan |
| --- | --- | --- | --- |
| GET | `/chat` | BUYER, SELLER | `{items:[{with,name,last:{body,mine,createdAt},unread}], unread}` |
| GET | `/chat/unread` | BUYER, SELLER | `{unread}` |
| GET | `/chat/{id}` | BUYER, SELLER | `{with:{id,name}, items:[{id,body,mine,createdAt}]}`; membuka menandai pesan lawan terbaca |
| POST | `/chat/{id}` | BUYER, SELLER | `{body}` 1–1000; 201 `{id}`; 429 setelah 30 per menit |

`{id}` adalah id lawan bicara. Lawan harus berperan kebalikan (400 bila tidak), tidak ada (404), penjual tidak boleh memulai (403).
Tabel `ChatMessage` (migrasi `202612110003_chat.sql`). Pesan ikut terhapus saat akun dihapus (sync baru, B5).

### 3. Unggah gambar (concept baru `Upload`)

`POST /uploads` (SELLER, ADMIN; 20 per menit) menerima `multipart/form-data` field `file` (JPG/PNG/WebP, maks. 4 MB, isi diperiksa) dan field opsional `purpose` = `public` (bawaan) atau `private`.
Respons 201 memuat `url` absolut di tingkat atas (kompatibel dengan klien unggah UI) dan juga di `data`.
`GET /uploads/{id}`: `public` bisa dibaca siapa saja dengan cache panjang; `private` hanya pemilik dan admin (selain itu 404, tanpa cache). Tabel `UploadedImage` (migrasi `202612110004_uploaded_image.sql`); berkas ikut terhapus saat akun dihapus.

Catatan untuk frontend:
- UI saat ini memanggil `/api/uploads` tanpa `purpose`, jadi foto KTP juga bersifat publik (tidak bisa ditebak, tetapi siapa pun yang punya tautannya bisa membuka). Cukup tambahkan `fd.append("purpose", "private")` pada unggahan KTP di `verification-form.tsx` agar KTP hanya terbuka untuk pemilik dan admin.
- Klien unggah UI membaca `error` sebagai teks, sedangkan Go mengirim `error` sebagai objek; sesuaikan bila ingin pesan galatnya tampil.
- URL gambar memakai `FrontendOrigin`; tambahkan host itu ke `images.remotePatterns` Next.js bila `SafeImage` mengoptimalkan gambar.

### 4. Kampus di katalog

`GET /products` dan `GET /products/{id}` kini memuat `campus: {name, location}` (komunitas pertama penjual) atau `null`, dipakai tag kampus di tampilan admin dan katalog.

### Privasi (perlu keputusan tim)

Form UI terbaru meminta NIK 16 digit dan foto KTP. NIK tersimpan sebagai teks biasa di kolom `evidenceUrl` dan terlihat admin. Itu data pribadi sensitif; pertimbangkan: (a) cukup foto KTM atau KTP dengan NIK ditutup, (b) bila NIK tetap dikumpulkan, hapus atau samarkan setelah pengajuan diputuskan, (c) pakai `purpose=private` untuk fotonya.

### Pengujian tambahan

`internal/concepts/chat`, `internal/concepts/upload`, `TestValidateEvidence`, `internal/api/chat_upload_test.go` (chat, unggah, bukti UI > 500 karakter, campus), dan `TestPostgresChatAndUpload`.
