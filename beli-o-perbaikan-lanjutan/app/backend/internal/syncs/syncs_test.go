package syncs

import (
	"testing"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/errs"
)

const pw = "rahasia123"

type user struct{ id, session string }

type world struct {
	a                              *App
	comm, cat                      string
	buyer, seller, outsider, admin user
	lamp, other                    string
}

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}
func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newWorld(t *testing.T) *world {
	t.Helper()
	a := New(nil)
	w := &world{a: a}
	var err error
	w.comm, err = a.Comm.Create("Kampus A", "Jakarta")
	ok(t, err)
	ok(t, a.Comm.AddDomain(w.comm, "kampus.ac.id"))
	_, err = a.Order.AddHandoverPoint("Gerbang", "", w.comm)
	ok(t, err)
	w.cat = a.Product.AddCategory("Elektronik")
	signup := func(name, email string, role authentication.Role) user {
		reg, err := a.Register(name, email, pw, role)
		ok(t, err)
		_, err = a.VerifyEmail(reg.VerificationToken)
		ok(t, err)
		s, err := a.Auth.Login(email, pw)
		ok(t, err)
		return user{reg.User, s}
	}
	w.buyer = signup("Bima", "bima@kampus.ac.id", authentication.Buyer)
	w.seller = signup("Sari", "sari@kampus.ac.id", authentication.Seller)
	w.outsider = signup("Out", "out@gmail.com", authentication.Seller)
	aid := a.Auth.CreateAdmin("Admin", "admin@x.id", pw)
	s, err := a.Auth.Login("admin@x.id", pw)
	ok(t, err)
	w.admin = user{aid, s}
	mk := func(seller string, price int, cats ...string) string {
		id, err := a.Product.Create(seller, product.Input{Title: "P", PriceIDR: price, Stock: 5, CategoryIDs: cats})
		ok(t, err)
		return id
	}
	w.lamp, w.other = mk(w.seller.id, 50000, w.cat), mk(w.outsider.id, 30000)
	return w
}

func (w *world) place(t *testing.T, handover string) []string {
	t.Helper()
	ids, err := w.a.PlaceOrder(PlaceOrderArgs{Session: w.buyer.session, HandoverType: handover, Address: "jl rahasia", Note: "n", PaymentMethod: "COD"})
	ok(t, err)
	return ids
}

func TestRegisterCascades(t *testing.T) { // S01, S02
	w := newWorld(t)
	if p, err := w.a.Promo.GetPreferences(w.buyer.id); err != nil || p.PersonalizationEnabled {
		t.Fatalf("preferensi awal salah: %+v %v", p, err)
	}
	if m, _ := w.a.Comm.Members(w.comm); len(m) != 2 {
		t.Fatalf("anggota = %v, ingin 2 (email kampus saja)", m)
	}
	if len(w.a.Comm.CommunityOf(w.outsider.id)) != 0 {
		t.Fatal("email non-kampus tidak boleh bergabung")
	}
}

func TestCheckoutAndCancel(t *testing.T) { // S6..S13, S33, S34
	w := newWorld(t)
	want(t, w.a.AddToCart(w.seller.session, w.lamp, 1), errs.Forbidden)
	want(t, w.a.AddToCart("bukan-sesi", w.lamp, 1), errs.Unauthenticated)
	want(t, w.a.AddToCart(w.buyer.session, w.lamp, 99), errs.Conflict)
	ok(t, w.a.AddToCart(w.buyer.session, w.lamp, 2))
	ok(t, w.a.AddToCart(w.buyer.session, w.other, 1))

	q, err := w.a.GetQuote(w.buyer.session, order.Address)
	ok(t, err)
	if len(q) != 2 || q[w.seller.id] != (order.Totals{SubtotalIDR: 100000, ServiceFeeIDR: 1250, DeliveryFeeIDR: 10000, TotalIDR: 111250}) {
		t.Fatalf("quote = %+v", q)
	}
	pts, err := w.a.ListMeetingPoints(w.buyer.session)
	ok(t, err)
	if len(pts) != 1 {
		t.Fatalf("titik temu = %d", len(pts))
	}
	ids, err := w.a.PlaceOrder(PlaceOrderArgs{Session: w.buyer.session, HandoverType: order.MeetingPoint, HandoverPointID: pts[0].ID, PaymentMethod: "COD"})
	ok(t, err)
	if len(ids) != 2 {
		t.Fatalf("pesanan = %d", len(ids))
	}
	if p, _ := w.a.Product.Get(w.lamp); p.Stock != 3 {
		t.Fatalf("stok = %d, ingin 3 (S11)", p.Stock)
	}
	if ls, _ := w.a.Cart.Summary(w.buyer.id); len(ls) != 0 {
		t.Fatal("keranjang harus kosong (S12)")
	}
	if n := w.a.Notif.UnreadCount(w.seller.id); n != 1 {
		t.Fatalf("notifikasi penjual = %d (S33)", n)
	}
	var lampOrder string
	for _, o := range w.a.Order.List(w.buyer.id) {
		if o.DeliveryFeeIDR != 0 {
			t.Fatal("ongkir titik temu harus 0")
		}
		if o.Seller == w.seller.id {
			lampOrder = o.ID
		}
	}
	ok(t, w.a.CancelOrder(lampOrder, w.buyer.id))
	if p, _ := w.a.Product.Get(w.lamp); p.Stock != 5 {
		t.Fatalf("stok = %d, ingin 5 (S13)", p.Stock)
	}
	if n := w.a.Notif.UnreadCount(w.seller.id); n != 2 {
		t.Fatalf("pembatalan harus memberi tahu penjual: %d (S34)", n)
	}
	_, err = w.a.GetQuote(w.buyer.session, order.Address)
	want(t, err, errs.Invalid) // keranjang kosong
}

