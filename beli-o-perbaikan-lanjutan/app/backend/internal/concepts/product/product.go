// Package product: concept Product. Tidak boleh mengimpor concept lain.
package product

import (
	"sort"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Status string

const (
	Active    Status = "ACTIVE"
	Archived  Status = "ARCHIVED"
	TakenDown Status = "TAKEN_DOWN"
)

type Product struct {
	ID, Seller, Title, Description string
	PriceIDR, Stock                int
	ImageURL                       string
	Status                         Status
	TakedownReason                 string
	CategoryIDs                    []string
	CreatedAt                      time.Time
}

type Category struct{ ID, Name string }

type Input struct {
	Title, Description string
	PriceIDR, Stock    int
	ImageURL           string
	CategoryIDs        []string
}

// SearchArgs: pointer nil berarti filter tidak dipakai. SellerIDs nil berarti tanpa filter; kosong berarti hasil kosong.
type SearchArgs struct {
	Query, CategoryID        string
	SellerIDs                []string
	MinPriceIDR, MaxPriceIDR *int
	Page, PageSize           int
}

type Concept struct {
	mu    sync.Mutex
	now   func() time.Time
	prods []*Product
	cats  []Category
}

func New(now func() time.Time) *Concept {
	if now == nil {
		now = time.Now
	}
	return &Concept{now: now}
}

func (c *Concept) find(pid string) (*Product, error) {
	for _, p := range c.prods {
		if p.ID == pid {
			return p, nil
		}
	}
	return nil, errs.New(errs.NotFound, "Produk tidak ada")
}

func (c *Concept) owned(pid, seller string) (*Product, error) {
	p, err := c.find(pid)
	if err != nil {
		return nil, err
	}
	if p.Seller != seller {
		return nil, errs.New(errs.Forbidden, "Bukan produk milik penjual")
	}
	return p, nil
}

func (c *Concept) validate(i Input) error {
	if strings.TrimSpace(i.Title) == "" {
		return errs.New(errs.Invalid, "title wajib")
	}
	if i.PriceIDR <= 0 {
		return errs.New(errs.Invalid, "priceIdr harus > 0")
	}
	if i.Stock < 0 {
		return errs.New(errs.Invalid, "stock minimal 0")
	}
	for _, cid := range i.CategoryIDs {
		known := false
		for _, k := range c.cats {
			known = known || k.ID == cid
		}
		if !known {
			return errs.New(errs.Invalid, "Kategori tidak dikenal")
		}
	}
	return nil
}

func (c *Concept) ListCategories() []Category {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Category(nil), c.cats...)
}

func (c *Concept) AddCategory(name string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := Category{ID: id.New(), Name: name}
	c.cats = append(c.cats, k)
	return k.ID
}

func (c *Concept) Create(seller string, in Input) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.validate(in); err != nil {
		return "", err
	}
	p := &Product{ID: id.New(), Seller: seller, Title: in.Title, Description: in.Description, PriceIDR: in.PriceIDR, Stock: in.Stock,
		ImageURL: in.ImageURL, Status: Active, CategoryIDs: append([]string(nil), in.CategoryIDs...), CreatedAt: c.now()}
	c.prods = append(c.prods, p)
	return p.ID, nil
}

func (c *Concept) Update(pid, seller string, in Input) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.owned(pid, seller)
	if err != nil {
		return err
	}
	if p.Status == TakenDown {
		return errs.New(errs.Conflict, "Produk sudah diturunkan")
	}
	if err := c.validate(in); err != nil {
		return err
	}
	p.Title, p.Description, p.PriceIDR, p.Stock, p.ImageURL = in.Title, in.Description, in.PriceIDR, in.Stock, in.ImageURL
	p.CategoryIDs = append([]string(nil), in.CategoryIDs...)
	return nil
}

func (c *Concept) transition(pid, seller string, from, to Status, msg string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.owned(pid, seller)
	if err != nil {
		return err
	}
	if p.Status != from {
		return errs.New(errs.Conflict, msg)
	}
	p.Status = to
	return nil
}

