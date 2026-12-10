package syncs

import (
	"math"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/concepts/review"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

func (a *App) userOf(session string) (string, error) { return a.Auth.GetUser(session) }

func (a *App) asRole(session string, role authentication.Role) (string, error) {
	u, err := a.userOf(session)
	if err != nil {
		return "", err
	}
	r, err := a.Auth.GetRole(u)
	if err != nil {
		return "", err
	}
	if r != role {
		return "", errs.New(errs.Forbidden, "Hanya "+string(role))
	}
	return u, nil
}

type cartView struct {
	Lines    []CartLine
	Products []product.Product
	Groups   []SellerGroup
}

func (a *App) cartGroups(user string) (cartView, error) {
	ls, err := a.Cart.Summary(user)
	if err != nil {
		return cartView{}, err
	}
	if len(ls) == 0 {
		return cartView{}, errs.New(errs.Invalid, "Keranjang kosong")
	}
	lines := make([]CartLine, len(ls))
	ids := make([]string, len(ls))
	for i, l := range ls {
		lines[i], ids[i] = CartLine{l.Item, l.Quantity}, l.Item
	}
	ps := a.Product.GetMany(ids)
	if len(ps) != len(ls) {
		return cartView{}, errs.New(errs.Conflict, "Ada produk yang tidak tersedia")
	}
	for _, p := range ps {
		if p.Status != product.Active {
			return cartView{}, errs.New(errs.Conflict, "Ada produk yang tidak tersedia")
		}
	}
	return cartView{lines, ps, GroupBySeller(lines, ps)}, nil
}

// GetQuote: S8.
func (a *App) GetQuote(session, handoverType string) (map[string]order.Totals, error) {
	u, err := a.userOf(session)
	if err != nil {
		return nil, err
	}
	cv, err := a.cartGroups(u)
	if err != nil {
		return nil, err
	}
	out := map[string]order.Totals{}
	for _, g := range cv.Groups {
		t, err := a.Order.Quote(g.Lines, ServiceFeeIDR, FeeFor(handoverType))
		if err != nil {
			return nil, err
		}
		out[g.Seller] = t
	}
	return out, nil
}

// ListMeetingPoints: S9.
func (a *App) ListMeetingPoints(session string) ([]order.HandoverPoint, error) {
	u, err := a.userOf(session)
	if err != nil {
		return nil, err
	}
	out := []order.HandoverPoint{}
	for _, c := range a.Comm.CommunityOf(u) {
		out = append(out, a.Order.ListHandoverPoints(c.ID)...)
	}
	return out, nil
}

type PlaceOrderArgs struct{ Session, HandoverType, HandoverPointID, Address, Note, PaymentMethod string }

// PlaceOrder: S10, dengan S11, S12, S33 sebagai cascade. Mengembalikan id pesanan per penjual.
func (a *App) PlaceOrder(p PlaceOrderArgs) ([]string, error) {
	u, err := a.userOf(p.Session)
	if err != nil {
		return nil, err
	}
	cv, err := a.cartGroups(u)
	if err != nil {
		return nil, err
	}
	stock := map[string]int{}
	for _, pr := range cv.Products {
		stock[pr.ID] = pr.Stock
	}
	for _, l := range cv.Lines {
		if stock[l.Item] < l.Quantity {
			return nil, errs.New(errs.Conflict, "Stok tidak cukup")
		}
	}
	ids := []string{}
	for _, g := range cv.Groups {
		oid, err := a.placeCascade(u, g, p.HandoverType, p.HandoverPointID, p.Address, p.Note, p.PaymentMethod)
		if err != nil {
			return ids, err
		}
		ids = append(ids, oid)
	}
	return ids, nil
}

// AddToCart: S6 dan S7.
func (a *App) AddToCart(session, item string, qty int) error {
	u, err := a.asRole(session, authentication.Buyer)
	if err != nil {
		return err
	}
	p, err := a.Product.Get(item)
	if err != nil {
		return err
	}
	if p.Status != product.Active || p.Stock < qty {
		return errs.New(errs.Conflict, "Produk tidak tersedia atau stok kurang")
	}
	return a.Cart.AddItem(u, item, qty)
}

// AddReview: S14.
func (a *App) AddReview(session, orderItemID, productID string, rating int, comment string) (string, error) {
	u, err := a.userOf(session)
	if err != nil {
		return "", err
	}
	ok, err := a.Order.IsItemReceived(orderItemID, u)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errs.New(errs.Forbidden, "Barang belum diterima")
	}
	return a.Review.Add(u, orderItemID, productID, rating, comment)
}

