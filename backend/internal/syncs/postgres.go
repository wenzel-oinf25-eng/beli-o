package syncs

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/cart"
	"belio/internal/concepts/chat"
	"belio/internal/concepts/community"
	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
	"belio/internal/concepts/paymentchannel"
	"belio/internal/concepts/product"
	"belio/internal/concepts/promotion"
	"belio/internal/concepts/review"
	"belio/internal/concepts/sellerverification"
	"belio/internal/concepts/upload"
	"belio/internal/errs"
)

// NewPostgresConcepts merangkai semua concept dengan penyimpanan PostgreSQL. Tidak ada lagi state di memori,
// sehingga restart server tidak menghilangkan data.
func NewPostgresConcepts(db *sql.DB, auth authentication.Options, promo promotion.Options) (*Concepts, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	var (
		c   Concepts
		err error
	)
	steps := []struct {
		name string
		do   func() error
	}{
		{"authentication", func() (e error) { c.Auth, e = authentication.NewWithDB(auth, db); return }},
		{"cart", func() (e error) { c.Cart, e = cart.NewWithDB(db); return }},
		{"chat", func() (e error) { c.Chat, e = chat.NewWithDB(db); return }},
		{"community", func() (e error) { c.Community, e = community.NewWithDB(db); return }},
		{"notification", func() (e error) { c.Notification, e = notification.NewWithDB(db); return }},
		{"order", func() (e error) { c.Order, e = order.NewWithDB(db); return }},
		{"paymentchannel", func() (e error) { c.Payment, e = paymentchannel.NewWithDB(db); return }},
		{"product", func() (e error) { c.Product, e = product.NewWithDB(db); return }},
		{"promotion", func() (e error) { c.Promotion, e = promotion.NewWithDB(db, promo); return }},
		{"review", func() (e error) { c.Review, e = review.NewWithDB(db); return }},
		{"upload", func() (e error) { c.Upload, e = upload.NewWithDB(db); return }},
		{"sellerverification", func() (e error) { c.Verification, e = sellerverification.NewWithDB(db); return }},
	}
	for _, s := range steps {
		if err = s.do(); err != nil {
			return nil, fmt.Errorf("concept %s: %w", s.name, err)
		}
	}
	c.DB = db // checkout dan pembatalan berjalan dalam satu transaksi (orders_tx.go)
	return &c, nil
}

// BackfillMemberships menyusulkan keanggotaan komunitas untuk pengguna terverifikasi yang domain emailnya
// cocok tetapi belum menjadi anggota (mis. akun dibuat sebelum komunitasnya ada, atau sebelum data komunitas
// disimpan di PostgreSQL). Idempoten: yang sudah anggota dilewati. Mengembalikan jumlah keanggotaan baru.
func (a *App) BackfillMemberships() int {
	joined := 0
	for _, u := range a.C.Auth.VerifiedUsers() {
		d := DomainOf(u.Email)
		if !a.C.Community.MatchesDomain(d) {
			continue
		}
		switch err := a.C.Community.JoinByDomain(u.ID, d); {
		case err == nil:
			joined++
		case errs.CodeOf(err) == errs.Conflict: // sudah anggota
		default:
			slog.Warn("backfill keanggotaan gagal", "user", u.ID, "err", err)
		}
	}
	return joined
}