func (c *Concept) Archive(pid, seller string) error {
	return c.transition(pid, seller, Active, Archived, "Produk tidak ACTIVE")
}

func (c *Concept) Unarchive(pid, seller string) error {
	return c.transition(pid, seller, Archived, Active, "Produk tidak ARCHIVED")
}

func (c *Concept) Get(pid string) (Product, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.find(pid)
	if err != nil {
		return Product{}, err
	}
	return *p, nil
}

// GetMany melewati id yang tidak ada.
func (c *Concept) GetMany(ids []string) []Product {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []Product
	for _, x := range ids {
		if p, err := c.find(x); err == nil {
			out = append(out, *p)
		}
	}
	return out
}

func (c *Concept) ListSearchFilter(a SearchArgs) ([]Product, error) {
	if a.Page < 1 {
		return nil, errs.New(errs.Invalid, "page minimal 1")
	}
	if a.PageSize < 1 || a.PageSize > 50 {
		return nil, errs.New(errs.Invalid, "pageSize 1 sampai 50")
	}
	if a.MinPriceIDR != nil || a.MaxPriceIDR != nil {
		lo := 0
		if a.MinPriceIDR != nil {
			lo = *a.MinPriceIDR
		}
		if lo < 0 || (a.MaxPriceIDR != nil && lo > *a.MaxPriceIDR) {
			return nil, errs.New(errs.Invalid, "Rentang harga tidak valid")
		}
	}
	if a.SellerIDs != nil && len(a.SellerIDs) == 0 {
		return []Product{}, nil
	}
	q := strings.ToLower(strings.TrimSpace(a.Query))
	c.mu.Lock()
	defer c.mu.Unlock()
	hits := []Product{}
	for _, p := range c.prods {
		switch {
		case p.Status != Active:
		case q != "" && !strings.Contains(strings.ToLower(p.Title), q) && !strings.Contains(strings.ToLower(p.Description), q):
		case a.CategoryID != "" && !contains(p.CategoryIDs, a.CategoryID):
		case a.SellerIDs != nil && !contains(a.SellerIDs, p.Seller):
		case a.MinPriceIDR != nil && p.PriceIDR < *a.MinPriceIDR:
		case a.MaxPriceIDR != nil && p.PriceIDR > *a.MaxPriceIDR:
		default:
			hits = append(hits, *p)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].CreatedAt.After(hits[j].CreatedAt) })
	lo, hi := (a.Page-1)*a.PageSize, a.Page*a.PageSize
	if lo > len(hits) {
		lo = len(hits)
	}
	if hi > len(hits) {
		hi = len(hits)
	}
	return hits[lo:hi], nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// ListBySeller: statusFilter kosong berarti semua status.
func (c *Concept) ListBySeller(seller string, statusFilter Status) []Product {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []Product{}
	for _, p := range c.prods {
		if p.Seller == seller && (statusFilter == "" || p.Status == statusFilter) {
			out = append(out, *p)
		}
	}
	return out
}

func (c *Concept) TakeDown(pid, reason string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.find(pid)
	if err != nil {
		return err
	}
	if p.Status == TakenDown {
		return errs.New(errs.Conflict, "Produk sudah diturunkan")
	}
	if strings.TrimSpace(reason) == "" {
		return errs.New(errs.Invalid, "reason wajib")
	}
	p.Status, p.TakedownReason = TakenDown, reason
	return nil
}

func (c *Concept) ReduceStock(pid string, qty int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.find(pid)
	if err != nil {
		return err
	}
	if qty < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}
	if p.Stock < qty {
		return errs.New(errs.Conflict, "Stok tidak cukup")
	}
	p.Stock -= qty
	return nil
}

func (c *Concept) RestoreStock(pid string, qty int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.find(pid)
	if err != nil {
		return err
	}
	if qty < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}
	p.Stock += qty
	return nil
}