func TestCheckoutRejections(t *testing.T) {
	w := newWorld(t)
	ok(t, w.a.AddToCart(w.buyer.session, w.lamp, 2))
	ok(t, w.a.Product.ReduceStock(w.lamp, 4))
	_, err := w.a.PlaceOrder(PlaceOrderArgs{Session: w.buyer.session, HandoverType: order.Address, Address: "jl", PaymentMethod: "COD"})
	want(t, err, errs.Conflict)
	if ls, _ := w.a.Cart.Summary(w.buyer.id); len(ls) != 1 {
		t.Fatal("penolakan tidak boleh mengosongkan keranjang")
	}
	ok(t, w.a.Product.Archive(w.lamp, w.seller.id))
	_, err = w.a.GetQuote(w.buyer.session, order.Address)
	want(t, err, errs.Conflict)
}

func TestOrderLifecycleNotifications(t *testing.T) { // S34..S36
	w := newWorld(t)
	ok(t, w.a.AddToCart(w.buyer.session, w.lamp, 1))
	oid := w.place(t, order.Address)[0]
	kinds := func(user string) (ks []notification.Kind) {
		for _, n := range w.a.Notif.List(user, 50) {
			ks = append(ks, n.Kind)
		}
		return
	}
	ok(t, w.a.AcceptOrder(oid, w.seller.id))
	ok(t, w.a.MarkOrderReady(oid, w.seller.id))
	ok(t, w.a.MarkOrderReceived(oid, w.buyer.id))
	if len(kinds(w.buyer.id)) != 2 || len(kinds(w.seller.id)) != 2 { // ACCEPTED+READY | PLACED+RECEIVED
		t.Fatalf("buyer=%v seller=%v", kinds(w.buyer.id), kinds(w.seller.id))
	}
	ok(t, w.a.AddToCart(w.buyer.session, w.lamp, 1))
	o2 := func() string {
		ids, err := w.a.PlaceOrder(PlaceOrderArgs{Session: w.buyer.session, HandoverType: order.Address, Address: "jl", PaymentMethod: "QRIS_SIM"})
		ok(t, err)
		return ids[0]
	}()
	ok(t, w.a.ReportPayment(o2, w.buyer.id))
	ok(t, w.a.ConfirmPayment(o2, w.seller.id))
	if ks := kinds(w.buyer.id); ks[0] != notification.PaymentConfirmed {
		t.Fatalf("buyer = %v", ks)
	}
	if ks := kinds(w.seller.id); ks[0] != notification.PaymentReported {
		t.Fatalf("seller = %v", ks)
	}
}

func TestReviewsS14(t *testing.T) {
	w := newWorld(t)
	ok(t, w.a.AddToCart(w.buyer.session, w.lamp, 1))
	oid := w.place(t, order.Address)[0]
	d, _ := w.a.Order.Get(oid)
	item := d.Items[0].ID
	_, err := w.a.AddReview(w.buyer.session, item, w.lamp, 5, "bagus")
	want(t, err, errs.Forbidden)
	ok(t, w.a.AcceptOrder(oid, w.seller.id))
	ok(t, w.a.MarkOrderReady(oid, w.seller.id))
	ok(t, w.a.MarkOrderReceived(oid, w.buyer.id))
	rid, err := w.a.AddReview(w.buyer.session, item, w.lamp, 5, "bagus")
	ok(t, err)
	rs, err := w.a.SellerReviews(w.seller.session) // S31
	ok(t, err)
	if len(rs) != 1 {
		t.Fatalf("ulasan = %d", len(rs))
	}
	want(t, w.a.ReplyToReview(w.outsider.session, rid, "x"), errs.Forbidden) // S32
	ok(t, w.a.ReplyToReview(w.seller.session, rid, "terima kasih"))
	st, err := w.a.SellerStats(w.seller.session) // S30
	ok(t, err)
	if st.CompletedOrders != 1 || st.EarnedIDR != 50000 || st.Rating.Avg != 5 || st.Rating.Count != 1 || len(st.Products) != 1 {
		t.Fatalf("stats = %+v", st)
	}
	_, err = w.a.SellerStats(w.buyer.session)
	want(t, err, errs.Forbidden)
}

