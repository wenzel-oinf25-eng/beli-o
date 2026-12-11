package review

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Store yang menyimpan ulasan di PostgreSQL (tabel "Review").
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	s := New(nil)
	s.db = db
	return s, nil
}

const cols = `"id", "purchasedItemId", "productId", "buyerId", "rating", COALESCE("comment", ''), COALESCE("reply", ''), "repliedAt", "createdAt"`

type scanner interface{ Scan(dest ...any) error }

func scan(sc scanner) (Review, error) {
	var r Review
	var repliedAt sql.NullTime
	if err := sc.Scan(&r.ID, &r.PurchasedItem, &r.Product, &r.Buyer, &r.Rating, &r.Comment, &r.Reply, &repliedAt, &r.CreatedAt); err != nil {
		return Review{}, err
	}
	if repliedAt.Valid {
		t := repliedAt.Time
		r.RepliedAt = &t
	}
	return r, nil
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// addDB mengandalkan indeks unik "Review_purchasedItemId_key": dua permintaan serentak tidak bisa sama-sama lolos.
func (s *Store) addDB(buyer, purchasedItem, product string, rating int, comment string) (string, error) {
	rid := id.New()
	_, err := s.db.Exec(`INSERT INTO "Review" ("id", "purchasedItemId", "productId", "buyerId", "rating", "comment", "createdAt")
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)`, rid, purchasedItem, product, buyer, rating, comment, s.now().UTC())
	if isUnique(err) {
		return "", errs.New(errs.Conflict, "Barang ini sudah direview")
	}
	if err != nil {
		return "", fmt.Errorf("simpan ulasan: %w", err)
	}
	return rid, nil
}

func (s *Store) queryDB(where string, arg any) []Review {
	rows, err := s.db.Query(`SELECT `+cols+` FROM "Review" `+where, arg)
	if err != nil {
		slog.Error("review: query gagal", "err", err)
		return []Review{}
	}
	defer func() { _ = rows.Close() }()
	out := []Review{}
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			slog.Error("review: baca baris gagal", "err", err)
			return []Review{}
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		slog.Error("review: iterasi gagal", "err", err)
	}
	return out
}

func (s *Store) ratingSummaryDB(productIDs []string) map[string]Summary {
	out := map[string]Summary{}
	if len(productIDs) == 0 {
		return out
	}
	rows, err := s.db.Query(`SELECT "productId", ROUND(AVG("rating")::numeric, 1)::float8, COUNT(*)
		FROM "Review" WHERE "productId" = ANY($1) GROUP BY "productId"`, productIDs)
	if err != nil {
		slog.Error("review: ringkasan rating gagal", "err", err)
		return out
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var p string
		var sm Summary
		if err := rows.Scan(&p, &sm.Avg, &sm.Count); err != nil {
			slog.Error("review: baca ringkasan gagal", "err", err)
			return map[string]Summary{}
		}
		out[p] = sm
	}
	return out
}

func (s *Store) getDB(reviewID string) (Review, error) {
	r, err := scan(s.db.QueryRow(`SELECT `+cols+` FROM "Review" WHERE "id" = $1`, reviewID))
	if errors.Is(err, sql.ErrNoRows) {
		return Review{}, errs.New(errs.NotFound, "Review tidak ada")
	}
	if err != nil {
		return Review{}, fmt.Errorf("ambil ulasan: %w", err)
	}
	return r, nil
}

func (s *Store) replyDB(reviewID, text string) error {
	var exists bool
	if err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM "Review" WHERE "id" = $1)`, reviewID).Scan(&exists); err != nil {
		return fmt.Errorf("periksa ulasan: %w", err)
	}
	if !exists {
		return errs.New(errs.NotFound, "Review tidak ada")
	}
	body := strings.TrimSpace(text)
	if body == "" || utf8.RuneCountInString(body) > 500 {
		return errs.New(errs.Invalid, "Balasan 1 sampai 500 karakter")
	}
	if _, err := s.db.Exec(`UPDATE "Review" SET "reply" = $2, "repliedAt" = $3 WHERE "id" = $1`, reviewID, body, s.now().UTC()); err != nil {
		return fmt.Errorf("simpan balasan: %w", err)
	}
	return nil
}

func (s *Store) removeDB(reviewID string) error {
	res, err := s.db.Exec(`DELETE FROM "Review" WHERE "id" = $1`, reviewID)
	if err != nil {
		return fmt.Errorf("hapus ulasan: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.NotFound, "Review tidak ada")
	}
	return nil
}

func (s *Store) removeByBuyerDB(buyer string) {
	if _, err := s.db.Exec(`DELETE FROM "Review" WHERE "buyerId" = $1`, buyer); err != nil {
		slog.Error("review: hapus per pembeli gagal", "err", err)
	}
}
