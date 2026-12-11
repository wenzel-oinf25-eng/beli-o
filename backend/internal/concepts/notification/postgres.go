package notification

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Store yang menyimpan notifikasi di PostgreSQL (tabel "Notification").
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	s := New(nil)
	s.db = db
	return s, nil
}

func (s *Store) notifyDB(user string, kind Kind, orderID string) (string, error) {
	nid := id.New()
	_, err := s.db.Exec(`INSERT INTO "Notification" ("id", "userId", "kind", "orderId", "createdAt")
		VALUES ($1, $2, $3, NULLIF($4, ''), $5)`, nid, user, string(kind), orderID, s.now().UTC())
	if err != nil {
		return "", fmt.Errorf("simpan notifikasi: %w", err)
	}
	return nid, nil
}

func (s *Store) listDB(user string, limit int) []Notification {
	rows, err := s.db.Query(`SELECT "id", "userId", "kind", COALESCE("orderId", ''), "readAt", "createdAt"
		FROM "Notification" WHERE "userId" = $1 ORDER BY "createdAt" DESC, "id" DESC LIMIT $2`, user, limit)
	if err != nil {
		slog.Error("notification: daftar gagal", "err", err)
		return []Notification{}
	}
	defer func() { _ = rows.Close() }()
	out := []Notification{}
	for rows.Next() {
		var n Notification
		var kind string
		var readAt sql.NullTime
		if err := rows.Scan(&n.ID, &n.User, &kind, &n.OrderID, &readAt, &n.CreatedAt); err != nil {
			slog.Error("notification: baca baris gagal", "err", err)
			return []Notification{}
		}
		n.Kind = Kind(kind)
		if readAt.Valid {
			t := readAt.Time
			n.ReadAt = &t
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		slog.Error("notification: iterasi gagal", "err", err)
	}
	return out
}

func (s *Store) unreadCountDB(user string) int {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM "Notification" WHERE "userId" = $1 AND "readAt" IS NULL`, user).Scan(&n); err != nil {
		slog.Error("notification: hitung belum dibaca gagal", "err", err)
		return 0
	}
	return n
}

func (s *Store) markReadDB(notificationID, user string) error {
	res, err := s.db.Exec(`UPDATE "Notification" SET "readAt" = COALESCE("readAt", $3) WHERE "id" = $1 AND "userId" = $2`,
		notificationID, user, s.now().UTC())
	if err != nil {
		return fmt.Errorf("tandai dibaca: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.NotFound, "Notifikasi tidak ada")
	}
	return nil
}

func (s *Store) markAllReadDB(user string) {
	if _, err := s.db.Exec(`UPDATE "Notification" SET "readAt" = $2 WHERE "userId" = $1 AND "readAt" IS NULL`, user, s.now().UTC()); err != nil {
		slog.Error("notification: tandai semua dibaca gagal", "err", err)
	}
}

func (s *Store) removeByUserDB(user string) {
	if _, err := s.db.Exec(`DELETE FROM "Notification" WHERE "userId" = $1`, user); err != nil {
		slog.Error("notification: hapus per pengguna gagal", "err", err)
	}
}
