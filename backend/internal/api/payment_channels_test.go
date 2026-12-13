package api

import "testing"

func TestPaymentChannelsAPI(t *testing.T) {
	srv, _ := newServer(t, nil)
	guest, bima, rudi, sari := newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv)
	bima.login("bima@kampus.ac.id")
	rudi.login("rudi@kampus.ac.id")
	sari.login("sari@kampus.ac.id")
	_, body, _ := guest.do("GET", "/api/v1/products?q=Rak", nil)
	rak := items(get(body, "data"))[0].(map[string]any)
	rakID, rudiID := str(rak["id"]), str(rak["sellerId"])
	addCart := func() {
		t.Helper()
		code, _, _ := bima.do("POST", "/api/v1/cart/items", map[string]any{"itemId": rakID, "quantity": 1})
		expect(t, code, 201, "tambah keranjang")
	}
	place := func(method, provider string) (int, map[string]any) {
		c, b, _ := bima.do("POST", "/api/v1/orders", map[string]string{"handoverType": "ADDRESS", "address": "Jl. Kampus 1", "paymentMethod": method, "paymentProvider": provider})
		return c, b
	}

	t.Run("requires_roles_for_channel_endpoints", func(t *testing.T) {
		code, _, _ := guest.do("GET", "/api/v1/seller/payment-channels", nil)
		expect(t, code, 401, "tanpa login")
		code, _, _ = bima.do("GET", "/api/v1/seller/payment-channels", nil)
		expect(t, code, 403, "pembeli membaca kanal sendiri")
		code, _, _ = rudi.do("GET", "/api/v1/payment-options", nil)
		expect(t, code, 403, "penjual membaca opsi checkout")
		code, _, _ = bima.do("PUT", "/api/v1/seller/payment-channels", map[string]any{"channels": []any{}})
		expect(t, code, 403, "pembeli menyimpan kanal")
	})

	t.Run("requires_valid_channels", func(t *testing.T) {
		code, _, _ := rudi.do("PUT", "/api/v1/seller/payment-channels", map[string]any{"channels": []map[string]string{{"method": "QRIS_SIM", "provider": "BRI"}}})
		expect(t, code, 400, "penyedia tak cocok metode")
	})

	t.Run("effects_default_options_then_restricted_by_seller_channels", func(t *testing.T) {
		addCart()
		_, body, _ := bima.do("GET", "/api/v1/payment-options", nil)
		if n := len(get(body, "data", "PAYLATER_SIM").([]any)); n != 3 {
			t.Fatalf("opsi bawaan paylater = %d", n)
		}
		code, _, _ := rudi.do("PUT", "/api/v1/seller/payment-channels", map[string]any{"channels": []map[string]string{
			{"method": "TRANSFER_SIM", "provider": "BCA", "accountName": "Rudi H", "accountNo": "1234567890"},
			{"method": "PAYLATER_SIM", "provider": "Kredivo"}}})
		expect(t, code, 200, "simpan kanal")
		_, body, _ = bima.do("GET", "/api/v1/payment-options", nil)
		if tr := get(body, "data", "TRANSFER_SIM").([]any); len(tr) != 1 || str(tr[0]) != "BCA" {
			t.Fatalf("transfer = %v", tr)
		}
		if q := get(body, "data", "QRIS_SIM").([]any); len(q) != 0 {
			t.Fatalf("qris = %v", q)
		}
		_, body, _ = bima.do("GET", "/api/v1/sellers/"+rudiID+"/payment-channels", nil)
		if ch := items(get(body, "data")); len(ch) != 2 {
			t.Fatalf("kanal penjual = %v", body)
		}
	})

	t.Run("requires_seller_to_accept_method_and_provider", func(t *testing.T) {
		code, _ := place("QRIS_SIM", "DANA")
		expect(t, code, 409, "penjual tidak menerima QRIS")
		code, _ = place("TRANSFER_SIM", "BRI")
		expect(t, code, 409, "penjual tidak menerima BRI")
		code, _ = place("TRANSFER_SIM", "")
		expect(t, code, 400, "penyedia kosong")
		code, _ = place("TRANSFER_SIM", "Tidak Ada")
		expect(t, code, 400, "penyedia tak dikenal")
	})

	t.Run("effects_order_keeps_chosen_provider_for_paylater", func(t *testing.T) {
		code, body := place("PAYLATER_SIM", "Kredivo")
		expect(t, code, 201, "paylater")
		oid := str(items(get(body, "data", "orderIds"))[0])
		_, body, _ = bima.do("GET", "/api/v1/orders/"+oid, nil)
		if str(get(body, "data", "paymentMethod")) != "PAYLATER_SIM" || str(get(body, "data", "paymentProvider")) != "Kredivo" {
			t.Fatalf("pesanan = %v", body)
		}
		_, body, _ = bima.do("GET", "/api/v1/orders", nil)
		if str(items(get(body, "data"))[0].(map[string]any)["paymentProvider"]) != "Kredivo" {
			t.Fatalf("daftar = %v", body)
		}
	})

	t.Run("effects_cod_ignores_provider", func(t *testing.T) {
		addCart()
		code, body := place("COD", "")
		expect(t, code, 201, "COD")
		oid := str(items(get(body, "data", "orderIds"))[0])
		_, body, _ = bima.do("GET", "/api/v1/orders/"+oid, nil)
		if _, has := get(body, "data").(map[string]any)["paymentProvider"]; has {
			t.Fatalf("COD tidak boleh punya penyedia: %v", body)
		}
	})
	_ = sari
}
