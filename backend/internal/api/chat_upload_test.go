package api

import (
	"bytes"
	"strings"
	"testing"

	"belio/internal/concepts/sellerverification"
)

func (c *client) upload(fields map[string]string, file []byte) (int, map[string]any) {
	c.t.Helper()
	var parts []part
	if file != nil {
		parts = append(parts, part{"file", "gambar.png", file})
	}
	var buf bytes.Buffer
	_ = buf
	return postMultipart(c, "/api/v1/uploads", fields, parts...)
}

func TestChat(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.WritePerMinute = 100 })
	guest, bima, sari, admin := newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv)
	bima.login("bima@kampus.ac.id")
	sari.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	_, body, _ := bima.do("GET", "/api/v1/chat", nil)
	_ = body
	sariID := str(get(mustMe(t, sari), "data", "id"))
	bimaID := str(get(mustMe(t, bima), "data", "id"))

	t.Run("requires_login_and_buyer_or_seller_role", func(t *testing.T) {
		code, _, _ := guest.do("GET", "/api/v1/chat", nil)
		expect(t, code, 401, "tamu")
		code, _, _ = admin.do("GET", "/api/v1/chat", nil)
		expect(t, code, 403, "admin")
	})
	t.Run("requires_valid_peer_and_body", func(t *testing.T) {
		code, _, _ := bima.do("POST", "/api/v1/chat/"+bimaID, map[string]string{"body": "halo"})
		expect(t, code, 400, "chat dengan diri sendiri")
		code, _, _ = bima.do("POST", "/api/v1/chat/tidak-ada", map[string]string{"body": "halo"})
		expect(t, code, 404, "lawan bicara tidak ada")
		code, _, _ = bima.do("POST", "/api/v1/chat/"+sariID, map[string]string{"body": "   "})
		expect(t, code, 400, "isi kosong")
		code, _, _ = bima.do("POST", "/api/v1/chat/"+sariID, map[string]string{"body": strings.Repeat("a", 1001)})
		expect(t, code, 400, "isi terlalu panjang")
		code, _, _ = sari.do("POST", "/api/v1/chat/"+bimaID, map[string]string{"body": "duluan"})
		expect(t, code, 403, "penjual memulai")
	})
	t.Run("effects_buyer_starts_seller_replies_unread_and_read", func(t *testing.T) {
		code, _, _ := bima.do("POST", "/api/v1/chat/"+sariID, map[string]string{"body": "  Masih ada?  "})
		expect(t, code, 201, "pembeli mulai")
		_, body, _ := sari.do("GET", "/api/v1/chat/unread", nil)
		if get(body, "data", "unread") != float64(1) {
			t.Fatalf("unread penjual = %v", body)
		}
		_, body, _ = sari.do("GET", "/api/v1/chat", nil)
		row := items(get(body, "data", "items"))[0].(map[string]any)
		if str(row["with"]) != bimaID || row["unread"] != float64(1) || get(row, "last", "mine") != false || str(get(row, "last", "body")) != "Masih ada?" {
			t.Fatalf("daftar penjual = %v", row)
		}
		code, _, _ = sari.do("POST", "/api/v1/chat/"+bimaID, map[string]string{"body": "Ada"})
		expect(t, code, 201, "penjual membalas")
		_, body, _ = sari.do("GET", "/api/v1/chat/"+bimaID, nil)
		msgs := items(get(body, "data", "items"))
		if len(msgs) != 2 || str(get(body, "data", "with", "id")) != bimaID || msgs[1].(map[string]any)["mine"] != true {
			t.Fatalf("thread = %v", body)
		}
		_, body, _ = sari.do("GET", "/api/v1/chat/unread", nil)
		if get(body, "data", "unread") != float64(0) {
			t.Fatalf("unread penjual setelah buka = %v", body)
		}
		_, body, _ = bima.do("GET", "/api/v1/chat/unread", nil)
		if get(body, "data", "unread") != float64(1) {
			t.Fatalf("unread pembeli = %v", body)
		}
	})
	t.Run("requires_peer_of_opposite_role", func(t *testing.T) {
		other := newClient(t, srv)
		other.login("rudi@kampus.ac.id")
		code, _, _ := other.do("POST", "/api/v1/chat/"+sariID, map[string]string{"body": "halo"})
		expect(t, code, 400, "penjual dengan penjual")
	})
	t.Run("effects_account_deletion_removes_messages", func(t *testing.T) {
		code, _, _ := bima.do("DELETE", "/api/v1/account", map[string]string{"password": pw})
		expect(t, code, 204, "hapus akun pembeli")
		_, body, _ := sari.do("GET", "/api/v1/chat", nil)
		if n := len(items(get(body, "data", "items"))); n != 0 {
			t.Fatalf("percakapan tersisa: %d", n)
		}
	})
}

func mustMe(t *testing.T, c *client) map[string]any {
	t.Helper()
	code, body, _ := c.do("GET", "/api/v1/auth/me", nil)
	expect(t, code, 200, "me")
	return body
}

