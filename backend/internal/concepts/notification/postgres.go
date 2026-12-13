package notification

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	dbq "belio/internal/db"
	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Store yang menyimpan notifikasi di PostgreSQL (tabel "Notification").
// Kuerinya ada di internal/db/queries/notification.sql dan dihasilkan oleh sqlc.
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	s := New(nil)
	s.db = db
	s.q = dbq.New(db)
	return s, nil
}

func (s *Store) notifyDB(user string, kind Kind, orderID string) (string, error) {
	nid := id.New()
	err := s.q.InsertNotification(context.Background(), dbq.InsertNotificationParams{
		ID: nid, UserID: user, Kind: string(kind), OrderID: orderID, CreatedAt: s.now().UTC(),
	})
	if err != nil {
		return "", fmt.Errorf("simpan notifikasi: %w", err)
	}
	return nid, nil
}

func (s *Store) listDB(user string, limit int) []Notification {
	rows, err := s.q.ListNotifications(context.Background(), dbq.ListNotificationsParams{UserID: user, RowLimit: int32(limit)}) // #nosec G115 -- limit kecil, dibatasi pemanggil
	if err != nil {
		slog.Error("notification: daftar gagal", "err", err)
		return []Notification{}
	}
	out := make([]Notification, 0, len(rows))
	for _, r := range rows {
		out = append(out, Notification{ID: r.ID, User: r.UserID, Kind: Kind(r.Kind), OrderID: r.OrderID, ReadAt: r.ReadAt, CreatedAt: r.CreatedAt})
	}
	return out
}

func (s *Store) unreadCountDB(user string) int {
	n, err := s.q.CountUnreadNotifications(context.Background(), user)
	if err != nil {
		slog.Error("notification: hitung belum dibaca gagal", "err", err)
		return 0
	}
	return int(n)
}

func (s *Store) markReadDB(notificationID, user string) error {
	n, err := s.q.MarkNotificationRead(context.Background(), dbq.MarkNotificationReadParams{ID: notificationID, UserID: user, ReadAt: s.now().UTC()})
	if err != nil {
		return fmt.Errorf("tandai dibaca: %w", err)
	}
	if n == 0 {
		return errs.New(errs.NotFound, "Notifikasi tidak ada")
	}
	return nil
}

func (s *Store) markAllReadDB(user string) {
	if err := s.q.MarkAllNotificationsRead(context.Background(), dbq.MarkAllNotificationsReadParams{UserID: user, ReadAt: s.now().UTC()}); err != nil {
		slog.Error("notification: tandai semua dibaca gagal", "err", err)
	}
}

func (s *Store) removeByUserDB(user string) {
	if err := s.q.DeleteNotificationsByUser(context.Background(), user); err != nil {
		slog.Error("notification: hapus per pengguna gagal", "err", err)
	}
}
