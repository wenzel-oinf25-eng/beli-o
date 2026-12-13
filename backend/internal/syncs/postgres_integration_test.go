package syncs_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/chat"
	"belio/internal/concepts/order"
	"belio/internal/concepts/paymentchannel"
	"belio/internal/concepts/promotion"
	"belio/internal/concepts/sellerverification"
	"belio/internal/database"
	"belio/internal/errs"
	"belio/internal/seed"
	"belio/internal/syncs"
)

const itpw = "rahasia123"

// upScripts membaca ../../migrations/*.sql dan mengambil bagian di antara "-- +goose Up" dan "-- +goose Down".
func upScripts(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../../migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("migrasi tidak ditemukan: %v", err)
	}
	sort.Strings(files)
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		txt := string(b)
		if i := strings.Index(txt, "-- +goose Up"); i >= 0 {
			txt = txt[i+len("-- +goose Up"):]
		}
		if i := strings.Index(txt, "-- +goose Down"); i >= 0 {
			txt = txt[:i]
		}
		out = append(out, txt)
	}
	return out
}

// openTestDB menyiapkan skema kosong pada DATABASE_URL_TEST (nama basis data wajib memuat "test" agar
// tes tidak menimpa data sungguhan) lalu menerapkan migrasi goose bagian Up. Dilewati bila variabel tidak diatur.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL_TEST")
	if dsn == "" {
		t.Skip("DATABASE_URL_TEST tidak diatur; tes PostgreSQL dilewati")
	}
	if !strings.Contains(dsn[strings.LastIndex(dsn, "/"):], "test") {
		t.Fatalf("nama basis data pada DATABASE_URL_TEST harus memuat \"test\": tes ini menghapus skema public")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	for _, f := range upScripts(t) {
		if _, err := db.Exec(f); err != nil {
			t.Fatalf("migrasi: %v", err)
		}
	}
	return db
}