func TestCatalogS3S4S5(t *testing.T) {
	w := newWorld(t)
	list := func(b BrowseArgs) ([]product.Product, []string) {
		b.Page, b.PageSize = 1, 10
		ps, promoted, err := w.a.BrowseCatalog(b)
		ok(t, err)
		return ps, promoted
	}
	if ps, _ := list(BrowseArgs{}); len(ps) != 2 {
		t.Fatalf("semua = %d", len(ps))
	}
	if ps, _ := list(BrowseArgs{Session: w.buyer.session, CommunityOnly: true}); len(ps) != 1 || ps[0].Seller != w.seller.id {
		t.Fatalf("komunitas = %+v", ps)
	}
	_, _, err := w.a.BrowseCatalog(BrowseArgs{CommunityOnly: true, Page: 1, PageSize: 1})
	want(t, err, errs.Unauthenticated)
	if ps, _ := list(BrowseArgs{VerifiedOnly: true}); len(ps) != 0 {
		t.Fatal("belum ada penjual terverifikasi")
	}
	v, err := w.a.Verifier.Submit(w.seller.id, "http://bukti")
	ok(t, err)
	ok(t, w.a.ApproveVerification(w.admin.session, v))
	if ps, _ := list(BrowseArgs{VerifiedOnly: true}); len(ps) != 1 {
		t.Fatalf("terverifikasi = %d", len(ps))
	}
	if ps, _ := list(BrowseArgs{VerifiedOnly: true, Session: w.buyer.session, CommunityOnly: true}); len(ps) != 1 {
		t.Fatalf("gabungan = %d", len(ps))
	}
	_, err = w.a.ApplyPromotion(w.seller.session, w.lamp, 3)
	ok(t, err)
	if _, pr := list(BrowseArgs{}); len(pr) != 1 || pr[0] != w.lamp {
		t.Fatalf("promoted = %v", pr)
	}
}

func TestProductAccessAndTakedownS20(t *testing.T) {
	w := newWorld(t)
	in := product.Input{Title: "Lampu 2", PriceIDR: 60000, Stock: 3}
	want(t, w.a.UpdateProduct(w.buyer.session, w.lamp, in), errs.Forbidden)
	want(t, w.a.UpdateProduct(w.outsider.session, w.lamp, in), errs.Forbidden)
	ok(t, w.a.UpdateProduct(w.seller.session, w.lamp, in))
	ok(t, w.a.ArchiveProduct(w.seller.session, w.lamp))
	_, err := w.a.ApplyPromotion(w.seller.session, w.lamp, 3)
	want(t, err, errs.Forbidden)
	ok(t, w.a.UnarchiveProduct(w.seller.session, w.lamp))
	_, err = w.a.ApplyPromotion(w.buyer.session, w.lamp, 3)
	want(t, err, errs.Forbidden)
	_, err = w.a.ApplyPromotion(w.outsider.session, w.lamp, 3)
	want(t, err, errs.Forbidden)
	_, err = w.a.ApplyPromotion(w.seller.session, w.lamp, 3)
	ok(t, err)
	want(t, w.a.TakeDownProduct(w.seller.session, w.lamp, "x"), errs.Forbidden)
	ok(t, w.a.TakeDownProduct(w.admin.session, w.lamp, "melanggar"))
	if w.a.Promo.IsPromoted(w.lamp) {
		t.Fatal("promosi harus berakhir (S20)")
	}
}

func TestAdminSettingsS21S29(t *testing.T) {
	w := newWorld(t)
	want(t, w.a.SetSmallSellerShare(w.buyer.session, 20), errs.Forbidden)
	want(t, w.a.SetTotalSlots(w.buyer.session, 5), errs.Forbidden)
	_, err := w.a.OrderSummary(w.buyer.session, time.Unix(0, 0), time.Now())
	want(t, err, errs.Forbidden)
	ok(t, w.a.SetSmallSellerShare(w.admin.session, 20))
	ok(t, w.a.SetTotalSlots(w.admin.session, 5))
	if s := w.a.Promo.GetSetting(); s.TotalSlots != 5 || s.SmallSellerSharePercent != 20 {
		t.Fatalf("setting = %+v", s)
	}
	s, err := w.a.OrderSummary(w.admin.session, time.Unix(0, 0), time.Now().Add(time.Second))
	ok(t, err)
	if s != (order.Summary{}) {
		t.Fatalf("ringkasan = %+v", s)
	}
}