func TestUploads(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.UploadPerMinute = 100 })
	guest, bima, sari, admin, rudi := newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv)
	bima.login("bima@kampus.ac.id")
	sari.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	rudi.login("rudi@kampus.ac.id")

	t.Run("requires_seller_or_admin_and_real_image", func(t *testing.T) {
		code, _ := sari.upload(nil, nil)
		expect(t, code, 400, "tanpa berkas")
		code, _ = sari.upload(nil, []byte("<html>bukan gambar</html>"))
		expect(t, code, 400, "isi bukan gambar")
		code, _ = sari.upload(nil, append(append([]byte{}, pngBytes...), bytes.Repeat([]byte{0}, 5<<20)...))
		expect(t, code, 400, "lebih dari 4 MB")
		code, _ = sari.upload(map[string]string{"purpose": "rahasia"}, pngBytes)
		expect(t, code, 400, "purpose tidak dikenal")
		code, _ = bima.upload(nil, pngBytes)
		expect(t, code, 403, "pembeli")
		code, _ = guest.upload(nil, pngBytes)
		expect(t, code, 401, "tamu")
	})
	var pubURL, privURL string
	t.Run("effects_public_and_private_upload_return_absolute_url", func(t *testing.T) {
		code, body := sari.upload(nil, pngBytes)
		expect(t, code, 201, "unggah publik")
		pubURL = str(body["url"])
		if !strings.HasPrefix(pubURL, origin+"/api/v1/uploads/") || str(get(body, "data", "url")) != pubURL {
			t.Fatalf("url = %v", body)
		}
		code, body = sari.upload(map[string]string{"purpose": "private"}, jpgBytes)
		expect(t, code, 201, "unggah privat")
		privURL = str(body["url"])
	})
	t.Run("requires_owner_or_admin_for_private_file", func(t *testing.T) {
		pub, priv := strings.TrimPrefix(pubURL, origin), strings.TrimPrefix(privURL, origin)
		code, ct, data, hdr := rawGet(guest, pub)
		expect(t, code, 200, "publik tanpa login")
		if ct != "image/png" || !bytes.Equal(data, pngBytes) || !strings.Contains(hdr.Get("Cache-Control"), "public") {
			t.Fatalf("respons publik: %s %v", ct, hdr)
		}
		code, _, _, _ = rawGet(guest, priv)
		expect(t, code, 404, "privat tanpa login")
		code, _, _, _ = rawGet(rudi, priv)
		expect(t, code, 404, "privat penjual lain")
		code, _, _, _ = rawGet(bima, priv)
		expect(t, code, 404, "privat pembeli")
		code, ct, _, hdr = rawGet(sari, priv)
		expect(t, code, 200, "privat pemilik")
		if ct != "image/jpeg" || !strings.Contains(hdr.Get("Cache-Control"), "no-store") {
			t.Fatalf("respons privat: %s %v", ct, hdr)
		}
		code, _, _, _ = rawGet(admin, priv)
		expect(t, code, 200, "privat admin")
	})
	t.Run("effects_account_deletion_removes_files", func(t *testing.T) {
		code, _, _ := sari.do("DELETE", "/api/v1/account", map[string]string{"password": pw})
		expect(t, code, 204, "hapus akun")
		code, _, _, _ = rawGet(guest, strings.TrimPrefix(pubURL, origin))
		expect(t, code, 404, "berkas ikut terhapus")
	})
}

func TestVerificationEvidenceFromUI(t *testing.T) {
	srv, _ := newServer(t, nil)
	sari, admin := newClient(t, srv), newClient(t, srv)
	sari.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	good := sellerverification.EvidencePrefix + `{"shopName":"Toko Sari","ownerName":"Sari Dewi","nik":"3578123456789012","ktpUrl":"https://x.test/ktp.jpg","shopPhotoUrl":"","whatsapp":"081234567890","category":"","shopDesc":"","reason":"Saya menjual buku dan perlengkapan kuliah.","rating":{"avg":0,"count":0}}`
	t.Run("requires_valid_form_payload", func(t *testing.T) {
		code, _, _ := sari.do("POST", "/api/v1/seller/verification", map[string]string{"evidenceUrl": strings.Replace(good, "3578123456789012", "123", 1)})
		expect(t, code, 400, "NIK salah")
		code, _, _ = sari.do("POST", "/api/v1/seller/verification", map[string]string{"evidenceUrl": sellerverification.EvidencePrefix + "{rusak"})
		expect(t, code, 400, "JSON rusak")
	})
	t.Run("effects_stores_form_payload_longer_than_500_chars", func(t *testing.T) {
		long := strings.Replace(good, `"shopDesc":""`, `"shopDesc":"`+strings.Repeat("a", 450)+`"`, 1)
		if len(long) <= 500 {
			t.Fatal("tes harus memakai bukti > 500 karakter")
		}
		code, _, _ := sari.do("POST", "/api/v1/seller/verification", map[string]string{"evidenceUrl": long})
		expect(t, code, 201, "kirim form UI")
		_, body, _ := admin.do("GET", "/api/v1/admin/verifications?status=PENDING", nil)
		row := items(get(body, "data"))[0].(map[string]any)
		if str(row["evidenceUrl"]) != long || str(row["sellerName"]) == "" {
			t.Fatalf("baris admin = %v", row)
		}
	})
}

func TestProductCampus(t *testing.T) {
	srv, _ := newServer(t, nil)
	guest := newClient(t, srv)
	_, body, _ := guest.do("GET", "/api/v1/products?q=lampu", nil)
	p := items(get(body, "data"))[0].(map[string]any)
	if _, has := p["campus"]; !has {
		t.Fatalf("field campus wajib ada (boleh null): %v", p)
	}
	_, one, _ := guest.do("GET", "/api/v1/products/"+str(p["id"]), nil)
	if _, has := get(one, "data").(map[string]any)["campus"]; !has {
		t.Fatalf("detail produk wajib memuat campus: %v", one)
	}
}
