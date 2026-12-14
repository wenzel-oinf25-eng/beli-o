// Package seed mengisi data demo yang realistis (C4). Hanya untuk pengembangan dan demo.
package seed

import (
	"fmt"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/product"
	"belio/internal/syncs"
)

// Demo membuat komunitas, titik temu, kategori, akun (admin, 2 penjual, 2 pembeli), dan produk.
// Semua akun demo memakai kata sandi password.
func Demo(app *syncs.App, password string) error { return demo(app, password, false) }

// DemoKatalog sama dengan Demo ditambah produk katalog. Dipakai cmd/seed.
func DemoKatalog(app *syncs.App, password string) error { return demo(app, password, true) }

func demo(app *syncs.App, password string, withKatalog bool) error {
	c := app.C
	comm, err := c.Community.Create("Universitas Contoh", "Surabaya")
	if err != nil {
		return err
	}
	if err := c.Community.AddDomain(comm, "kampus.ac.id"); err != nil {
		return err
	}
	for _, p := range [][2]string{{"Gerbang Utama", "Dekat pos satpam"}, {"Kantin Pusat", "Depan kasir kantin"}, {"Perpustakaan", "Lobi lantai 1"}} {
		if _, err := c.Order.AddHandoverPoint(p[0], p[1], comm); err != nil {
			return err
		}
	}
	cats := map[string]string{}
	for _, n := range []string{"Buku", "Elektronik", "Fesyen", "Perlengkapan kos"} {
		cats[n] = c.Product.AddCategory(n)
	}
	c.Auth.CreateAdmin("Admin Beli-O", "admin@belio.test", password)
	signup := func(name, email string, role authentication.Role) (string, error) {
		reg, err := app.Register(name, email, password, role)
		if err != nil {
			return "", err
		}
		return reg.User, app.VerifyEmail(reg.VerificationToken)
	}
	sari, err := signup("Sari Dewi", "sari@kampus.ac.id", authentication.Seller)
	if err != nil {
		return err
	}
	rudi, err := signup("Rudi Hartono", "rudi@kampus.ac.id", authentication.Seller)
	if err != nil {
		return err
	}
	for _, b := range [][2]string{{"Bima Pratama", "bima@kampus.ac.id"}, {"Citra Lestari", "citra@kampus.ac.id"}} {
		if _, err := signup(b[0], b[1], authentication.Buyer); err != nil {
			return err
		}
	}
	items := []struct {
		seller string
		in     product.Input
	}{
		{sari, product.Input{Title: "Kalkulus Edisi 9", Description: "Buku kuliah, kondisi bagus, sedikit coretan.", PriceIDR: 85000, Stock: 3, CategoryIDs: []string{cats["Buku"]}}},
		{sari, product.Input{Title: "Kalkulator Ilmiah", Description: "Casio fx-991, baterai baru.", PriceIDR: 120000, Stock: 2, CategoryIDs: []string{cats["Elektronik"]}}},
		{sari, product.Input{Title: "Lampu Belajar LED", Description: "Bisa diatur terang, kabel 1,5 m.", PriceIDR: 45000, Stock: 5, CategoryIDs: []string{cats["Elektronik"], cats["Perlengkapan kos"]}}},
		{rudi, product.Input{Title: "Jaket Almamater L", Description: "Dipakai satu semester.", PriceIDR: 95000, Stock: 1, CategoryIDs: []string{cats["Fesyen"]}}},
		{rudi, product.Input{Title: "Rak Buku Lipat", Description: "Kayu ringan, muat di kamar kos.", PriceIDR: 70000, Stock: 2, CategoryIDs: []string{cats["Perlengkapan kos"]}}},
		{rudi, product.Input{Title: "Fisika Dasar Jilid 1", Description: "Lengkap dengan kunci soal.", PriceIDR: 60000, Stock: 4, CategoryIDs: []string{cats["Buku"]}}},
	}
	// Katalog dibuat lebih dulu agar produk demo utama tampil paling baru.
	have := map[string]bool{}
	for _, it := range items {
		have[it.in.Title] = true
	}
	for i, k := range katalog {
		if !withKatalog || have[k.Title] {
			continue
		}
		seller := sari
		if i%2 == 1 {
			seller = rudi
		}
		in := product.Input{Title: k.Title, Description: "Barang bekas layak pakai, kondisi baik.", PriceIDR: k.Price, Stock: k.Stock, ImageURL: k.Image, CategoryIDs: []string{cats[k.Category]}}
		if _, err := c.Product.Create(seller, in); err != nil {
			return fmt.Errorf("produk katalog %q: %w", k.Title, err)
		}
	}
	for _, it := range items {
		if img, ok := productImages[it.in.Title]; ok && it.in.ImageURL == "" {
			it.in.ImageURL = img
		}
		if _, err := c.Product.Create(it.seller, it.in); err != nil {
			return fmt.Errorf("produk %q: %w", it.in.Title, err)
		}
	}
	return nil
}

// productImages memetakan judul produk demo ke berkas statis di frontend/public/produk.
var productImages = map[string]string{
	"Kalkulus Edisi 9":     "/produk/buku-kalkulus-jilid-1.svg",
	"Kalkulator Ilmiah":    "/produk/kalkulator-ilmiah.svg",
	"Lampu Belajar LED":    "/produk/lampu-belajar-led.svg",
	"Jaket Almamater L":    "/produk/jaket-almamater.svg",
	"Rak Buku Lipat":       "/produk/rak-buku-lipat.svg",
	"Fisika Dasar Jilid 1": "/produk/buku-fisika-dasar-1.svg",
}
