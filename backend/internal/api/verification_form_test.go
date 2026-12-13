package api

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

var (
	pngBytes = append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, bytes.Repeat([]byte{1}, 64)...)
	jpgBytes = append([]byte{0xff, 0xd8, 0xff, 0xe0}, bytes.Repeat([]byte{2}, 64)...)
)

type part struct {
	field, filename string
	data            []byte
}

// postForm mengirim multipart ke /seller/verification seperti form di peramban.
func postForm(c *client, fields map[string]string, files ...part) (int, map[string]any) {
	c.t.Helper()
	return postMultipart(c, "/api/v1/seller/verification", fields, files...)
}

func postMultipart(c *client, path string, fields map[string]string, files ...part) (int, map[string]any) {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	for _, f := range files {
		w, _ := mw.CreateFormFile(f.field, f.filename)
		_, _ = w.Write(f.data)
	}
	_ = mw.Close()
	code, body, _ := c.do("POST", path, buf.String(), [2]string{"Content-Type", mw.FormDataContentType()})
	return code, body
}

func rawGet(c *client, path string) (int, string, []byte, http.Header) {
	c.t.Helper()
	resp, err := c.hc.Get(c.base + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), b, resp.Header
}

func validForm() map[string]string {
	return map[string]string{"storeName": "Toko Sari", "ownerName": "Sari Dewi", "phone": "081234567890", "idType": "KTM",
		"reason": "Saya menjual buku dan perlengkapan kuliah bekas di kampus."}
}

func TestVerificationForm(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.VerificationPerMinute = 100 })
	guest, bima, sari, rudi, admin := newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv)
	bima.login("bima@kampus.ac.id")
	sari.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	_ = rudi

	t.Run("requires_valid_form_and_real_image", func(t *testing.T) {
		code, _ := postForm(sari, validForm())
		expect(t, code, 400, "tanpa foto identitas")
		code, _ = postForm(sari, validForm(), part{"idPhoto", "ktm.png", []byte("<html>bukan gambar</html>")})
		expect(t, code, 400, "isi bukan gambar walau berekstensi png")
		bad := validForm()
		bad["phone"] = "12345"
		code, _ = postForm(sari, bad, part{"idPhoto", "ktm.png", pngBytes})
		expect(t, code, 400, "nomor tidak valid")
		bad = validForm()
		bad["reason"] = "terlalu pendek"
		code, _ = postForm(sari, bad, part{"idPhoto", "ktm.png", pngBytes})
		expect(t, code, 400, "alasan pendek")
		bad = validForm()
		bad["idType"] = "SIM"
		code, _ = postForm(sari, bad, part{"idPhoto", "ktm.png", pngBytes})
		expect(t, code, 400, "jenis identitas salah")
		code, _ = postForm(sari, validForm(), part{"idPhoto", "besar.png", append(append([]byte{}, pngBytes...), bytes.Repeat([]byte{0}, 5<<20)...)})
		expect(t, code, 400, "lebih dari 4 MB")
		code, _ = postForm(bima, validForm(), part{"idPhoto", "ktm.png", pngBytes})
		expect(t, code, 403, "pembeli mengajukan")
		_, body, _ := admin.do("GET", "/api/v1/admin/verifications", nil)
		if n := len(items(get(body, "data"))); n != 0 {
			t.Fatalf("pengajuan gagal tidak boleh tersimpan, ada %d", n)
		}
	})

	var vid, idURL, storeURL string
	t.Run("effects_stores_form_and_photos_then_conflict_on_second_submit", func(t *testing.T) {
		code, body := postForm(sari, validForm(), part{"idPhoto", "ktm.png", pngBytes}, part{"storePhoto", "toko.jpg", jpgBytes})
		expect(t, code, 201, "kirim form")
		vid = str(get(body, "data", "id"))
		code, _ = postForm(sari, validForm(), part{"idPhoto", "ktm.png", pngBytes})
		expect(t, code, 409, "ajukan lagi saat PENDING")
		_, body, _ = sari.do("GET", "/api/v1/seller/verification", nil)
		if str(get(body, "data", "status")) != "PENDING" {
			t.Fatalf("status = %v", body)
		}
		_, body, _ = admin.do("GET", "/api/v1/admin/verifications?status=PENDING", nil)
		row := items(get(body, "data"))[0].(map[string]any)
		if str(row["storeName"]) != "Toko Sari" || str(row["ownerName"]) != "Sari Dewi" || str(row["idType"]) != "KTM" || str(row["sellerName"]) == "" || str(row["sellerEmail"]) != "sari@kampus.ac.id" {
			t.Fatalf("baris admin = %v", row)
		}
		if _, ok := row["storeRating"].(map[string]any); !ok || row["productCount"] == nil {
			t.Fatalf("rating toko dan jumlah produk wajib ada: %v", row)
		}
		idURL, storeURL = str(row["idPhotoUrl"]), str(row["storePhotoUrl"])
		if !strings.HasPrefix(idURL, "/api/v1/verifications/documents/") || storeURL == "" {
			t.Fatalf("url foto = %q, %q", idURL, storeURL)
		}
	})

	t.Run("requires_admin_or_owner_to_read_photo", func(t *testing.T) {
		code, ct, data, hdr := rawGet(admin, idURL)
		expect(t, code, 200, "admin membaca")
		if ct != "image/png" || !bytes.Equal(data, pngBytes) || !strings.Contains(hdr.Get("Cache-Control"), "no-store") || hdr.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("respons foto: %s %v", ct, hdr)
		}
		code, ct, _, _ = rawGet(sari, storeURL)
		expect(t, code, 200, "pemilik membaca foto toko")
		if ct != "image/jpeg" {
			t.Fatalf("jenis = %s", ct)
		}
		code, _, _, _ = rawGet(bima, idURL)
		expect(t, code, 403, "pembeli")
		code, _, _, _ = rawGet(guest, idURL)
		expect(t, code, 401, "tanpa login")
		other := newClient(t, srv)
		other.login("rudi@kampus.ac.id")
		code, _, _, _ = rawGet(other, idURL)
		expect(t, code, 404, "penjual lain")
		code, _, _, _ = rawGet(admin, "/api/v1/verifications/documents/tidak-ada")
		expect(t, code, 404, "id tidak ada")
	})

	t.Run("filter_by_email_and_status", func(t *testing.T) {
		_, body, _ := admin.do("GET", "/api/v1/admin/verifications?email=SARI@", nil)
		if len(items(get(body, "data"))) != 1 {
			t.Fatalf("filter email cocok = %v", body)
		}
		_, body, _ = admin.do("GET", "/api/v1/admin/verifications?email=rudi", nil)
		if len(items(get(body, "data"))) != 0 {
			t.Fatalf("filter email tak cocok = %v", body)
		}
		code, _, _ := sari.do("GET", "/api/v1/admin/verifications", nil)
		expect(t, code, 403, "penjual membaca antrean")
	})

	t.Run("effects_approve_marks_verified_and_catalog_shows_seller_info", func(t *testing.T) {
		code, _, _ := admin.do("POST", "/api/v1/admin/verifications/"+vid+"/approve", nil)
		expect(t, code, 204, "setujui")
		_, body, _ := guest.do("GET", "/api/v1/products?q=lampu", nil)
		p := items(get(body, "data"))[0].(map[string]any)
		if str(p["sellerName"]) == "" {
			t.Fatalf("sellerName kosong: %v", p)
		}
		if _, ok := p["sellerRating"].(map[string]any); !ok {
			t.Fatalf("sellerRating kosong: %v", p)
		}
	})

	t.Run("legacy_json_evidence_url_still_accepted", func(t *testing.T) {
		rudi.login("rudi@kampus.ac.id")
		code, _, _ := rudi.do("POST", "/api/v1/seller/verification", map[string]string{"evidenceUrl": "https://bukti.example/ktm.jpg"})
		expect(t, code, 201, "tautan lama")
	})

	t.Run("effects_account_deletion_removes_photos", func(t *testing.T) {
		code, _, _ := sari.do("DELETE", "/api/v1/account", map[string]string{"password": pw})
		expect(t, code, 204, "hapus akun")
		code, _, _, _ = rawGet(admin, idURL)
		expect(t, code, 404, "foto ikut terhapus")
	})
}

