// Package syncs: lapisan orkestrasi (S01..S37). Satu-satunya tempat yang boleh mengenal beberapa concept sekaligus.
// Berbeda dari versi TypeScript yang memakai bus kejadian, di sini setiap aksi yang memicu cascade dibungkus metode
// eksplisit pada App: concept dipanggil, lalu cascade-nya dijalankan berurutan.
package syncs

import (
	"strings"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/cart"
	"belio/internal/concepts/community"
	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/concepts/promotion"
	"belio/internal/concepts/review"
	"belio/internal/concepts/sellerverification"
)

// Nilai konstanta B5.
const (
	ServiceFeeIDR       = 1250
	MeetingPointFeeIDR  = 0
	AddressFeeIDR       = 10000 // perkiraan
	SmallSellerMaxOrder = 50    // asumsi tim
)

func FeeFor(handoverType string) int {
	if handoverType == order.MeetingPoint {
		return MeetingPointFeeIDR
	}
	return AddressFeeIDR
}

func IsSmallSeller(completed int) bool { return completed < SmallSellerMaxOrder }

type App struct {
	Auth     *authentication.Store
	Cart     *cart.Cart
	Comm     *community.Store
	Notif    *notification.Store
	Order    *order.Concept
	Product  *product.Concept
	Promo    *promotion.Store
	Review   *review.Store
	Verifier *sellerverification.Store
}

func New(now func() time.Time) *App {
	return &App{
		Auth:     authentication.New(authentication.Options{Now: now}),
		Cart:     cart.New(now),
		Comm:     community.New(now),
		Notif:    notification.New(now),
		Order:    order.New(now),
		Product:  product.New(now),
		Promo:    promotion.New(promotion.Options{Now: now}),
		Review:   review.New(now),
		Verifier: sellerverification.New(now),
	}
}

func domainOf(email string) string {
	if i := strings.LastIndex(email, "@"); i >= 0 {
		return strings.ToLower(email[i+1:])
	}
	return ""
}
