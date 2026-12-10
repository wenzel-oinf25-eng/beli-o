package product

import (
	"testing"
	"time"

	"belio/internal/errs"
)

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

func get(t *testing.T, c *Concept, pid string) Product {
	t.Helper()
	p, err := c.Get(pid)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func in(cat ...string) Input {
	return Input{Title: "Lampu", Description: "LED hemat", PriceIDR: 65000, Stock: 5, CategoryIDs: cat}
}

func TestCreate(t *testing.T) {
	c := New(nil)
	k := c.AddCategory("Elektronik")
	bad := map[string]Input{
		"title kosong":   {Title: " ", PriceIDR: 1},
		"harga nol":      {Title: "x", PriceIDR: 0},
		"stok negatif":   {Title: "x", PriceIDR: 1, Stock: -1},
		"kategori asing": {Title: "x", PriceIDR: 1, CategoryIDs: []string{"zz"}},
	}
	for name, i := range bad {
		t.Run(name, func(t *testing.T) { _, err := c.Create("s", i); want(t, err, errs.Invalid) })
	}
	if len(c.ListBySeller("s", "")) != 0 {
		t.Fatal("penolakan tidak boleh membuat produk")
	}
	pid, err := c.Create("s", in(k))
	if err != nil {
		t.Fatal(err)
	}
	p, _ := c.Get(pid)
	if p.Status != Active || p.Seller != "s" {
		t.Fatalf("produk = %+v", p)
	}
}

func TestUpdateArchiveTakedown(t *testing.T) {
	c := New(nil)
	pid, _ := c.Create("s", in())
	want(t, c.Update("zz", "s", in()), errs.NotFound)
	want(t, c.Update(pid, "lain", in()), errs.Forbidden)
	want(t, c.Update(pid, "s", Input{}), errs.Invalid)
	n := in()
	n.Title = "Baru"
	if err := c.Update(pid, "s", n); err != nil {
		t.Fatal(err)
	}
	if get(t, c, pid).Title != "Baru" {
		t.Fatal("judul tidak berubah")
	}
	want(t, c.Unarchive(pid, "s"), errs.Conflict)
	if err := c.Archive(pid, "s"); err != nil {
		t.Fatal(err)
	}
	want(t, c.Archive(pid, "s"), errs.Conflict)
	want(t, c.Archive(pid, "lain"), errs.Forbidden)
	if err := c.Unarchive(pid, "s"); err != nil {
		t.Fatal(err)
	}
	want(t, c.TakeDown("zz", "x"), errs.NotFound)
	want(t, c.TakeDown(pid, "  "), errs.Invalid)
	if err := c.TakeDown(pid, "melanggar"); err != nil {
		t.Fatal(err)
	}
	want(t, c.TakeDown(pid, "lagi"), errs.Conflict)
	want(t, c.Update(pid, "s", in()), errs.Conflict)
	if p := get(t, c, pid); p.Status != TakenDown || p.TakedownReason != "melanggar" {
		t.Fatalf("produk = %+v", p)
	}
}

func TestStock(t *testing.T) {
	c := New(nil)
	pid, _ := c.Create("s", in())
	want(t, c.ReduceStock("zz", 1), errs.NotFound)
	want(t, c.ReduceStock(pid, 0), errs.Invalid)
	want(t, c.ReduceStock(pid, 6), errs.Conflict)
	if err := c.ReduceStock(pid, 5); err != nil {
		t.Fatal(err)
	}
	if get(t, c, pid).Stock != 0 {
		t.Fatal("stok harus 0")
	}
	want(t, c.RestoreStock(pid, 0), errs.Invalid)
	want(t, c.RestoreStock("zz", 1), errs.NotFound)
	if err := c.RestoreStock(pid, 2); err != nil || get(t, c, pid).Stock != 2 {
		t.Fatal("stok harus 2")
	}
}

func ip(n int) *int { return &n }

func TestSearch(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := New(func() time.Time { now = now.Add(time.Hour); return now })
	el, bk := c.AddCategory("Elektronik"), c.AddCategory("Buku")
	mk := func(seller, title string, price int, cat string) string {
		pid, err := c.Create(seller, Input{Title: title, Description: "desk " + title, PriceIDR: price, Stock: 1, CategoryIDs: []string{cat}})
		if err != nil {
			t.Fatal(err)
		}
		return pid
	}
	a := mk("s1", "Lampu", 50000, el)
	mk("s1", "Buku Kalkulus", 40000, bk)
	d := mk("s2", "Kipas", 60000, el)
	_ = c.Archive(a, "s1")

	titles := func(a SearchArgs) []string {
		ps, err := c.ListSearchFilter(a)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range ps {
			out = append(out, p.Title)
		}
		return out
	}
	eq := func(got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("hasil = %v, ingin %v", got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("hasil = %v, ingin %v", got, want)
			}
		}
	}
	base := SearchArgs{Page: 1, PageSize: 10}
	eq(titles(base), "Kipas", "Buku Kalkulus") // hanya ACTIVE, terbaru dulu
	q := base
	q.Query = " KALKULUS "
	eq(titles(q), "Buku Kalkulus")
	q = base
	q.CategoryID = el
	eq(titles(q), "Kipas")
	q = base
	q.SellerIDs = []string{"s1"}
	eq(titles(q), "Buku Kalkulus")
	q.SellerIDs = []string{}
	eq(titles(q))
	q = base
	q.MinPriceIDR, q.MaxPriceIDR = ip(45000), ip(70000)
	eq(titles(q), "Kipas")
	q = base
	q.PageSize = 1
	eq(titles(q), "Kipas")
	q.Page = 2
	eq(titles(q), "Buku Kalkulus")
	q.Page = 9
	eq(titles(q))

	for name, a := range map[string]SearchArgs{
		"page 0":      {Page: 0, PageSize: 1},
		"pageSize 0":  {Page: 1, PageSize: 0},
		"pageSize 51": {Page: 1, PageSize: 51},
		"min negatif": {Page: 1, PageSize: 1, MinPriceIDR: ip(-1)},
		"min > max":   {Page: 1, PageSize: 1, MinPriceIDR: ip(5), MaxPriceIDR: ip(1)},
	} {
		t.Run(name, func(t *testing.T) { _, err := c.ListSearchFilter(a); want(t, err, errs.Invalid) })
	}
	if n := len(c.GetMany([]string{a, "zz", d})); n != 2 {
		t.Fatalf("GetMany = %d", n)
	}
	if n := len(c.ListBySeller("s1", Archived)); n != 1 {
		t.Fatalf("ListBySeller arsip = %d", n)
	}
	if n := len(c.ListCategories()); n != 2 {
		t.Fatalf("kategori = %d", n)
	}
	want(t, func() error { _, err := c.Get("zz"); return err }(), errs.NotFound)
}