func TestVerificationFormRateLimit(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.VerificationPerMinute = 2 })
	sari := newClient(t, srv)
	sari.login("sari@kampus.ac.id")
	var last int
	for i := 0; i < 3; i++ {
		last, _ = postForm(sari, validForm())
	}
	expect(t, last, 429, "percobaan ketiga dalam semenit")
}

func TestVerificationNIK(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.VerificationPerMinute = 100 })
	sari, admin := newClient(t, srv), newClient(t, srv)
	sari.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	t.Run("requires_nik_for_ktp_and_stores_it_for_admin_only", func(t *testing.T) {
		ktp := validForm()
		ktp["idType"] = "KTP"
		code, _ := postForm(sari, ktp, part{"idPhoto", "ktp.png", pngBytes})
		expect(t, code, 400, "KTP tanpa NIK")
		ktp["nik"] = "12345"
		code, _ = postForm(sari, ktp, part{"idPhoto", "ktp.png", pngBytes})
		expect(t, code, 400, "NIK bukan 16 digit")
		ktp["nik"] = "3578123456789012"
		ktp["category"], ktp["shopDesc"] = "Buku bekas", "Buku kuliah semester 1 sampai 4."
		code, _ = postForm(sari, ktp, part{"idPhoto", "ktp.png", pngBytes})
		expect(t, code, 201, "KTP dengan NIK")
		_, body, _ := admin.do("GET", "/api/v1/admin/verifications?status=PENDING", nil)
		row := items(get(body, "data"))[0].(map[string]any)
		if str(row["nik"]) != "3578123456789012" || str(row["category"]) != "Buku bekas" || str(row["shopDesc"]) == "" || str(row["idType"]) != "KTP" {
			t.Fatalf("baris admin = %v", row)
		}
		if strings.Contains(str(row["evidenceUrl"]), "3578123456789012") {
			t.Fatal("NIK tidak boleh ada di evidenceUrl")
		}
		_, own, _ := sari.do("GET", "/api/v1/seller/verification", nil)
		if _, leaked := get(own, "data").(map[string]any)["nik"]; leaked {
			t.Fatalf("NIK bocor ke penjual: %v", own)
		}
		code, _, _ = sari.do("POST", "/api/v1/seller/verification", map[string]string{"evidenceUrl": "belio-verif:v1:{}"})
		expect(t, code, 400, "kemasan JSON lama tidak diterima lagi")
		// Bersihkan agar subtes berikutnya mulai dari nol.
		rid := str(row["id"])
		code, _, _ = admin.do("POST", "/api/v1/admin/verifications/"+rid+"/reject", map[string]string{"reason": "uji"})
		expect(t, code, 204, "tolak")
	})
}
