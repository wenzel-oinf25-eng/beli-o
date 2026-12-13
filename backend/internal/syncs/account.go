package syncs

import (
	"math"
	"strings"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/product"
	"belio/internal/concepts/review"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

// Register (S01): setelah akun dibuat, preferensi awal dibuat (personalisasi mati).
func (a *App) Register(name, email, password string, role authentication.Role) (authentication.Registration, error) {
	reg, err := a.C.Auth.Register(name, email, password, role)
	if err != nil {
		return reg, err
	}
	return reg, a.C.Promotion.InitializePreferences(reg.User)
}

// VerifyEmail (S02): setelah email terverifikasi, pengguna masuk komunitas bila domain cocok.
func (a *App) VerifyEmail(token string) error {
	userID, err := a.C.Auth.VerifyEmail(token)
	if err != nil {
		return err
	}
	p, err := a.C.Auth.ProfileOf(userID)
	if err != nil {
		return err
	}
	d := DomainOf(p.Email)
	if a.C.Community.MatchesDomain(d) {
		return a.C.Community.JoinByDomain(userID, d)
	}
	return nil
}

// DeleteAccount (S23, dengan cascade S24 sampai S28 dan S37): requires tidak ada pesanan terbuka.
func (a *App) DeleteAccount(session, password string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	for _, o := range a.C.Order.List(user) {
		if isOpen(o.Status) {
			return errs.New(errs.Conflict, "Masih ada pesanan terbuka")
		}
	}
	if err := a.C.Auth.DeleteAccount(user, password); err != nil {
		return err
	}
	a.C.Promotion.RemovePreferences(user)
	a.C.Cart.DeleteCart(user)
	a.C.Community.RemoveUser(user)
	a.C.Review.RemoveByBuyer(user)
	if err := a.C.Order.Anonymize(user); err != nil {
		return err
	}
	a.C.Notification.RemoveByUser(user)
	a.C.Verification.RemoveDocuments(user)
	a.C.Chat.RemoveByUser(user)
	a.C.Upload.RemoveByOwner(user)
	if err := a.C.Payment.RemoveBySeller(user); err != nil {
		return err
	}
	return nil
}

// ApproveVerification (S17): hanya ADMIN.
func (a *App) ApproveVerification(session, requestID string) error {
	admin, err := a.AsRole(session, authentication.Admin)
	if err != nil {
		return err
	}
	return a.C.Verification.Approve(requestID, admin)
}

// RejectVerification (S18): hanya ADMIN.
func (a *App) RejectVerification(session, requestID, reason string) error {
	admin, err := a.AsRole(session, authentication.Admin)
	if err != nil {
		return err
	}
	return a.C.Verification.Reject(requestID, admin, reason)
}

// ChatPeer memeriksa lawan bicara chat: harus ada dan berperan kebalikan dari me (pembeli dengan penjual).
// Mengembalikan (buyer, seller, profil lawan).
func (a *App) ChatPeer(me, otherID string) (buyer, seller string, other authentication.Profile, err error) {
	mine, err := a.C.Auth.ProfileOf(me)
	if err != nil {
		return "", "", other, err
	}
	other, err = a.C.Auth.ProfileOf(otherID)
	if err != nil {
		return "", "", other, errs.New(errs.NotFound, "Pengguna tidak ada")
	}
	if other.Role == mine.Role || (other.Role != authentication.Buyer && other.Role != authentication.Seller) {
		return "", "", other, errs.New(errs.Invalid, "Chat hanya antara pembeli dan penjual")
	}
	if mine.Role == authentication.Buyer {
		return me, otherID, other, nil
	}
	return otherID, me, other, nil
}

// VerificationView: pengajuan beserta data penjual untuk layar admin.
type VerificationView struct {
	sellerverification.Request
	SellerName, SellerEmail string
	ProductCount            int
	StoreRating             review.Summary
}

// SellerInfo: nama penjual, jumlah produk aktif, dan rating toko (rata-rata tertimbang dari ulasan semua produknya).
type SellerInfo struct {
	Name, Email  string
	ProductCount int
	Rating       review.Summary
}

// SellerInfoOf menggabungkan Authentication.ProfileOf, Product.ListBySeller, dan Review.RatingSummary.
// Akun yang sudah dihapus menghasilkan false.
func (a *App) SellerInfoOf(seller string) (SellerInfo, bool) {
	p, err := a.C.Auth.ProfileOf(seller)
	if err != nil {
		return SellerInfo{}, false
	}
	prods := a.C.Product.ListBySeller(seller, product.Active)
	ids := make([]string, len(prods))
	for i, x := range prods {
		ids[i] = x.ID
	}
	var count int
	var sum float64
	for _, sm := range a.C.Review.RatingSummary(ids) {
		count += sm.Count
		sum += sm.Avg * float64(sm.Count)
	}
	info := SellerInfo{Name: p.Name, Email: p.Email, ProductCount: len(prods)}
	if count > 0 {
		info.Rating = review.Summary{Avg: math.Round(sum/float64(count)*10) / 10, Count: count}
	}
	return info, true
}

// ListVerifications: hanya ADMIN. emailPart menyaring potongan email tanpa membedakan huruf besar/kecil; akun yang sudah dihapus dilewati.
func (a *App) ListVerifications(session string, status sellerverification.Status, emailPart string) ([]VerificationView, error) {
	if _, err := a.AsRole(session, authentication.Admin); err != nil {
		return nil, err
	}
	out := []VerificationView{}
	needle := strings.ToLower(strings.TrimSpace(emailPart))
	for _, r := range a.C.Verification.List(status) {
		info, ok := a.SellerInfoOf(r.Seller)
		if !ok || (needle != "" && !strings.Contains(strings.ToLower(info.Email), needle)) {
			continue
		}
		out = append(out, VerificationView{r, info.Name, info.Email, info.ProductCount, info.Rating})
	}
	return out, nil
}
