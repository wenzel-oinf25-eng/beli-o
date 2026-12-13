package chat

import (
	"database/sql"
	"fmt"
	"log/slog"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB memakai tabel "ChatMessage" (migrasi 202612110003_chat.sql).
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, fmt.Errorf("chat: koneksi nil")
	}
	s := New(nil)
	s.db = db
	return s, nil
}

const msgCols = `"id", "buyerId", "sellerId", "senderId", "body", "readAt", "createdAt"`

func scanMsg(sc interface{ Scan(...any) error }) (Message, error) {
	var m Message
	var read sql.NullTime
	if err := sc.Scan(&m.ID, &m.Buyer, &m.Seller, &m.Sender, &m.Body, &read, &m.CreatedAt); err != nil {
		return Message{}, err
	}
	if read.Valid {
		t := read.Time
		m.ReadAt = &t
	}
	return m, nil
}

func (s *Store) sendDB(buyer, seller, sender, body string) (Message, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Message{}, fmt.Errorf("mulai transaksi chat: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if sender == seller {
		var started bool
		if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM "ChatMessage" WHERE "buyerId" = $1 AND "sellerId" = $2)`, buyer, seller).Scan(&started); err != nil {
			return Message{}, fmt.Errorf("periksa percakapan: %w", err)
		}
		if !started {
			return Message{}, errs.New(errs.Forbidden, "Penjual hanya bisa membalas chat dari pembeli")
		}
	}
	m := Message{ID: id.New(), Buyer: buyer, Seller: seller, Sender: sender, Body: body, CreatedAt: s.now().UTC()}
	if _, err := tx.Exec(`INSERT INTO "ChatMessage" ("id", "buyerId", "sellerId", "senderId", "body", "createdAt") VALUES ($1, $2, $3, $4, $5, $6)`,
		m.ID, buyer, seller, sender, body, m.CreatedAt); err != nil {
		return Message{}, fmt.Errorf("simpan pesan: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Message{}, fmt.Errorf("commit pesan: %w", err)
	}
	return m, nil
}

func (s *Store) threadDB(buyer, seller string) []Message {
	rows, err := s.db.Query(`SELECT `+msgCols+` FROM "ChatMessage" WHERE "buyerId" = $1 AND "sellerId" = $2 ORDER BY "createdAt", "id"`, buyer, seller)
	if err != nil {
		slog.Error("chat: baca percakapan gagal", "err", err)
		return []Message{}
	}
	defer func() { _ = rows.Close() }()
	out := []Message{}
	for rows.Next() {
		m, err := scanMsg(rows)
		if err != nil {
			slog.Error("chat: pindai pesan gagal", "err", err)
			return out
		}
		out = append(out, m)
	}
	return out
}

func (s *Store) markReadDB(buyer, seller, user string) {
	if _, err := s.db.Exec(`UPDATE "ChatMessage" SET "readAt" = $4 WHERE "buyerId" = $1 AND "sellerId" = $2 AND "senderId" <> $3 AND "readAt" IS NULL`,
		buyer, seller, user, s.now().UTC()); err != nil {
		slog.Error("chat: tandai terbaca gagal", "err", err)
	}
}

func (s *Store) conversationsDB(user string, side Side) []Conversation {
	mine := `"buyerId"`
	if side == AsSeller {
		mine = `"sellerId"`
	}
	rows, err := s.db.Query(`SELECT `+msgCols+` FROM "ChatMessage" WHERE `+mine+` = $1 ORDER BY "createdAt", "id"`, user)
	if err != nil {
		slog.Error("chat: daftar percakapan gagal", "err", err)
		return []Conversation{}
	}
	defer func() { _ = rows.Close() }()
	groups := map[string]*Conversation{}
	for rows.Next() {
		m, err := scanMsg(rows)
		if err != nil {
			slog.Error("chat: pindai pesan gagal", "err", err)
			break
		}
		other := m.Seller
		if side == AsSeller {
			other = m.Buyer
		}
		c, ok := groups[other]
		if !ok {
			c = &Conversation{Buyer: m.Buyer, Seller: m.Seller}
			groups[other] = c
		}
		c.Last = m // urut naik: yang terakhir menang
		if m.Sender != user && m.ReadAt == nil {
			c.Unread++
		}
	}
	return sortedConvs(groups)
}

func sortedConvs(groups map[string]*Conversation) []Conversation {
	out := make([]Conversation, 0, len(groups))
	for _, c := range groups {
		out = append(out, *c)
	}
	sortByLast(out)
	return out
}

func (s *Store) unreadDB(user string) int {
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM "ChatMessage" WHERE ("buyerId" = $1 OR "sellerId" = $1) AND "senderId" <> $1 AND "readAt" IS NULL`, user).Scan(&n); err != nil {
		slog.Error("chat: hitung belum dibaca gagal", "err", err)
	}
	return n
}

func (s *Store) removeByUserDB(user string) {
	if _, err := s.db.Exec(`DELETE FROM "ChatMessage" WHERE "buyerId" = $1 OR "sellerId" = $1`, user); err != nil {
		slog.Error("chat: hapus pesan gagal", "err", err)
	}
}
