package order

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

var line = Line{Item: "i", TitleSnapshot: "Lampu", UnitPriceIDR: 50000, Quantity: 2}

func args(over func(*PlaceArgs)) PlaceArgs {
	a := PlaceArgs{Buyer: "b", Seller: "s", HandoverType: Address, Address: "jl", PaymentMethod: COD, Lines: []Line{line}}
	if over != nil {
		over(&a)
	}
	return a
}

func place(t *testing.T, c *Concept, over func(*PlaceArgs)) string {
	t.Helper()
	oid, err := c.Place(args(over))
	if err != nil {
		t.Fatal(err)
	}
	return oid
}

func TestQuote(t *testing.T) {
	c := New(nil)
	got, err := c.Quote([]Line{line}, 1250, 0)
	if err != nil || got != (Totals{100000, 1250, 0, 101250}) {
		t.Fatalf("quote = %+v, %v", got, err)
	}
	_, err = c.Quote(nil, 0, 0)
	want(t, err, errs.Invalid)
	_, err = c.Quote([]Line{{UnitPriceIDR: 1, Quantity: 0}}, 0, 0)
	want(t, err, errs.Invalid)
	_, err = c.Quote([]Line{{UnitPriceIDR: 0, Quantity: 1}}, 0, 0)
	want(t, err, errs.Invalid)
	_, err = c.Quote([]Line{line}, -1, 0)
	want(t, err, errs.Invalid)
	_, err = c.Quote([]Line{line}, 0, -1)
	want(t, err, errs.Invalid)
}

func TestPlaceRequires(t *testing.T) {
	c := New(nil)
	cases := map[string]func(*PlaceArgs){
		"pembeli = penjual": func(a *PlaceArgs) { a.Seller = a.Buyer },
		"bayar tak dikenal": func(a *PlaceArgs) { a.PaymentMethod = "CASH" },
		"alamat kosong":     func(a *PlaceArgs) { a.Address = " " },
		"handover asing":    func(a *PlaceArgs) { a.HandoverType = "TELEPORT" },
		"titik tak ada":     func(a *PlaceArgs) { a.HandoverType, a.HandoverPointID = MeetingPoint, "nope" },
		"tanpa item":        func(a *PlaceArgs) { a.Lines = nil },
	}
	for name, over := range cases {
		t.Run(name, func(t *testing.T) { _, err := c.Place(args(over)); want(t, err, errs.Invalid) })
	}
	if len(c.List("b")) != 0 {
		t.Fatal("penolakan tidak boleh membuat pesanan")
	}
	hp, _ := c.AddHandoverPoint("Gerbang", "", "g1")
	_ = c.SetHandoverPointActive(hp, false)
	_, err := c.Place(args(func(a *PlaceArgs) { a.HandoverType, a.HandoverPointID = MeetingPoint, hp }))
	want(t, err, errs.Invalid)
	_ = c.SetHandoverPointActive(hp, true)
	oid := place(t, c, func(a *PlaceArgs) { a.HandoverType, a.HandoverPointID, a.ServiceFeeIDR = MeetingPoint, hp, 1250 })
	d, _ := c.Get(oid)
	if d.HandoverPoint != hp || d.TotalIDR != 101250 || d.Status != Pending || d.PaymentStatus != Unpaid || len(d.Items) != 1 {
		t.Fatalf("pesanan = %+v", d)
	}
}

func TestHandoverPoints(t *testing.T) {
	c := New(nil)
	_, err := c.AddHandoverPoint(" ", "", "g")
	want(t, err, errs.Invalid)
	want(t, c.SetHandoverPointActive("zz", true), errs.NotFound)
	hp, _ := c.AddHandoverPoint("A", "", "g1")
	if len(c.ListHandoverPoints("g1")) != 1 || len(c.ListHandoverPoints("g2")) != 0 {
		t.Fatal("filter grup salah")
	}
	_ = c.SetHandoverPointActive(hp, false)
	if len(c.ListHandoverPoints("g1")) != 0 {
		t.Fatal("titik nonaktif tidak boleh tampil")
	}
}