func TestVerificationRejectS18(t *testing.T) {
	w := newWorld(t)
	v, _ := w.a.Verifier.Submit(w.seller.id, "http://bukti")
	want(t, w.a.RejectVerification(w.buyer.session, v, "x"), errs.Forbidden)
	want(t, w.a.ApproveVerification(w.buyer.session, v), errs.Forbidden)
	ok(t, w.a.RejectVerification(w.admin.session, v, "buram"))
	if w.a.Verifier.StatusOf(w.seller.id) != "REJECTED" {
		t.Fatal("harus REJECTED")
	}
}

func TestRecommendationsS22(t *testing.T) {
	w := newWorld(t)
	if r, err := w.a.GetRecommendations(w.buyer.session); err != nil || len(r) != 0 {
		t.Fatalf("tanpa riwayat: %v %v", r, err)
	}
	ok(t, w.a.AddToCart(w.buyer.session, w.lamp, 1))
	w.place(t, order.Address)
	_, err := w.a.Product.Create(w.seller.id, product.Input{Title: "Stopkontak", PriceIDR: 10000, Stock: 2, CategoryIDs: []string{w.cat}})
	ok(t, err)
	if r, _ := w.a.GetRecommendations(w.buyer.session); len(r) != 0 {
		t.Fatal("tanpa persetujuan harus kosong")
	}
	ok(t, w.a.Promo.SetPersonalization(w.buyer.id, true))
	if r, _ := w.a.GetRecommendations(w.buyer.session); len(r) != 2 {
		t.Fatalf("rekomendasi = %d", len(r))
	}
}

func TestDeleteAccountCascadeS23toS28S37(t *testing.T) {
	w := newWorld(t)
	ok(t, w.a.AddToCart(w.buyer.session, w.lamp, 1))
	oid := w.place(t, order.Address)[0]
	want(t, w.a.DeleteAccount(w.buyer.session, pw), errs.Conflict)
	ok(t, w.a.CancelOrder(oid, w.buyer.id))
	want(t, w.a.DeleteAccount(w.buyer.session, "salah-salah"), errs.Unauthenticated)
	ok(t, w.a.DeleteAccount(w.buyer.session, pw))
	if _, err := w.a.Promo.GetPreferences(w.buyer.id); errs.CodeOf(err) != errs.NotFound {
		t.Fatalf("preferensi harus hilang: %v", err)
	}
	if _, err := w.a.Cart.Summary(w.buyer.id); errs.CodeOf(err) != errs.NotFound {
		t.Fatalf("keranjang harus hilang: %v", err)
	}
	if m, _ := w.a.Comm.Members(w.comm); len(m) != 1 {
		t.Fatalf("anggota = %v", m)
	}
	if d, _ := w.a.Order.Get(oid); d.Address != "" || d.Note != "" {
		t.Fatal("pesanan harus dianonimkan (S28)")
	}
	if len(w.a.Notif.List(w.buyer.id, 10)) != 0 {
		t.Fatal("notifikasi harus hilang (S37)")
	}
	_, err := w.a.Auth.GetUser(w.buyer.session)
	want(t, err, errs.Unauthenticated)
}

func TestPure(t *testing.T) {
	ps := []product.Product{{ID: "a", Seller: "s1", Title: "A", PriceIDR: 10, CategoryIDs: []string{"c2", "c1"}}, {ID: "b", Seller: "s2", Title: "B", PriceIDR: 20, CategoryIDs: []string{"c2"}}}
	g := GroupBySeller([]CartLine{{"a", 1}, {"zz", 1}, {"b", 2}}, ps)
	if len(g) != 2 || g[0].Seller != "s1" || g[1].Lines[0].Quantity != 2 {
		t.Fatalf("grup = %+v", g)
	}
	if c := MostBoughtCategory([]CartLine{{"a", 1}, {"b", 1}}, ps); c != "c2" {
		t.Fatalf("kategori = %q", c)
	}
	if c := MostBoughtCategory([]CartLine{{"a", 1}}, ps); c != "c1" { // seri: ID terkecil
		t.Fatalf("seri = %q", c)
	}
	if MostBoughtCategory(nil, ps) != "" || FeeFor(order.MeetingPoint) != 0 || FeeFor(order.Address) != 10000 || !IsSmallSeller(49) || IsSmallSeller(50) {
		t.Fatal("konstanta/kosong salah")
	}
	if domainOf("a@B.com") != "b.com" || domainOf("x") != "" {
		t.Fatal("domainOf salah")
	}
}