// boot meniru start server: concept baru dari basis data yang sama (state memori tidak ikut).
func boot(t *testing.T, db *sql.DB) *syncs.App {
	t.Helper()
	c, err := syncs.NewPostgresConcepts(db, authentication.Options{}, promotion.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return syncs.New(c)
}

func login(t *testing.T, app *syncs.App, email string) (session, id string) {
	t.Helper()
	s, err := app.C.Auth.Login(email, itpw)
	if err != nil {
		t.Fatalf("login %s: %v", email, err)
	}
	u, err := app.UserOf(s)
	if err != nil {
		t.Fatal(err)
	}
	return s, u
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func productID(t *testing.T, app *syncs.App, title string) string {
	t.Helper()
	r, err := app.BrowseCatalog(syncs.BrowseArgs{Query: title, Page: 1, PageSize: 20})
	must(t, err)
	if len(r.Products) == 0 {
		t.Fatalf("produk %q tidak ditemukan", title)
	}
	return r.Products[0].ID
}

func stockOf(t *testing.T, app *syncs.App, pid string) int {
	t.Helper()
	p, err := app.C.Product.Get(pid)
	must(t, err)
	return p.Stock
}

func place(t *testing.T, app *syncs.App, session string, pointID string) ([]string, error) {
	return app.PlaceOrder(syncs.PlaceArgs{Session: session, HandoverType: order.MeetingPoint, HandoverPointID: pointID, PaymentMethod: order.QRISSim, PaymentProvider: "DANA"})
}

func TestPostgresVerificationAndOrderFlow(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	must(t, seed.Demo(app, itpw))

	buyerS, buyerID := login(t, app, "bima@kampus.ac.id")
	sellerS, sellerID := login(t, app, "sari@kampus.ac.id")
	_, _ = sellerS, buyerID
	pid := productID(t, app, "Lampu Belajar")

	// --- verifikasi penjual (admin menyetujui) lalu filter verifiedOnly ---
	rid, err := app.C.Verification.Submit(sellerID, "https://example.com/bukti.jpg")
	must(t, err)
	if st := app.C.Verification.StatusOf(sellerID); st != sellerverification.Pending {
		t.Fatalf("status = %s", st)
	}
	if _, err := app.C.Verification.Submit(sellerID, "x"); errs.CodeOf(err) != errs.Conflict {
		t.Fatalf("pengajuan ganda harus CONFLICT, dapat %v", err)
	}
	app.C.Auth.CreateAdmin("Admin", "admin2@belio.test", itpw)
	adminS, _ := login(t, app, "admin2@belio.test")
	must(t, app.ApproveVerification(adminS, rid))
	r, err := app.BrowseCatalog(syncs.BrowseArgs{VerifiedOnly: true, Page: 1, PageSize: 20})
	must(t, err)
	if len(r.Products) != 3 {
		t.Fatalf("verifiedOnly: %d produk, ingin 3 (milik Sari)", len(r.Products))
	}

	// --- pesanan: stok berkurang di basis data, notifikasi penjual, lalu restart ---
	before := stockOf(t, app, pid)
	must(t, app.AddToCart(buyerS, pid, 2))
	pts, err := app.ListMeetingPoints(buyerS)
	must(t, err)
	if len(pts) == 0 {
		t.Fatal("titik temu komunitas kosong")
	}
	ids, err := place(t, app, buyerS, pts[0].ID)
	must(t, err)
	if len(ids) != 1 {
		t.Fatalf("pesanan = %d", len(ids))
	}
	if got := stockOf(t, app, pid); got != before-2 {
		t.Fatalf("stok = %d, ingin %d", got, before-2)
	}

	app = boot(t, db) // RESTART
	buyerS, _ = login(t, app, "bima@kampus.ac.id")
	sellerS, _ = login(t, app, "sari@kampus.ac.id")
	if os := app.C.Order.List(buyerID); len(os) != 1 || os[0].Status != order.Pending || os[0].PaymentStatus != order.Unpaid {
		t.Fatalf("pesanan hilang setelah restart: %+v", os)
	}
	if n := app.C.Notification.UnreadCount(sellerID); n != 1 {
		t.Fatalf("notifikasi penjual = %d, ingin 1", n)
	}
	if st := app.C.Verification.StatusOf(sellerID); st != sellerverification.Approved {
		t.Fatalf("verifikasi hilang setelah restart: %s", st)
	}
	if got := stockOf(t, app, pid); got != before-2 {
		t.Fatalf("stok setelah restart = %d", got)
	}

	// --- pembayaran QRIS, terima, siap, diterima ---
	oid := ids[0]
	must(t, app.ReportPayment(buyerS, oid))
	if err := app.ReportPayment(buyerS, oid); errs.CodeOf(err) != errs.Conflict {
		t.Fatalf("lapor ganda harus CONFLICT, dapat %v", err)
	}
	must(t, app.ConfirmPayment(sellerS, oid))
	must(t, app.AcceptOrder(sellerS, oid))
	must(t, app.MarkOrderReady(sellerS, oid))
	must(t, app.MarkOrderReceived(buyerS, oid))
	d, err := app.C.Order.Get(oid)
	must(t, err)
	if d.Status != order.Received || d.PaymentStatus != order.Confirmed || len(d.Items) != 1 || d.Items[0].Quantity != 2 {
		t.Fatalf("detail pesanan salah: %+v", d)
	}
	if rep := app.C.Order.SellerSummary(sellerID); rep.CompletedOrders != 1 || rep.EarnedIDR != 2*45000 {
		t.Fatalf("ringkasan penjual: %+v", rep)
	}

	// --- ulasan: simpan, tolak ganda, balasan, ringkasan; semua selamat dari restart ---
	rv, err := app.AddReview(buyerS, d.Items[0].ID, pid, 5, "Mantap")
	must(t, err)
	if _, err := app.AddReview(buyerS, d.Items[0].ID, pid, 4, "lagi"); errs.CodeOf(err) != errs.Conflict {
		t.Fatalf("ulasan ganda harus CONFLICT, dapat %v", err)
	}
	must(t, app.ReplyToReview(sellerS, rv, "Terima kasih"))

	// --- promosi ---
	promoID, err := app.ApplyPromotion(sellerS, pid, 3)
	must(t, err)
	if _, err := app.ApplyPromotion(sellerS, pid, 3); errs.CodeOf(err) != errs.Conflict {
		t.Fatalf("promosi ganda harus CONFLICT, dapat %v", err)
	}

	app = boot(t, db) // RESTART kedua
	if got := app.C.Review.RatingSummary([]string{pid})[pid]; got.Count != 1 || got.Avg != 5 {
		t.Fatalf("ringkasan rating: %+v", got)
	}
	if rs := app.C.Review.List(pid); len(rs) != 1 || rs[0].Reply != "Terima kasih" || rs[0].RepliedAt == nil {
		t.Fatalf("ulasan/balasan hilang: %+v", rs)
	}
	if !app.C.Promotion.IsPromoted(pid) {
		t.Fatal("promosi hilang setelah restart")
	}
	if ps := app.C.Promotion.ListBySeller(sellerID); len(ps) != 1 || ps[0].ID != promoID {
		t.Fatalf("daftar promosi: %+v", ps)
	}
	br, err := app.BrowseCatalog(syncs.BrowseArgs{Page: 1, PageSize: 20})
	must(t, err)
	found := false
	for _, p := range br.PromotedIDs {
		found = found || p == pid
	}
	if !found {
		t.Fatal("label promosi tidak muncul di katalog")
	}
}

// Dua pembeli serentak memperebutkan stok terakhir: tepat satu yang berhasil, stok tidak negatif.
func TestPostgresLastStockRace(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	must(t, seed.Demo(app, itpw))
	pid := productID(t, app, "Jaket Almamater") // stok 1
	if s := stockOf(t, app, pid); s != 1 {
		t.Fatalf("stok awal = %d", s)
	}
	b1, _ := login(t, app, "bima@kampus.ac.id")
	b2, _ := login(t, app, "citra@kampus.ac.id")
	pts, err := app.ListMeetingPoints(b1)
	must(t, err)
	must(t, app.AddToCart(b1, pid, 1))
	must(t, app.AddToCart(b2, pid, 1))

	var wg sync.WaitGroup
	res := make([]error, 2)
	for i, s := range []string{b1, b2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, res[i] = place(t, app, s, pts[0].ID)
		}()
	}
	wg.Wait()
	ok := 0
	for _, e := range res {
		if e == nil {
			ok++
		} else if errs.CodeOf(e) != errs.Conflict {
			t.Fatalf("galat tak terduga: %v", e)
		}
	}
	if ok != 1 {
		t.Fatalf("berhasil = %d, ingin tepat 1 (hasil: %v)", ok, res)
	}
	if s := stockOf(t, app, pid); s != 0 {
		t.Fatalf("stok akhir = %d, ingin 0", s)
	}
}

// Batalkan pesanan mengembalikan stok dan memberi tahu pihak lawan; hapus akun menghormati pesanan terbuka.
func TestPostgresCancelRestoresStock(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	must(t, seed.Demo(app, itpw))
	pid := productID(t, app, "Rak Buku")
	before := stockOf(t, app, pid)
	bs, buyerID := login(t, app, "bima@kampus.ac.id")
	_, sellerID := login(t, app, "rudi@kampus.ac.id")
	pts, _ := app.ListMeetingPoints(bs)
	must(t, app.AddToCart(bs, pid, 2))
	ids, err := place(t, app, bs, pts[0].ID)
	must(t, err)
	if err := app.DeleteAccount(bs, itpw); errs.CodeOf(err) != errs.Conflict {
		t.Fatalf("hapus akun dengan pesanan terbuka harus CONFLICT, dapat %v", err)
	}
	must(t, app.CancelOrder(bs, ids[0]))
	if got := stockOf(t, app, pid); got != before {
		t.Fatalf("stok = %d, ingin %d", got, before)
	}
	if err := app.CancelOrder(bs, ids[0]); errs.CodeOf(err) != errs.Conflict {
		t.Fatalf("batal dua kali harus CONFLICT, dapat %v", err)
	}
	if n := app.C.Notification.UnreadCount(sellerID); n != 2 { // pesanan masuk + dibatalkan
		t.Fatalf("notifikasi penjual = %d, ingin 2", n)
	}
	must(t, app.DeleteAccount(bs, itpw))
	if n := app.C.Notification.UnreadCount(buyerID); n != 0 {
		t.Fatalf("notifikasi pembeli seharusnya terhapus, dapat %d", n)
	}
	if cs := app.C.Community.CommunityOf(buyerID); len(cs) != 0 {
		t.Fatal("keanggotaan seharusnya terhapus")
	}
}

// Pengguna yang sudah terverifikasi sebelum komunitasnya ada disusulkan lewat BackfillMemberships.
func TestPostgresBackfillMemberships(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	for _, e := range []string{"a@kampus.ac.id", "b@kampus.ac.id", "c@gmail.com"} {
		reg, err := app.Register("Pengguna", e, itpw, authentication.Buyer)
		must(t, err)
		must(t, app.VerifyEmail(reg.VerificationToken))
	}
	if n := app.BackfillMemberships(); n != 0 {
		t.Fatalf("belum ada komunitas, tetapi bergabung %d", n)
	}
	cid, err := app.C.Community.Create("Kampus", "Kota")
	must(t, err)
	must(t, app.C.Community.AddDomain(cid, "KAMPUS.ac.id"))
	if n := app.BackfillMemberships(); n != 2 {
		t.Fatalf("seharusnya 2 yang disusulkan, dapat %d", n)
	}
	if n := app.BackfillMemberships(); n != 0 {
		t.Fatalf("idempoten: dapat %d", n)
	}
	ms, err := app.C.Community.Members(cid)
	must(t, err)
	if len(ms) != 2 {
		t.Fatalf("anggota = %d", len(ms))
	}
	// Pendaftar baru setelah komunitas ada langsung masuk saat verifikasi (S02).
	reg, err := app.Register("Baru", "d@kampus.ac.id", itpw, authentication.Buyer)
	must(t, err)
	must(t, app.VerifyEmail(reg.VerificationToken))
	if ms, _ := app.C.Community.Members(cid); len(ms) != 3 {
		t.Fatalf("anggota setelah daftar baru = %d, ingin 3", len(ms))
	}
}

func code(t *testing.T, err error, want errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != want {
		t.Fatalf("galat = %v, ingin kode %q", err, want)
	}
}

// Perilaku tepi tiap concept pada PostgreSQL harus sama dengan versi memori.
func TestPostgresConceptEdges(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c, err := syncs.NewPostgresConcepts(db, authentication.Options{}, promotion.Options{Now: func() time.Time { return now }, TotalSlots: 2, SmallSellerSharePercent: 50})
	must(t, err)

	// Notification
	n1, err := c.Notification.Notify("u1", "ORDER_PLACED", "o1")
	must(t, err)
	_, err = c.Notification.Notify("u1", "ORDER_READY", "")
	must(t, err)
	_, err = c.Notification.Notify(" ", "ORDER_READY", "")
	code(t, err, errs.Invalid)
	if got := c.Notification.UnreadCount("u1"); got != 2 {
		t.Fatalf("belum dibaca = %d", got)
	}
	code(t, c.Notification.MarkRead(n1, "orang-lain"), errs.NotFound)
	must(t, c.Notification.MarkRead(n1, "u1"))
	if got := c.Notification.UnreadCount("u1"); got != 1 {
		t.Fatalf("belum dibaca = %d", got)
	}
	c.Notification.MarkAllRead("u1")
	if got := c.Notification.UnreadCount("u1"); got != 0 {
		t.Fatalf("belum dibaca = %d", got)
	}
	if l := c.Notification.List("u1", 1); len(l) != 1 {
		t.Fatalf("limit tidak dihormati: %d", len(l))
	}
	c.Notification.RemoveByUser("u1")
	if l := c.Notification.List("u1", 0); len(l) != 0 {
		t.Fatal("RemoveByUser tidak menghapus")
	}

	// Community
	cid, err := c.Community.Create("A", "Kota")
	must(t, err)
	_, err = c.Community.Create("A", "Lain")
	code(t, err, errs.Conflict)
	_, err = c.Community.Create("", "x")
	code(t, err, errs.Invalid)
	code(t, c.Community.AddDomain("nope", "a.id"), errs.NotFound)
	code(t, c.Community.AddDomain(cid, " "), errs.Invalid)
	must(t, c.Community.AddDomain(cid, "A.ID"))
	code(t, c.Community.AddDomain(cid, "a.id"), errs.Conflict)
	code(t, c.Community.JoinByDomain("u1", "zzz.id"), errs.NotFound)
	must(t, c.Community.JoinByDomain("u1", "a.id"))
	code(t, c.Community.JoinByDomain("u1", "a.id"), errs.Conflict)
	must(t, c.Community.JoinByDomain("u2", "A.id"))
	if f := c.Community.FellowMembers("u1"); len(f) != 2 || f[0] != "u1" || f[1] != "u2" {
		t.Fatalf("sesama anggota = %v", f)
	}
	if f := c.Community.FellowMembers("asing"); len(f) != 0 {
		t.Fatalf("pengguna tanpa komunitas = %v", f)
	}
	if _, err := c.Community.Members("nope"); errs.CodeOf(err) != errs.NotFound {
		t.Fatal("Members komunitas tak ada harus NOT_FOUND")
	}
	code(t, c.Community.Leave("u9", cid), errs.NotFound)
	must(t, c.Community.Leave("u2", cid))
	c.Community.RemoveUser("u1")
	if cs := c.Community.CommunityOf("u1"); len(cs) != 0 {
		t.Fatal("RemoveUser tidak menghapus")
	}

	// SellerVerification
	_, err = c.Verification.Submit("s1", " ")
	code(t, err, errs.Invalid)
	r1, err := c.Verification.Submit("s1", "u")
	must(t, err)
	code(t, c.Verification.Reject(r1, "adm", " "), errs.Invalid)
	code(t, c.Verification.Reject("nope", "adm", "x"), errs.NotFound)
	must(t, c.Verification.Reject(r1, "adm", "buram"))
	code(t, c.Verification.Approve(r1, "adm"), errs.Conflict)
	if st := c.Verification.StatusOf("s1"); st != sellerverification.Rejected {
		t.Fatalf("status = %s", st)
	}
	if st := c.Verification.StatusOf("baru"); st != sellerverification.Unverified {
		t.Fatalf("status = %s", st)
	}
	r2, err := c.Verification.Submit("s1", "u2") // boleh ajukan ulang setelah ditolak
	must(t, err)
	must(t, c.Verification.Approve(r2, "adm"))
	if l := c.Verification.List(sellerverification.Rejected); len(l) != 1 || l[0].RejectionReason != "buram" || l[0].ReviewedAt == nil {
		t.Fatalf("daftar ditolak = %+v", l)
	}
	if l := c.Verification.List(""); len(l) != 2 {
		t.Fatalf("semua = %d", len(l))
	}
	if l := c.Verification.List(sellerverification.Unverified); len(l) != 0 {
		t.Fatal("UNVERIFIED tidak pernah tersimpan")
	}
	if a := c.Verification.ApprovedSellers([]string{"x", "s1", "s1"}); len(a) != 2 {
		t.Fatalf("terverifikasi = %v", a)
	}

	// Promotion: 2 slot, 50% untuk penjual kecil (cadangan 1)
	_, err = c.Promotion.Apply("s1", "l0", 0, false)
	code(t, err, errs.Invalid)
	p1, err := c.Promotion.Apply("s1", "l1", 1, false)
	must(t, err)
	_, err = c.Promotion.Apply("s1", "l1", 1, false)
	code(t, err, errs.Conflict)
	_, err = c.Promotion.Apply("s2", "l2", 1, false)
	code(t, err, errs.Conflict) // slot non-kecil penuh (cadangan untuk penjual kecil)
	p3, err := c.Promotion.Apply("s3", "l3", 1, true)
	must(t, err)
	_, err = c.Promotion.Apply("s4", "l4", 1, true)
	code(t, err, errs.Conflict) // slot penuh
	code(t, c.Promotion.Cancel(p1, "s9"), errs.Forbidden)
	code(t, c.Promotion.Cancel("nope", "s1"), errs.NotFound)
	must(t, c.Promotion.Cancel(p1, "s1"))
	code(t, c.Promotion.Cancel(p1, "s1"), errs.Conflict)
	if got := c.Promotion.PromotedAmong([]string{"l3", "l1", "lx"}); len(got) != 1 || got[0] != "l3" {
		t.Fatalf("dipromosikan = %v", got)
	}
	now = now.Add(48 * time.Hour)
	if got := c.Promotion.IsPromoted("l3"); got {
		t.Fatal("promosi lewat masa berlaku tidak boleh tampil")
	}
	if n := c.Promotion.ExpireDue(); n != 1 {
		t.Fatalf("kedaluwarsa = %d", n)
	}
	if ps := c.Promotion.ListBySeller("s3"); len(ps) != 1 || ps[0].ID != p3 || ps[0].Status != promotion.Expired {
		t.Fatalf("promosi s3 = %+v", ps)
	}
	code(t, c.Promotion.SetSmallSellerShare(101), errs.Invalid)
	code(t, c.Promotion.SetTotalSlots(-1), errs.Invalid)
	must(t, c.Promotion.SetTotalSlots(7))
	must(t, c.Promotion.SetSmallSellerShare(10))
	if st := c.Promotion.GetSetting(); st.TotalSlots != 7 || st.SmallSellerSharePercent != 10 {
		t.Fatalf("pengaturan = %+v", st)
	}
	// pengaturan bertahan setelah concept dibuat ulang (tidak ditimpa default)
	c2, err := syncs.NewPostgresConcepts(db, authentication.Options{}, promotion.Options{})
	must(t, err)
	if st := c2.Promotion.GetSetting(); st.TotalSlots != 7 {
		t.Fatalf("pengaturan ditimpa saat restart: %+v", st)
	}
	// Preferensi
	_, err = c.Promotion.GetPreferences("u1")
	code(t, err, errs.NotFound)
	code(t, c.Promotion.SetPersonalization("u1", true), errs.NotFound)
	code(t, c.Promotion.SetNotificationFrequency("u1", promotion.Weekly), errs.NotFound)
	must(t, c.Promotion.InitializePreferences("u1"))
	code(t, c.Promotion.InitializePreferences("u1"), errs.Conflict)
	code(t, c.Promotion.SetNotificationFrequency("u1", "HARIAN"), errs.Invalid)
	must(t, c.Promotion.SetNotificationFrequency("u1", promotion.EveryPromo))
	must(t, c.Promotion.SetPersonalization("u1", true))
	if p, err := c.Promotion.GetPreferences("u1"); err != nil || !p.PersonalizationEnabled || p.PromoNotificationFrequency != promotion.EveryPromo {
		t.Fatalf("preferensi = %+v %v", p, err)
	}
	c.Promotion.RemovePreferences("u1")
	_, err = c.Promotion.GetPreferences("u1")
	code(t, err, errs.NotFound)

	// Order: titik temu, validasi, ringkasan admin, anonimisasi
	_, err = c.Order.AddHandoverPoint(" ", "", cid)
	code(t, err, errs.Invalid)
	hp, err := c.Order.AddHandoverPoint("Gerbang", "Dekat satpam", cid)
	must(t, err)
	if l := c.Order.ListHandoverPoints(cid); len(l) != 1 || l[0].ID != hp || l[0].Description != "Dekat satpam" {
		t.Fatalf("titik temu = %+v", l)
	}
	lines := []order.Line{{Item: "i1", TitleSnapshot: "Buku", UnitPriceIDR: 10000, Quantity: 3}}
	_, err = c.Order.Place("b1", "b1", lines, order.MeetingPoint, hp, "", "", order.COD, 1000, 0)
	code(t, err, errs.Invalid) // pembeli = penjual
	_, err = c.Order.Place("b1", "s1", lines, order.MeetingPoint, "nope", "", "", order.COD, 1000, 0)
	code(t, err, errs.Invalid)
	_, err = c.Order.Place("b1", "s1", lines, order.Address, "", " ", "", order.COD, 1000, 5000)
	code(t, err, errs.Invalid)
	oid, err := c.Order.Place("b1", "s1", lines, order.Address, "", "Jl. Mawar 1", "lantai 2", order.COD, 1000, 5000)
	must(t, err)
	d, err := c.Order.Get(oid)
	must(t, err)
	if d.TotalIDR != 36000 || d.Address != "Jl. Mawar 1" || d.Note != "lantai 2" || d.HandoverPoint != "" || d.PaymentStatus != order.Unpaid {
		t.Fatalf("detail = %+v", d.Row)
	}
	_, err = c.Order.Get("nope")
	code(t, err, errs.NotFound)
	code(t, c.Order.Accept(oid, "s9"), errs.Conflict)
	code(t, c.Order.Accept("nope", "s1"), errs.NotFound)
	code(t, c.Order.ReportPayment(oid, "b1"), errs.Conflict) // COD
	code(t, c.Order.Cancel(oid, "asing"), errs.Forbidden)
	must(t, c.Order.SetHandoverPointActive(hp, false))
	code(t, c.Order.SetHandoverPointActive("nope", true), errs.NotFound)
	if l := c.Order.ListHandoverPoints(cid); len(l) != 0 {
		t.Fatal("titik temu nonaktif tidak boleh tampil")
	}
	_, err = c.Order.Place("b1", "s1", lines, order.MeetingPoint, hp, "", "", order.COD, 1000, 0)
	code(t, err, errs.Invalid)
	if ok, err := c.Order.IsItemReceived(d.Items[0].ID, "b1"); err != nil || ok {
		t.Fatalf("IsItemReceived = %v %v", ok, err)
	}
	_, err = c.Order.IsItemReceived("nope", "b1")
	code(t, err, errs.NotFound)
	code(t, c.Order.Anonymize("b1"), errs.Conflict) // masih terbuka
	must(t, c.Order.Cancel(oid, "s1"))
	must(t, c.Order.Anonymize("b1"))
	if d, _ := c.Order.Get(oid); d.Address != "" || d.Note != "" {
		t.Fatalf("alamat/catatan tidak dikosongkan: %+v", d.Row)
	}
	rep, err := c.Order.Summary(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	must(t, err)
	if rep.OrderCount != 1 || rep.TotalIDR != 0 || rep.ActiveSellers != 1 {
		t.Fatalf("ringkasan = %+v", rep)
	}
	_, err = c.Order.Summary(now, now.Add(-time.Hour))
	code(t, err, errs.Invalid)
}

func TestPostgresVerificationForm(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	must(t, seed.Demo(app, itpw))
	sess, sari := login(t, app, "sari@kampus.ac.id")
	adminSess, _ := login(t, app, "admin@belio.test")
	form := sellerverification.Form{StoreName: "Toko Sari", OwnerName: "Sari Dewi", Phone: "081234567890", IDType: "KTP", NIK: "3578123456789012", Category: "Buku", ShopDesc: "Buku kuliah", Reason: "Saya menjual buku dan perlengkapan kuliah bekas."}
	png := sellerverification.Image{ContentType: "image/png", Data: []byte{0x89, 'P', 'N', 'G', 1, 2, 3, 0, 255}}
	jpg := sellerverification.Image{ContentType: "image/jpeg", Data: []byte{0xff, 0xd8, 0xff, 9}}

	// Gagal validasi: tidak ada baris atau foto yang tersisa.
	_, err := app.C.Verification.SubmitForm(sari, sellerverification.Form{}, png, nil)
	code(t, err, errs.Invalid)
	var n int
	must(t, db.QueryRow(`SELECT count(*) FROM "VerificationDocument"`).Scan(&n))
	if n != 0 {
		t.Fatalf("foto tersisa setelah gagal validasi: %d", n)
	}

	rid, err := app.C.Verification.SubmitForm(sari, form, png, &jpg)
	must(t, err)
	// Pengajuan kedua serentak/berurutan ditolak dan tidak meninggalkan foto yatim.
	_, err = app.C.Verification.SubmitForm(sari, form, png, nil)
	code(t, err, errs.Conflict)
	must(t, db.QueryRow(`SELECT count(*) FROM "VerificationDocument"`).Scan(&n))
	if n != 2 {
		t.Fatalf("jumlah foto = %d, ingin 2", n)
	}

	views, err := app.ListVerifications(adminSess, sellerverification.Pending, "")
	must(t, err)
	if len(views) != 1 || views[0].ID != rid || views[0].StoreName != "Toko Sari" || views[0].NIK != "3578123456789012" || views[0].Category != "Buku" || views[0].ShopDesc != "Buku kuliah" || views[0].SellerEmail != "sari@kampus.ac.id" || views[0].ProductCount < 1 {
		t.Fatalf("daftar admin = %+v", views)
	}
	if _, err := app.ListVerifications(sess, "", ""); errs.CodeOf(err) != errs.Forbidden {
		t.Fatalf("penjual membaca antrean: %v", err)
	}
	d, err := app.C.Verification.Document(views[0].IDDocument)
	must(t, err)
	if d.Seller != sari || d.ContentType != "image/png" || string(d.Data) != string(png.Data) {
		t.Fatalf("dokumen = %+v", d)
	}
	// Data bertahan setelah restart.
	app2 := boot(t, db)
	if v2, _ := app2.ListVerifications(adminSess, "", "sari"); len(v2) != 1 {
		t.Fatalf("setelah restart: %d", len(v2))
	}
	must(t, app.ApproveVerification(adminSess, rid))

	// Hapus akun menghapus foto.
	must(t, app.DeleteAccount(sess, itpw))
	must(t, db.QueryRow(`SELECT count(*) FROM "VerificationDocument" WHERE "sellerId" = $1`, sari).Scan(&n))
	if n != 0 {
		t.Fatalf("foto tersisa setelah akun dihapus: %d", n)
	}
}

func TestPostgresCommunitySubdomainAndSeededCampuses(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	var n int
	must(t, db.QueryRow(`SELECT count(*) FROM "Community" WHERE "name" = 'Universitas Katolik Widya Mandala Surabaya'`).Scan(&n))
	if n != 1 {
		t.Fatalf("kampus bawaan dari migrasi tidak ada")
	}
	if !app.C.Community.MatchesDomain("student.ukwms.ac.id") || !app.C.Community.MatchesDomain("ukwms.ac.id") {
		t.Fatal("domain kampus dan subdomain-nya harus cocok")
	}
	if app.C.Community.MatchesDomain("notukwms.ac.id") || app.C.Community.MatchesDomain("ac.id") {
		t.Fatal("domain yang hanya mirip tidak boleh cocok")
	}
	reg, err := app.Register("Mhs", "mhs@student.ukwms.ac.id", itpw, authentication.Buyer)
	must(t, err)
	must(t, app.VerifyEmail(reg.VerificationToken))
	sess, _ := login(t, app, "mhs@student.ukwms.ac.id")
	cs, err := app.C.Community.CommunityOf(mustUser(t, app, sess)), error(nil)
	must(t, err)
	if len(cs) != 1 || cs[0].Name != "Universitas Katolik Widya Mandala Surabaya" {
		t.Fatalf("komunitas = %+v", cs)
	}
}

func mustUser(t *testing.T, app *syncs.App, session string) string {
	t.Helper()
	u, err := app.UserOf(session)
	must(t, err)
	return u
}

func TestPostgresChatAndUpload(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	must(t, seed.Demo(app, itpw))
	_, sari := login(t, app, "sari@kampus.ac.id")
	_, bima := login(t, app, "bima@kampus.ac.id")

	// Chat: penjual tidak bisa memulai; pembeli memulai; baca menandai terbaca; bertahan setelah restart.
	_, err := app.C.Chat.Send(bima, sari, sari, "duluan")
	code(t, err, errs.Forbidden)
	_, err = app.C.Chat.Send(bima, sari, bima, "  Masih ada?  ")
	must(t, err)
	_, err = app.C.Chat.Send(bima, sari, sari, "Ada")
	must(t, err)
	app2 := boot(t, db)
	if th := app2.C.Chat.Thread(bima, sari); len(th) != 2 || th[0].Body != "Masih ada?" || th[1].Sender != sari {
		t.Fatalf("thread setelah restart = %+v", th)
	}
	if app2.C.Chat.UnreadCount(sari) != 1 || app2.C.Chat.UnreadCount(bima) != 1 {
		t.Fatalf("unread s=%d b=%d", app2.C.Chat.UnreadCount(sari), app2.C.Chat.UnreadCount(bima))
	}
	app2.C.Chat.MarkRead(bima, sari, sari)
	if app2.C.Chat.UnreadCount(sari) != 0 || app2.C.Chat.UnreadCount(bima) != 1 {
		t.Fatal("markRead hanya untuk pesan lawan bicara")
	}
	cs := app2.C.Chat.Conversations(sari, chat.AsSeller)
	if len(cs) != 1 || cs[0].Buyer != bima || cs[0].Last.Body != "Ada" {
		t.Fatalf("daftar percakapan = %+v", cs)
	}

	// Upload: bolak-balik isi biner utuh; privat tetap tersimpan dengan pemilik.
	data := []byte{0x89, 'P', 'N', 'G', 0, 1, 2, 255}
	fid, err := app.C.Upload.Put(sari, "private", "image/png", data)
	must(t, err)
	f, err := app2.C.Upload.Get(fid)
	must(t, err)
	if f.Owner != sari || f.Purpose != "private" || string(f.Data) != string(data) {
		t.Fatalf("berkas = %+v", f)
	}
	_, err = app.C.Upload.Put(sari, "x", "image/png", data)
	code(t, err, errs.Invalid)

	// Hapus akun membersihkan pesan dan berkas.
	sess, _ := login(t, app, "sari@kampus.ac.id")
	must(t, app.DeleteAccount(sess, itpw))
	if _, err := app.C.Upload.Get(fid); errs.CodeOf(err) != errs.NotFound {
		t.Fatalf("berkas harus terhapus: %v", err)
	}
	if len(app.C.Chat.Thread(bima, sari)) != 0 {
		t.Fatal("pesan harus terhapus")
	}
}

func TestPostgresPaymentChannels(t *testing.T) {
	db := openTestDB(t)
	app := boot(t, db)
	must(t, seed.Demo(app, itpw))
	_, sari := login(t, app, "sari@kampus.ac.id")
	bimaSess, bima := login(t, app, "bima@kampus.ac.id")

	code(t, app.C.Payment.Replace(sari, []paymentchannel.Input{{Method: "QRIS_SIM", Provider: "BRI"}}), errs.Invalid)
	must(t, app.C.Payment.Replace(sari, []paymentchannel.Input{
		{Method: "PAYLATER_SIM", Provider: "Kredivo"}, {Method: "TRANSFER_SIM", Provider: "BCA", AccountName: "Sari D", AccountNo: "123 456"}}))
	must(t, app.C.Payment.Replace(sari, []paymentchannel.Input{{Method: "PAYLATER_SIM", Provider: "Kredivo"}, {Method: "TRANSFER_SIM", Provider: "BCA", AccountName: "Sari D", AccountNo: "123 456"}}))
	cs, err := app.C.Payment.ListBySeller(sari)
	must(t, err)
	if len(cs) != 2 {
		t.Fatalf("kanal = %+v", cs)
	}
	if ok, _ := app.C.Payment.Supports(sari, "QRIS_SIM", "DANA"); ok {
		t.Fatal("QRIS tidak terdaftar harus ditolak")
	}

	// Pesanan paylater: enum baru dan penyedia tersimpan, bertahan setelah restart.
	item := ""
	for _, p := range app.C.Product.ListBySeller(sari, "ACTIVE") {
		item = p.ID
		break
	}
	must(t, app.AddToCart(bimaSess, item, 1))
	_, err = app.PlaceOrder(syncs.PlaceArgs{Session: bimaSess, HandoverType: order.Address, Address: "Jl. Kos 1", PaymentMethod: order.PaylaterSim, PaymentProvider: "BCA"})
	code(t, err, errs.Conflict)
	ids, err := app.PlaceOrder(syncs.PlaceArgs{Session: bimaSess, HandoverType: order.Address, Address: "Jl. Kos 1", PaymentMethod: order.PaylaterSim, PaymentProvider: "Kredivo"})
	must(t, err)
	app2 := boot(t, db)
	m, err := app2.C.Payment.ProvidersOf(ids)
	must(t, err)
	if m[ids[0]] != "Kredivo" {
		t.Fatalf("penyedia = %v", m)
	}
	d, err := app2.C.Order.Get(ids[0])
	must(t, err)
	if d.PaymentMethod != order.PaylaterSim || d.Buyer != bima {
		t.Fatalf("pesanan = %+v", d.Row)
	}
	must(t, app2.C.Payment.RemoveBySeller(sari))
	if cs, _ := app2.C.Payment.ListBySeller(sari); len(cs) != 0 {
		t.Fatalf("kanal tersisa: %+v", cs)
	}
}
