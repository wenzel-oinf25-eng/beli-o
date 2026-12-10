// Package order: concept Order (termasuk HandoverPoint). Tidak boleh mengimpor concept lain.
package order

import (
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Status string
type PaymentMethod string
type PaymentStatus string

const (
	Pending   Status = "PENDING"
	Accepted  Status = "ACCEPTED"
	Ready     Status = "READY"
	Received  Status = "RECEIVED"
	Cancelled Status = "CANCELLED"

	COD         PaymentMethod = "COD"
	TransferSim PaymentMethod = "TRANSFER_SIM"
	QrisSim     PaymentMethod = "QRIS_SIM"

	Unpaid    PaymentStatus = "UNPAID"
	Reported  PaymentStatus = "REPORTED"
	Confirmed PaymentStatus = "CONFIRMED"

	MeetingPoint = "MEETING_POINT"
	Address      = "ADDRESS"
)

type Line struct {
	Item, TitleSnapshot    string
	UnitPriceIDR, Quantity int
}

type Item struct {
	ID, Order string
	Line
}

type Order struct {
	ID, Buyer, Seller          string
	Status                     Status
	HandoverType               string
	HandoverPoint              string
	Address, Note              string
	PaymentMethod              PaymentMethod
	PaymentStatus              PaymentStatus
	SubtotalIDR, ServiceFeeIDR int
	DeliveryFeeIDR, TotalIDR   int
	PlacedAt                   time.Time
}

type Detail struct {
	Order
	Items []Item
}

type HandoverPoint struct {
	ID, Name, Description string
	IsActive              bool
	Group                 string
}

type Totals struct{ SubtotalIDR, ServiceFeeIDR, DeliveryFeeIDR, TotalIDR int }
type Summary struct{ OrderCount, TotalIDR, ActiveSellers int }
type SellerSummary struct{ CompletedOrders, EarnedIDR, Last30DaysIDR, OpenOrders, PendingIDR int }

type Concept struct {
	mu     sync.Mutex
	now    func() time.Time
	orders []*Order
	items  []*Item
	points []*HandoverPoint
}

func New(now func() time.Time) *Concept {
	if now == nil {
		now = time.Now
	}
	return &Concept{now: now}
}

func isOpen(s Status) bool { return s == Pending || s == Accepted || s == Ready }

func totals(lines []Line, service, delivery int) (Totals, error) {
	if len(lines) == 0 {
		return Totals{}, errs.New(errs.Invalid, "items tidak boleh kosong")
	}
	sub := 0
	for _, l := range lines {
		if l.UnitPriceIDR <= 0 || l.Quantity < 1 {
			return Totals{}, errs.New(errs.Invalid, "Harga harus > 0 dan quantity >= 1")
		}
		sub += l.UnitPriceIDR * l.Quantity
	}
	if service < 0 || delivery < 0 {
		return Totals{}, errs.New(errs.Invalid, "Biaya tidak boleh negatif")
	}
	return Totals{sub, service, delivery, sub + service + delivery}, nil
}

func (c *Concept) need(oid string) (*Order, error) {
	for _, o := range c.orders {
		if o.ID == oid {
			return o, nil
		}
	}
	return nil, errs.New(errs.NotFound, "Pesanan tidak ada")
}

func (c *Concept) Quote(lines []Line, service, delivery int) (Totals, error) {
	return totals(lines, service, delivery)
}

type PlaceArgs struct {
	Buyer, Seller, HandoverType, HandoverPointID, Address, Note string
	PaymentMethod                                               PaymentMethod
	Lines                                                       []Line
	ServiceFeeIDR, DeliveryFeeIDR                               int
}

func (c *Concept) Place(a PlaceArgs) (string, error) {
	t, err := totals(a.Lines, a.ServiceFeeIDR, a.DeliveryFeeIDR)
	if err != nil {
		return "", err
	}
	if a.Buyer == a.Seller {
		return "", errs.New(errs.Invalid, "Pembeli tidak boleh sama dengan penjual")
	}
	if a.PaymentMethod != COD && a.PaymentMethod != TransferSim && a.PaymentMethod != QrisSim {
		return "", errs.New(errs.Invalid, "paymentMethod tidak valid")
	}
	if a.HandoverType != MeetingPoint && a.HandoverType != Address {
		return "", errs.New(errs.Invalid, "handoverType tidak valid")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	point := ""
	if a.HandoverType == MeetingPoint {
		ok := false
		for _, h := range c.points {
			ok = ok || (h.ID == a.HandoverPointID && h.IsActive)
		}
		if !ok {
			return "", errs.New(errs.Invalid, "Titik temu tidak tersedia")
		}
		point = a.HandoverPointID
	} else if strings.TrimSpace(a.Address) == "" {
		return "", errs.New(errs.Invalid, "address wajib untuk pengantaran")
	}
	o := &Order{ID: id.New(), Buyer: a.Buyer, Seller: a.Seller, Status: Pending, HandoverType: a.HandoverType, HandoverPoint: point,
		Address: a.Address, Note: a.Note, PaymentMethod: a.PaymentMethod, PaymentStatus: Unpaid,
		SubtotalIDR: t.SubtotalIDR, ServiceFeeIDR: t.ServiceFeeIDR, DeliveryFeeIDR: t.DeliveryFeeIDR, TotalIDR: t.TotalIDR, PlacedAt: c.now()}
	c.orders = append(c.orders, o)
	for _, l := range a.Lines {
		c.items = append(c.items, &Item{ID: id.New(), Order: o.ID, Line: l})
	}
	return o.ID, nil
}

// act menjalankan transisi atas satu pesanan di bawah kunci.
func (c *Concept) act(oid string, f func(*Order) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	o, err := c.need(oid)
	if err != nil {
		return err
	}
	return f(o)
}

func (c *Concept) Accept(oid, seller string) error {
	return c.act(oid, func(o *Order) error {
		if o.Seller != seller || o.Status != Pending {
			return errs.New(errs.Conflict, "Pesanan tidak bisa diterima")
		}
		o.Status = Accepted
		return nil
	})
}

func (c *Concept) MarkReady(oid, seller string) error {
	return c.act(oid, func(o *Order) error {
		if o.Seller != seller || o.Status != Accepted {
			return errs.New(errs.Conflict, "Pesanan belum bisa ditandai siap")
		}
		o.Status = Ready
		return nil
	})
}

func (c *Concept) MarkReceived(oid, buyer string) error {
	return c.act(oid, func(o *Order) error {
		if o.Buyer != buyer || o.Status != Ready {
			return errs.New(errs.Conflict, "Pesanan belum bisa ditandai diterima")
		}
		o.Status = Received
		if o.PaymentMethod == COD {
			o.PaymentStatus = Confirmed
		}
		return nil
	})
}

func (c *Concept) ReportPayment(oid, buyer string) error {
	return c.act(oid, func(o *Order) error {
		switch {
		case o.Buyer != buyer:
			return errs.New(errs.Forbidden, "Bukan pembeli pesanan ini")
		case o.PaymentMethod == COD:
			return errs.New(errs.Conflict, "Pesanan COD dibayar saat serah terima")
		case !isOpen(o.Status) || o.PaymentStatus != Unpaid:
			return errs.New(errs.Conflict, "Pembayaran tidak bisa dilaporkan")
		}
		o.PaymentStatus = Reported
		return nil
	})
}

func (c *Concept) ConfirmPayment(oid, seller string) error {
	return c.act(oid, func(o *Order) error {
		switch {
		case o.Seller != seller:
			return errs.New(errs.Forbidden, "Bukan penjual pesanan ini")
		case o.PaymentStatus != Reported || o.Status == Cancelled:
			return errs.New(errs.Conflict, "Tidak ada pembayaran yang menunggu konfirmasi")
		}
		o.PaymentStatus = Confirmed
		return nil
	})
}

func (c *Concept) Cancel(oid, actor string) error {
	return c.act(oid, func(o *Order) error {
		switch {
		case o.Buyer != actor && o.Seller != actor:
			return errs.New(errs.Forbidden, "Bukan pihak pesanan ini")
		case o.Status != Pending && o.Status != Accepted:
			return errs.New(errs.Conflict, "Pesanan tidak bisa dibatalkan")
		}
		o.Status = Cancelled
		return nil
	})
}

func (c *Concept) List(user string) []Order {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []Order{}
	for _, o := range c.orders {
		if o.Buyer == user || o.Seller == user {
			out = append(out, *o)
		}
	}
	return out
}

func (c *Concept) Get(oid string) (Detail, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	o, err := c.need(oid)
	if err != nil {
		return Detail{}, err
	}
	d := Detail{Order: *o, Items: []Item{}}
	for _, i := range c.items {
		if i.Order == oid {
			d.Items = append(d.Items, *i)
		}
	}
	return d, nil
}

func (c *Concept) IsItemReceived(orderItemID, buyer string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, i := range c.items {
		if i.ID == orderItemID {
			o, err := c.need(i.Order)
			return err == nil && o.Buyer == buyer && o.Status == Received, nil
		}
	}
	return false, errs.New(errs.NotFound, "Item pesanan tidak ada")
}

func (c *Concept) AddHandoverPoint(name, description, group string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errs.New(errs.Invalid, "name wajib")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	h := &HandoverPoint{ID: id.New(), Name: name, Description: description, IsActive: true, Group: group}
	c.points = append(c.points, h)
	return h.ID, nil
}

func (c *Concept) SetHandoverPointActive(hid string, active bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, h := range c.points {
		if h.ID == hid {
			h.IsActive = active
			return nil
		}
	}
	return errs.New(errs.NotFound, "Titik temu tidak ada")
}

func (c *Concept) ListHandoverPoints(group string) []HandoverPoint {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []HandoverPoint{}
	for _, h := range c.points {
		if h.IsActive && h.Group == group {
			out = append(out, *h)
		}
	}
	return out
}

func (c *Concept) Summary(from, to time.Time) (Summary, error) {
	if from.After(to) {
		return Summary{}, errs.New(errs.Invalid, "from harus <= to")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s, sellers := Summary{}, map[string]bool{}
	for _, o := range c.orders {
		if o.PlacedAt.Before(from) || o.PlacedAt.After(to) {
			continue
		}
		s.OrderCount++
		sellers[o.Seller] = true
		if o.Status == Received {
			s.TotalIDR += o.TotalIDR
		}
	}
	s.ActiveSellers = len(sellers)
	return s, nil
}

// SellerSummary: pendapatan dari subtotal barang (biaya layanan bukan milik penjual).
func (c *Concept) SellerSummary(seller string) SellerSummary {
	c.mu.Lock()
	defer c.mu.Unlock()
	since := c.now().Add(-30 * 24 * time.Hour)
	var s SellerSummary
	for _, o := range c.orders {
		if o.Seller != seller {
			continue
		}
		switch {
		case o.Status == Received:
			s.CompletedOrders++
			s.EarnedIDR += o.SubtotalIDR
			if !o.PlacedAt.Before(since) {
				s.Last30DaysIDR += o.SubtotalIDR
			}
		case isOpen(o.Status):
			s.OpenOrders++
			s.PendingIDR += o.SubtotalIDR
		}
	}
	return s
}

func (c *Concept) Anonymize(user string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var mine []*Order
	for _, o := range c.orders {
		if o.Buyer == user || o.Seller == user {
			if isOpen(o.Status) {
				return errs.New(errs.Conflict, "Masih ada pesanan terbuka")
			}
			mine = append(mine, o)
		}
	}
	for _, o := range mine {
		o.Address, o.Note = "", ""
	}
	return nil
}
