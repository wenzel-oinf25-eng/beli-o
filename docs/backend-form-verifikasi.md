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

### 1. Form verifikasi: NIK dan foto KTP di PostgreSQL

Form UI mengirim `multipart/form-data` ke `POST /seller/verification` dengan field `storeName, ownerName, phone, idType (KTP|KTM, bawaan KTP), nik, category, shopDesc, reason` serta berkas `idPhoto` (wajib) dan `storePhoto` (opsional). Aturan di server (`sellerverification`): NIK wajib tepat 16 digit bila `idType=KTP`, `category` maksimal 80, `shopDesc` maksimal 500, WhatsApp `08…/62…/+62…` (spasi dan tanda hubung dibuang).

- NIK disimpan di kolom `SellerVerification.nik` (migrasi `202612120001_verification_nik.sql`, bersama `category` dan `shopDesc`). NIK hanya muncul di `GET /admin/verifications`; `GET /seller/verification` hanya mengembalikan `{status}`.
- Foto KTP disimpan sebagai BYTEA di `VerificationDocument` (privat, hanya pemilik dan admin, `Cache-Control: no-store`). Tidak ada Vercel Blob dan tidak ada data identitas di `evidenceUrl`.
- Kemasan lama `belio-verif:v1:` (JSON di `evidenceUrl`) dihapus. JSON `{"evidenceUrl": "https://..."}` biasa masih diterima untuk pengajuan lama.
- Rating toko dihitung server dari ulasan (`storeRating`), bukan isian penjual.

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
- Foto KTP tidak lewat endpoint ini; ia dikirim multipart langsung ke `/seller/verification` dan disimpan privat. Unggahan ini hanya dipakai untuk gambar produk (public).
- Klien unggah UI membaca `error` sebagai teks, sedangkan Go mengirim `error` sebagai objek; sesuaikan bila ingin pesan galatnya tampil.
- URL gambar memakai `FrontendOrigin`; tambahkan host itu ke `images.remotePatterns` Next.js bila `SafeImage` mengoptimalkan gambar.

### 4. Kampus di katalog

`GET /products` dan `GET /products/{id}` kini memuat `campus: {name, location}` (komunitas pertama penjual) atau `null`, dipakai tag kampus di tampilan admin dan katalog.

### Privasi (perlu keputusan tim)

Form UI terbaru meminta NIK 16 digit dan foto KTP. NIK tersimpan sebagai teks biasa di kolom `SellerVerification.nik` dan hanya terlihat admin; foto KTP tersimpan privat di PostgreSQL. Itu data pribadi sensitif; pertimbangkan: (a) cukup foto KTM, (b) bila NIK tetap dikumpulkan, hapus atau samarkan kolom `nik` dan foto setelah pengajuan diputuskan, (c) enkripsi kolom atau disk database.

### Pengujian tambahan

`internal/concepts/chat`, `internal/concepts/upload`, `TestValidateEvidence`, `internal/api/chat_upload_test.go` (chat, unggah, bukti UI > 500 karakter, campus), dan `TestPostgresChatAndUpload`.


## Pembaruan: kanal pembayaran (concept PaymentChannel)

UI terbaru memberi pembeli pilihan bank, dompet, dan paylater saat checkout, dan penjual memilih kanal yang diterima.

- Concept baru `PaymentChannel` (`internal/concepts/paymentchannel`, memori dan PostgreSQL). Tabel `PaymentChannel` (kanal penjual) dan `PaymentSelection` (penyedia pilihan per pesanan) ada di migrasi `202612120002_payment_channels.sql`, yang juga menambah nilai enum `PAYLATER_SIM`. Tabel `Order` dan query sqlc pesanan tidak diubah.
- Katalog penyedia: TRANSFER_SIM (BCA, BRI, BNI, Mandiri), QRIS_SIM (BCA, DANA, GoPay, OVO), PAYLATER_SIM (Shopee PayLater, GoPay Later, Kredivo). Penjual tanpa kanal menerima semuanya; penjual dengan kanal hanya yang terdaftar.
- API: `GET /payment-options` (BUYER, irisan penyedia yang diterima semua penjual di keranjang), `GET` dan `PUT /seller/payment-channels` (SELLER), `GET /sellers/{id}/payment-channels` (BUYER, untuk instruksi bayar). `POST /orders` menerima `paymentMethod` `PAYLATER_SIM` dan `paymentProvider` (wajib untuk non-tunai; 400 bila tak dikenal, 409 bila penjual tak menerima). Respons pesanan memuat `paymentProvider`.
- Sync: `PlaceOrder` memeriksa `Supports` per penjual lalu mencatat penyedia; hapus akun menghapus kanal penjual.
- Perubahan pada file poin7: `order.PaylaterSim` ikut valid di `validatePlace`; empat tes lama yang memesan non-tunai ditambah `PaymentProvider`; `cmd/api/main.go` membaca `GENERAL_PER_MINUTE` dan `WRITE_PER_MINUTE` (hanya untuk E2E).
- Frontend Next.js yang berjalan di Vercel mengakses gambar unggahan dari origin API; isi `UPLOAD_IMAGE_HOST` bila gambar produk disajikan dari host lain.
