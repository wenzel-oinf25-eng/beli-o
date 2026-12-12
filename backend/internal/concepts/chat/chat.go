// Package chat: concept Chat. Percakapan = pasangan (pembeli, penjual); pembeli yang memulai, penjual hanya membalas.
// Concept ini tidak mengimpor concept lain; pemeriksaan peran dan keberadaan pengguna dilakukan di lapisan sync/API.
package chat

import (
	"database/sql"
	"sort"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

const MaxBody = 1000

type Message struct {
	ID, Buyer, Seller, Sender, Body string
	ReadAt                          *time.Time
	CreatedAt                       time.Time
}

type Conversation struct {
	Buyer, Seller string
	Last          Message
	Unread        int
}

type Side string

const (
	AsBuyer  Side = "buyer"
	AsSeller Side = "seller"
)

type Store struct {
	mu   sync.Mutex
	now  func() time.Time
	db   *sql.DB
	rows []*Message
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now}
}

func byTime(a, b Message) bool { return a.CreatedAt.Before(b.CreatedAt) }

// Send: requires buyer != seller; sender ∈ {buyer, seller}; isi 1..1000 karakter setelah dipangkas;
// bila sender = seller, pembeli sudah pernah menulis di percakapan itu.
// effects: menambah pesan belum dibaca.
func (s *Store) Send(buyer, seller, sender, body string) (Message, error) {
	body = strings.TrimSpace(body)
	switch {
	case buyer == seller:
		return Message{}, errs.New(errs.Invalid, "Tidak bisa chat dengan diri sendiri")
	case sender != buyer && sender != seller:
		return Message{}, errs.New(errs.Forbidden, "Bukan peserta percakapan")
	case len([]rune(body)) < 1 || len([]rune(body)) > MaxBody:
		return Message{}, errs.New(errs.Invalid, "Pesan wajib diisi (maksimal 1000 karakter)")
	}
	if s.db != nil {
		return s.sendDB(buyer, seller, sender, body)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sender == seller && !s.started(buyer, seller) {
		return Message{}, errs.New(errs.Forbidden, "Penjual hanya bisa membalas chat dari pembeli")
	}
	m := &Message{ID: id.New(), Buyer: buyer, Seller: seller, Sender: sender, Body: body, CreatedAt: s.now()}
	s.rows = append(s.rows, m)
	return *m, nil
}

func (s *Store) started(buyer, seller string) bool {
	for _, m := range s.rows {
		if m.Buyer == buyer && m.Seller == seller {
			return true
		}
	}
	return false
}

// Thread: pesan satu percakapan, terlama dulu.
func (s *Store) Thread(buyer, seller string) []Message {
	if s.db != nil {
		return s.threadDB(buyer, seller)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Message{}
	for _, m := range s.rows {
		if m.Buyer == buyer && m.Seller == seller {
			out = append(out, *m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return byTime(out[i], out[j]) })
	return out
}

// MarkRead: pesan dari lawan bicara di percakapan itu ditandai terbaca oleh user.
func (s *Store) MarkRead(buyer, seller, user string) {
	if s.db != nil {
		s.markReadDB(buyer, seller, user)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for _, m := range s.rows {
		if m.Buyer == buyer && m.Seller == seller && m.Sender != user && m.ReadAt == nil {
			t := now
			m.ReadAt = &t
		}
	}
}

// Conversations: percakapan milik user pada sisi tertentu, yang terbaru dulu.
func (s *Store) Conversations(user string, side Side) []Conversation {
	if s.db != nil {
		return s.conversationsDB(user, side)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	groups := map[string]*Conversation{}
	for _, m := range s.rows {
		mine, other := m.Buyer, m.Seller
		if side == AsSeller {
			mine, other = m.Seller, m.Buyer
		}
		if mine != user {
			continue
		}
		c, ok := groups[other]
		if !ok {
			c = &Conversation{Buyer: m.Buyer, Seller: m.Seller}
			groups[other] = c
		}
		if !ok || !m.CreatedAt.Before(c.Last.CreatedAt) {
			c.Last = *m
		}
		if m.Sender != user && m.ReadAt == nil {
			c.Unread++
		}
	}
	return sortedConvs(groups)
}

func sortByLast(out []Conversation) {
	sort.SliceStable(out, func(i, j int) bool { return out[j].Last.CreatedAt.Before(out[i].Last.CreatedAt) })
}

// UnreadCount: pesan belum dibaca yang dikirim lawan bicara kepada user.
func (s *Store) UnreadCount(user string) int {
	if s.db != nil {
		return s.unreadDB(user)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, m := range s.rows {
		if (m.Buyer == user || m.Seller == user) && m.Sender != user && m.ReadAt == nil {
			n++
		}
	}
	return n
}

// RemoveByUser: menghapus semua pesan yang melibatkan user (dipakai saat akun dihapus).
func (s *Store) RemoveByUser(user string) {
	if s.db != nil {
		s.removeByUserDB(user)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.rows[:0]
	for _, m := range s.rows {
		if m.Buyer != user && m.Seller != user {
			kept = append(kept, m)
		}
	}
	s.rows = kept
}
