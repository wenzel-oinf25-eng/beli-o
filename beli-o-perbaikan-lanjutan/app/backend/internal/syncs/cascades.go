package syncs

import (
	"belio/internal/concepts/authentication"
	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
)

// Aksi concept yang memicu cascade. Rute API wajib memanggil metode ini, bukan concept langsung.

// Register: aksi Authentication.register, lalu S01.
func (a *App) Register(name, email, password string, role authentication.Role) (authentication.Registration, error) {
	r, err := a.Auth.Register(name, email, password, role)
	if err != nil {
		return r, err
	}
	return r, a.Promo.InitializePreferences(r.User) // S01
}

// VerifyEmail: Authentication.verifyEmail, lalu S02 (gabung komunitas bila domain cocok).
func (a *App) VerifyEmail(token string) (string, error) {
	u, err := a.Auth.VerifyEmail(token)
	if err != nil {
		return u, err
	}
	p, err := a.Auth.ProfileOf(u)
	if err != nil {
		return u, err
	}
	if d := domainOf(p.Email); a.Comm.MatchesDomain(d) {
		return u, a.Comm.JoinByDomain(u, d)
	}
	return u, nil
}

// PlaceOrders mengurutkan S10 + S11 + S12 + S33 untuk tiap kelompok penjual.
func (a *App) placeCascade(buyer string, g SellerGroup, handoverType, pointID, address, note, method string) (string, error) {
	oid, err := a.Order.Place(order.PlaceArgs{Buyer: buyer, Seller: g.Seller, HandoverType: handoverType, HandoverPointID: pointID,
		Address: address, Note: note, PaymentMethod: order.PaymentMethod(method), Lines: g.Lines, ServiceFeeIDR: ServiceFeeIDR, DeliveryFeeIDR: FeeFor(handoverType)})
	if err != nil {
		return "", err
	}
	items := make([]string, 0, len(g.Lines))
	for _, l := range g.Lines {
		if err := a.Product.ReduceStock(l.Item, l.Quantity); err != nil { // S11
			return oid, err
		}
		items = append(items, l.Item)
	}
	if err := a.Cart.RemoveItems(buyer, items); err != nil { // S12
		return oid, err
	}
	_, err = a.Notif.Notify(g.Seller, notification.OrderPlaced, oid) // S33
	return oid, err
}

// notifyOrder: S33..S36. to = "buyer" | "seller" | "other" (pihak lain dari aktor).
func (a *App) notifyOrder(oid string, kind notification.Kind, to, actor string) error {
	d, err := a.Order.Get(oid)
	if err != nil {
		return err
	}
	target := d.Buyer
	switch {
	case to == "seller":
		target = d.Seller
	case to == "other" && d.Buyer == actor:
		target = d.Seller
	}
	_, err = a.Notif.Notify(target, kind, oid)
	return err
}

func (a *App) AcceptOrder(oid, seller string) error {
	if err := a.Order.Accept(oid, seller); err != nil {
		return err
	}
	return a.notifyOrder(oid, notification.OrderAccepted, "buyer", seller) // S34
}

func (a *App) MarkOrderReady(oid, seller string) error {
	if err := a.Order.MarkReady(oid, seller); err != nil {
		return err
	}
	return a.notifyOrder(oid, notification.OrderReady, "buyer", seller) // S34
}

func (a *App) MarkOrderReceived(oid, buyer string) error {
	if err := a.Order.MarkReceived(oid, buyer); err != nil {
		return err
	}
	return a.notifyOrder(oid, notification.OrderReceived, "seller", buyer) // S34
}

// CancelOrder: Order.cancel, S13 (pulihkan stok), S34.
func (a *App) CancelOrder(oid, actor string) error {
	if err := a.Order.Cancel(oid, actor); err != nil {
		return err
	}
	d, err := a.Order.Get(oid)
	if err != nil {
		return err
	}
	for _, it := range d.Items {
		if err := a.Product.RestoreStock(it.Item, it.Quantity); err != nil { // S13
			return err
		}
	}
	return a.notifyOrder(oid, notification.OrderCancelled, "other", actor)
}

func (a *App) ReportPayment(oid, buyer string) error {
	if err := a.Order.ReportPayment(oid, buyer); err != nil {
		return err
	}
	return a.notifyOrder(oid, notification.PaymentReported, "seller", buyer) // S35
}

func (a *App) ConfirmPayment(oid, seller string) error {
	if err := a.Order.ConfirmPayment(oid, seller); err != nil {
		return err
	}
	return a.notifyOrder(oid, notification.PaymentConfirmed, "buyer", seller) // S36
}

// TakeDownProduct: Product.takeDown, lalu S20 (akhiri promosi produk itu).
func (a *App) takeDown(pid, reason string) error {
	if err := a.Product.TakeDown(pid, reason); err != nil {
		return err
	}
	a.Promo.CancelForListing(pid)
	return nil
}

// deleteCascade: S24..S28 dan S37, setelah Authentication.deleteAccount berhasil.
func (a *App) deleteCascade(user string) error {
	a.Promo.RemovePreferences(user)                 // S24
	a.Cart.DeleteCart(user)                         // S25
	a.Comm.RemoveUser(user)                         // S26
	a.Review.RemoveByBuyer(user)                    // S27
	if err := a.Order.Anonymize(user); err != nil { // S28
		return err
	}
	a.Notif.RemoveByUser(user) // S37
	return nil
}
