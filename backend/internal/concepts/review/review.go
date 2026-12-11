// Package review: concept Review. Tidak boleh mengimpor concept lain.
package review

import (
	"database/sql"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"belio/internal/errs"
	"belio/internal/id"
)

type Review struct {
	ID, PurchasedItem, Product, Buyer string
	Rating                            int
	Comment, Reply                    string
	RepliedAt                         *time.Time
	CreatedAt                         time.Time
}

type Summary struct {
	Avg   float64
	Count int
}

type Store struct {
	mu   sync.Mutex
	now  func() time.Time
	db   *sql.DB
	rows []*Review
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now}
}

func (s *Store) find(reviewID string) *Review {
	for _, r := range s.rows {
		if r.ID == reviewID {
			return r
		}
	}
	return nil
}

// Add: requires rating bilangan bulat 1..5 dan barang belum direview.
func (s *Store) Add(buyer, purchasedItem, product string, rating int, comment string) (string, error) {
	if rating < 1 || rating > 5 {
		return "", errs.New(errs.Invalid, "Rating harus bilangan bulat 1 sampai 5")
	}
	if s.db != nil {
		return s.addDB(buyer, purchasedItem, product, rating, comment)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.rows {
		if r.PurchasedItem == purchasedItem {
			return "", errs.New(errs.Conflict, "Barang ini sudah direview")
		}
	}
	r := &Review{ID: id.New(), PurchasedItem: purchasedItem, Product: product, Buyer: buyer, Rating: rating, Comment: comment, CreatedAt: s.now()}
	s.rows = append(s.rows, r)
	return r.ID, nil
}

func (s *Store) List(product string) []Review {
	if s.db != nil {
		return s.queryDB(`WHERE "productId" = $1 ORDER BY "createdAt", "id"`, product)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Review{}
	for _, r := range s.rows {
		if r.Product == product {
			out = append(out, *r)
		}
	}
	return out
}

// RatingSummary: rata-rata dan jumlah per produk; produk tanpa ulasan tidak muncul.
func (s *Store) RatingSummary(productIDs []string) map[string]Summary {
	if s.db != nil {
		return s.ratingSummaryDB(productIDs)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sum := map[string]int{}
	cnt := map[string]int{}
	for _, r := range s.rows {
		for _, p := range productIDs {
			if r.Product == p {
				sum[p] += r.Rating
				cnt[p]++
			}
		}
	}
	out := map[string]Summary{}
	for p, n := range cnt {
		out[p] = Summary{Avg: math.Round(float64(sum[p])/float64(n)*10) / 10, Count: n}
	}
	return out
}

// Get: requires ulasan ada.
func (s *Store) Get(reviewID string) (Review, error) {
	if s.db != nil {
		return s.getDB(reviewID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.find(reviewID)
	if r == nil {
		return Review{}, errs.New(errs.NotFound, "Review tidak ada")
	}
	return *r, nil
}

// ListByProducts: terbaru dulu.
func (s *Store) ListByProducts(productIDs []string) []Review {
	if s.db != nil {
		if len(productIDs) == 0 {
			return []Review{}
		}
		return s.queryDB(`WHERE "productId" = ANY($1) ORDER BY "createdAt" DESC, "id" DESC`, productIDs)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Review{}
	for _, r := range s.rows {
		for _, p := range productIDs {
			if r.Product == p {
				out = append(out, *r)
			}
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].CreatedAt.After(out[b].CreatedAt) })
	return out
}

// Reply: requires ulasan ada dan teks 1..500 karakter. Kepemilikan produk diperiksa oleh sync.
func (s *Store) Reply(reviewID, text string) error {
	if s.db != nil {
		return s.replyDB(reviewID, text)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.find(reviewID)
	if r == nil {
		return errs.New(errs.NotFound, "Review tidak ada")
	}
	body := strings.TrimSpace(text)
	if body == "" || utf8.RuneCountInString(body) > 500 {
		return errs.New(errs.Invalid, "Balasan 1 sampai 500 karakter")
	}
	t := s.now()
	r.Reply, r.RepliedAt = body, &t
	return nil
}

// Remove: requires ulasan ada.
func (s *Store) Remove(reviewID string) error {
	if s.db != nil {
		return s.removeDB(reviewID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, r := range s.rows {
		if r.ID == reviewID {
			s.rows = append(s.rows[:i], s.rows[i+1:]...)
			return nil
		}
	}
	return errs.New(errs.NotFound, "Review tidak ada")
}

func (s *Store) RemoveByBuyer(buyer string) {
	if s.db != nil {
		s.removeByBuyerDB(buyer)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.rows[:0]
	for _, r := range s.rows {
		if r.Buyer != buyer {
			out = append(out, r)
		}
	}
	s.rows = out
}