// SellerReviews: S31.
func (a *App) SellerReviews(session string) ([]review.Review, error) {
	u, err := a.asRole(session, authentication.Seller)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, p := range a.Product.ListBySeller(u, "") {
		ids = append(ids, p.ID)
	}
	return a.Review.ListByProducts(ids), nil
}

// ReplyToReview: S32, hanya untuk ulasan produk milik penjual.
func (a *App) ReplyToReview(session, reviewID, text string) error {
	u, err := a.asRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	r, err := a.Review.Get(reviewID)
	if err != nil {
		return err
	}
	p, err := a.Product.Get(r.Product)
	if err != nil {
		return err
	}
	if p.Seller != u {
		return errs.New(errs.Forbidden, "Bukan ulasan untuk produk milik penjual")
	}
	return a.Review.Reply(reviewID, text)
}

type BrowseArgs struct {
	Session, Query, CategoryID  string
	CommunityOnly, VerifiedOnly bool
	Min, Max                    *int
	Page, PageSize              int
}

// BrowseCatalog: S3, S4, lalu S5 (label promosi).
func (a *App) BrowseCatalog(b BrowseArgs) ([]product.Product, []string, error) {
	var sellers []string
	if b.CommunityOnly {
		if b.Session == "" {
			return nil, nil, errs.New(errs.Unauthenticated, "Filter komunitas butuh login")
		}
		u, err := a.userOf(b.Session)
		if err != nil {
			return nil, nil, err
		}
		sellers = a.Comm.FellowMembers(u)
		if sellers == nil {
			sellers = []string{}
		}
	}
	if b.VerifiedOnly {
		ok := map[string]bool{}
		for _, r := range a.Verifier.List(sellerverification.Approved) {
			ok[r.Seller] = true
		}
		filtered := []string{}
		if sellers != nil {
			for _, s := range sellers {
				if ok[s] {
					filtered = append(filtered, s)
				}
			}
		} else {
			for s := range ok {
				filtered = append(filtered, s)
			}
		}
		sellers = filtered
	}
	ps, err := a.Product.ListSearchFilter(product.SearchArgs{Query: b.Query, CategoryID: b.CategoryID, SellerIDs: sellers,
		MinPriceIDR: b.Min, MaxPriceIDR: b.Max, Page: b.Page, PageSize: b.PageSize})
	if err != nil {
		return nil, nil, err
	}
	ids := make([]string, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	return ps, a.Promo.PromotedAmong(ids), nil
}

func (a *App) UpdateProduct(session, pid string, in product.Input) error {
	u, err := a.asRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	return a.Product.Update(pid, u, in)
}

func (a *App) ArchiveProduct(session, pid string) error {
	u, err := a.asRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	return a.Product.Archive(pid, u)
}

func (a *App) UnarchiveProduct(session, pid string) error {
	u, err := a.asRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	return a.Product.Unarchive(pid, u)
}

// TakeDownProduct: S19, dengan S20 sebagai cascade.
func (a *App) TakeDownProduct(session, pid, reason string) error {
	if _, err := a.asRole(session, authentication.Admin); err != nil {
		return err
	}
	return a.takeDown(pid, reason)
}

// ApproveVerification / RejectVerification: S17 dan S18.
func (a *App) ApproveVerification(session, id string) error {
	u, err := a.asRole(session, authentication.Admin)
	if err != nil {
		return err
	}
	return a.Verifier.Approve(id, u)
}

func (a *App) RejectVerification(session, id, reason string) error {
	u, err := a.asRole(session, authentication.Admin)
	if err != nil {
		return err
	}
	return a.Verifier.Reject(id, u, reason)
}

// DeleteAccount: S23, dengan S24..S28 dan S37 sebagai cascade.
func (a *App) DeleteAccount(session, password string) error {
	u, err := a.userOf(session)
	if err != nil {
		return err
	}
	for _, o := range a.Order.List(u) {
		if o.Status == order.Pending || o.Status == order.Accepted || o.Status == order.Ready {
			return errs.New(errs.Conflict, "Masih ada pesanan terbuka")
		}
	}
	if err := a.Auth.DeleteAccount(u, password); err != nil {
		return err
	}
	return a.deleteCascade(u)
}

// ApplyPromotion: S16.
func (a *App) ApplyPromotion(session, pid string, days int) (string, error) {
	u, err := a.asRole(session, authentication.Seller)
	if err != nil {
		return "", err
	}
	p, err := a.Product.Get(pid)
	if err != nil {
		return "", err
	}
	if p.Seller != u || p.Status != product.Active {
		return "", errs.New(errs.Forbidden, "Produk harus milik sendiri dan aktif")
	}
	done := 0
	for _, o := range a.Order.List(u) {
		if o.Seller == u && o.Status == order.Received {
			done++
		}
	}
	return a.Promo.Apply(u, pid, days, IsSmallSeller(done))
}

// SetSmallSellerShare / SetTotalSlots: S21.
func (a *App) SetSmallSellerShare(session string, percent int) error {
	if _, err := a.asRole(session, authentication.Admin); err != nil {
		return err
	}
	return a.Promo.SetSmallSellerShare(percent)
}

func (a *App) SetTotalSlots(session string, slots int) error {
	if _, err := a.asRole(session, authentication.Admin); err != nil {
		return err
	}
	return a.Promo.SetTotalSlots(slots)
}

// GetRecommendations: S22. Tanpa persetujuan personalisasi, hasilnya kosong.
func (a *App) GetRecommendations(session string) ([]product.Product, error) {
	u, err := a.userOf(session)
	if err != nil {
		return nil, err
	}
	pref, err := a.Promo.GetPreferences(u)
	if err != nil {
		return nil, err
	}
	if !pref.PersonalizationEnabled {
		return []product.Product{}, nil
	}
	var history []CartLine
	for _, o := range a.Order.List(u) {
		if o.Buyer != u {
			continue
		}
		d, err := a.Order.Get(o.ID)
		if err != nil {
			return nil, err
		}
		for _, it := range d.Items {
			history = append(history, CartLine{it.Item, it.Quantity})
		}
	}
	ids := make([]string, len(history))
	for i, h := range history {
		ids[i] = h.Item
	}
	cat := MostBoughtCategory(history, a.Product.GetMany(ids))
	if cat == "" {
		return []product.Product{}, nil
	}
	return a.Product.ListSearchFilter(product.SearchArgs{CategoryID: cat, Page: 1, PageSize: 6})
}

// OrderSummary: S29.
func (a *App) OrderSummary(session string, from, to time.Time) (order.Summary, error) {
	if _, err := a.asRole(session, authentication.Admin); err != nil {
		return order.Summary{}, err
	}
	return a.Order.Summary(from, to)
}

type ProductStat struct {
	ID, Title, Status string
	Stock, PriceIDR   int
	Rating            review.Summary
}

type SellerStats struct {
	order.SellerSummary
	Rating   review.Summary
	Products []ProductStat
}

// SellerStats: S30, pendapatan dan rating produk penjual. Rata-rata dibulatkan satu desimal.
func (a *App) SellerStats(session string) (SellerStats, error) {
	u, err := a.asRole(session, authentication.Seller)
	if err != nil {
		return SellerStats{}, err
	}
	ps := a.Product.ListBySeller(u, "")
	ids := make([]string, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	rs := a.Review.RatingSummary(ids)
	st := SellerStats{SellerSummary: a.Order.SellerSummary(u), Products: []ProductStat{}}
	weighted := 0.0
	for _, r := range rs {
		st.Rating.Count += r.Count
		weighted += r.Avg * float64(r.Count)
	}
	if st.Rating.Count > 0 {
		st.Rating.Avg = math.Round(weighted/float64(st.Rating.Count)*10) / 10
	}
	for _, p := range ps {
		st.Products = append(st.Products, ProductStat{p.ID, p.Title, string(p.Status), p.Stock, p.PriceIDR, rs[p.ID]})
	}
	return st, nil
}