func TestStatusLifecycle(t *testing.T) {
	c := New(nil)
	oid := place(t, c, nil)
	want(t, c.Accept(oid, "x"), errs.Conflict)
	want(t, c.MarkReady(oid, "s"), errs.Conflict)
	want(t, c.Accept("zz", "s"), errs.NotFound)
	_ = c.Accept(oid, "s")
	want(t, c.Accept(oid, "s"), errs.Conflict)
	_ = c.MarkReady(oid, "s")
	want(t, c.Cancel(oid, "b"), errs.Conflict)
	want(t, c.MarkReceived(oid, "x"), errs.Conflict)
	if err := c.MarkReceived(oid, "b"); err != nil {
		t.Fatal(err)
	}
	d, _ := c.Get(oid)
	if d.Status != Received || d.PaymentStatus != Confirmed {
		t.Fatalf("COD diterima harus CONFIRMED: %+v", d.Order)
	}
	ok, err := c.IsItemReceived(d.Items[0].ID, "b")
	if err != nil || !ok {
		t.Fatal("item harus diterima")
	}
	if ok, _ := c.IsItemReceived(d.Items[0].ID, "lain"); ok {
		t.Fatal("bukan pembeli")
	}
	_, err = c.IsItemReceived("zz", "b")
	want(t, err, errs.NotFound)

	o2 := place(t, c, nil)
	want(t, c.Cancel(o2, "orang"), errs.Forbidden)
	if err := c.Cancel(o2, "s"); err != nil {
		t.Fatal(err)
	}
	want(t, c.Cancel(o2, "b"), errs.Conflict)
	if len(c.List("b")) != 2 || len(c.List("s")) != 2 || len(c.List("x")) != 0 {
		t.Fatal("List salah")
	}
	_, err = c.Get("zz")
	want(t, err, errs.NotFound)
}

func TestPayment(t *testing.T) {
	c := New(nil)
	cod := place(t, c, nil)
	want(t, c.ReportPayment(cod, "b"), errs.Conflict)
	oid := place(t, c, func(a *PlaceArgs) { a.PaymentMethod = QrisSim })
	want(t, c.ReportPayment(oid, "x"), errs.Forbidden)
	want(t, c.ConfirmPayment(oid, "s"), errs.Conflict) // belum dilaporkan
	if err := c.ReportPayment(oid, "b"); err != nil {
		t.Fatal(err)
	}
	want(t, c.ReportPayment(oid, "b"), errs.Conflict)
	want(t, c.ConfirmPayment(oid, "x"), errs.Forbidden)
	if err := c.ConfirmPayment(oid, "s"); err != nil {
		t.Fatal(err)
	}
	if d, _ := c.Get(oid); d.PaymentStatus != Confirmed {
		t.Fatal("harus CONFIRMED")
	}
	// pesanan dibatalkan tidak bisa dilaporkan atau dikonfirmasi
	o3 := place(t, c, func(a *PlaceArgs) { a.PaymentMethod = TransferSim })
	_ = c.Cancel(o3, "b")
	want(t, c.ReportPayment(o3, "b"), errs.Conflict)
	o4 := place(t, c, func(a *PlaceArgs) { a.PaymentMethod = TransferSim })
	_ = c.ReportPayment(o4, "b")
	_ = c.Cancel(o4, "b")
	want(t, c.ConfirmPayment(o4, "s"), errs.Conflict)
}

func TestSummaries(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := New(func() time.Time { return now })
	a := place(t, c, func(p *PlaceArgs) { p.Buyer, p.Seller, p.ServiceFeeIDR = "b1", "s1", 1250 })
	_ = c.Accept(a, "s1")
	_ = c.MarkReady(a, "s1")
	_ = c.MarkReceived(a, "b1")
	place(t, c, func(p *PlaceArgs) { p.Buyer, p.Seller = "b2", "s2" })
	now = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	place(t, c, func(p *PlaceArgs) { p.Buyer, p.Seller = "b3", "s1" })

	_, err := c.Summary(now, now.Add(-time.Second))
	want(t, err, errs.Invalid)
	s, _ := c.Summary(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC))
	if s != (Summary{OrderCount: 2, TotalIDR: 101250, ActiveSellers: 2}) {
		t.Fatalf("summary = %+v", s)
	}
	ss := c.SellerSummary("s1")
	if ss != (SellerSummary{CompletedOrders: 1, EarnedIDR: 100000, Last30DaysIDR: 0, OpenOrders: 1, PendingIDR: 100000}) {
		t.Fatalf("sellerSummary = %+v", ss)
	}
	now = time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	if c.SellerSummary("s1").Last30DaysIDR != 100000 {
		t.Fatal("30 hari terakhir harus memuat pesanan selesai")
	}
}

func TestAnonymize(t *testing.T) {
	c := New(nil)
	oid := place(t, c, func(a *PlaceArgs) { a.Note = "rahasia" })
	want(t, c.Anonymize("b"), errs.Conflict)
	_ = c.Cancel(oid, "b")
	if err := c.Anonymize("b"); err != nil {
		t.Fatal(err)
	}
	if d, _ := c.Get(oid); d.Address != "" || d.Note != "" {
		t.Fatalf("data pribadi harus kosong: %+v", d.Order)
	}
}
