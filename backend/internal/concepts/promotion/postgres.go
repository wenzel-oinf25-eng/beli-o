package promotion

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Store yang menyimpan promosi, pengaturan slot, dan preferensi di PostgreSQL
// (tabel "Promotion", "PromotionSetting", "Preference"). Baris pengaturan dibuat bila belum ada.
func NewWithDB(db *sql.DB, o Options) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	s := New(o)
	s.db = db
	_, err := db.Exec(`INSERT INTO "PromotionSetting" ("id", "totalSlots", "smallSellerSharePercent", "updatedAt")
		VALUES (1, $1, $2, $3) ON CONFLICT ("id") DO NOTHING`, s.setting.TotalSlots, s.setting.SmallSellerSharePercent, s.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("siapkan pengaturan promosi: %w", err)
	}
	return s, nil
}

// applyDB: baris pengaturan dikunci (FOR UPDATE) selama pemeriksaan slot, sehingga dua permohonan
// serentak tidak bisa sama-sama merebut slot terakhir.
func (s *Store) applyDB(seller, listing string, durationDays int, isSmallSeller bool) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var total, share int
	if err := tx.QueryRow(`SELECT "totalSlots", "smallSellerSharePercent" FROM "PromotionSetting" WHERE "id" = 1 FOR UPDATE`).Scan(&total, &share); err != nil {
		return "", fmt.Errorf("ambil pengaturan: %w", err)
	}
	var listed bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM "Promotion" WHERE "listingId" = $1 AND "status" = 'ACTIVE')`, listing).Scan(&listed); err != nil {
		return "", fmt.Errorf("periksa listing: %w", err)
	}
	if listed {
		return "", errs.New(errs.Conflict, "Listing sudah dipromosikan")
	}
	var active, big int
	if err := tx.QueryRow(`SELECT COUNT(*), COUNT(*) FILTER (WHERE NOT "smallSeller") FROM "Promotion" WHERE "status" = 'ACTIVE'`).Scan(&active, &big); err != nil {
		return "", fmt.Errorf("hitung slot: %w", err)
	}
	if active >= total {
		return "", errs.New(errs.Conflict, "Slot promosi penuh")
	}
	if !isSmallSeller {
		reserved := int(math.Ceil(float64(total*share) / 100))
		if big >= total-reserved {
			return "", errs.New(errs.Conflict, "Slot untuk penjual non-kecil penuh")
		}
	}
	start := s.now().UTC()
	pid := id.New()
	if _, err := tx.Exec(`INSERT INTO "Promotion" ("id", "listingId", "sellerId", "smallSeller", "startsAt", "endsAt", "status")
		VALUES ($1, $2, $3, $4, $5, $6, 'ACTIVE')`, pid, listing, seller, isSmallSeller, start, start.Add(time.Duration(durationDays)*24*time.Hour)); err != nil {
		return "", fmt.Errorf("simpan promosi: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit promosi: %w", err)
	}
	return pid, nil
}

func (s *Store) listBySellerDB(seller string) []Promotion {
	rows, err := s.db.Query(`SELECT "id", "listingId", "sellerId", "smallSeller", "startsAt", "endsAt", "status"::text
		FROM "Promotion" WHERE "sellerId" = $1 ORDER BY "startsAt", "id"`, seller)
	if err != nil {
		slog.Error("promotion: daftar gagal", "err", err)
		return []Promotion{}
	}
	defer func() { _ = rows.Close() }()
	out := []Promotion{}
	for rows.Next() {
		var p Promotion
		var st string
		if err := rows.Scan(&p.ID, &p.Listing, &p.Seller, &p.SmallSeller, &p.StartsAt, &p.EndsAt, &st); err != nil {
			slog.Error("promotion: baca baris gagal", "err", err)
			return []Promotion{}
		}
		p.Status = Status(st)
		out = append(out, p)
	}
	return out
}

func (s *Store) cancelDB(promotionID, seller string) error {
	var owner, st string
	err := s.db.QueryRow(`SELECT "sellerId", "status"::text FROM "Promotion" WHERE "id" = $1`, promotionID).Scan(&owner, &st)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Promosi tidak ada")
	}
	if err != nil {
		return fmt.Errorf("ambil promosi: %w", err)
	}
	if owner != seller {
		return errs.New(errs.Forbidden, "Bukan promosi milik penjual")
	}
	res, err := s.db.Exec(`UPDATE "Promotion" SET "status" = 'CANCELLED' WHERE "id" = $1 AND "status" = 'ACTIVE'`, promotionID)
	if err != nil {
		return fmt.Errorf("batalkan promosi: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.Conflict, "Promosi tidak aktif")
	}
	return nil
}

func (s *Store) cancelForListingDB(listing string) {
	if _, err := s.db.Exec(`UPDATE "Promotion" SET "status" = 'CANCELLED' WHERE "listingId" = $1 AND "status" = 'ACTIVE'`, listing); err != nil {
		slog.Error("promotion: batalkan per listing gagal", "err", err)
	}
}

func (s *Store) expireDueDB() int {
	res, err := s.db.Exec(`UPDATE "Promotion" SET "status" = 'EXPIRED' WHERE "status" = 'ACTIVE' AND "endsAt" < $1`, s.now().UTC())
	if err != nil {
		slog.Error("promotion: kedaluwarsa gagal", "err", err)
		return 0
	}
	n, _ := res.RowsAffected()
	return int(n)
}

// setSettingDB: kolom berasal dari kode (bukan input pengguna), jadi aman disisipkan ke SQL.
func (s *Store) setSettingDB(column string, v int) error {
	if column != "totalSlots" && column != "smallSellerSharePercent" {
		return errs.New(errs.Invalid, "kolom tidak dikenal")
	}
	if _, err := s.db.Exec(`UPDATE "PromotionSetting" SET "`+column+`" = $1, "updatedAt" = $2 WHERE "id" = 1`, v, s.now().UTC()); err != nil {
		return fmt.Errorf("simpan pengaturan: %w", err)
	}
	return nil
}

func (s *Store) getSettingDB() Setting {
	var st Setting
	if err := s.db.QueryRow(`SELECT "totalSlots", "smallSellerSharePercent", "updatedAt" FROM "PromotionSetting" WHERE "id" = 1`).Scan(&st.TotalSlots, &st.SmallSellerSharePercent, &st.UpdatedAt); err != nil {
		slog.Error("promotion: ambil pengaturan gagal", "err", err)
	}
	return st
}

func (s *Store) promotedAmongDB(listings []string) []string {
	out := []string{}
	if len(listings) == 0 {
		return out
	}
	now := s.now().UTC()
	rows, err := s.db.Query(`SELECT DISTINCT "listingId" FROM "Promotion"
		WHERE "listingId" = ANY($1) AND "status" = 'ACTIVE' AND "startsAt" <= $2 AND "endsAt" >= $2`, listings, now)
	if err != nil {
		slog.Error("promotion: cek promosi gagal", "err", err)
		return out
	}
	defer func() { _ = rows.Close() }()
	set := map[string]bool{}
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			slog.Error("promotion: baca baris gagal", "err", err)
			return out
		}
		set[l] = true
	}
	for _, l := range listings {
		if set[l] {
			out = append(out, l)
		}
	}
	return out
}

func (s *Store) initPrefsDB(user string) error {
	res, err := s.db.Exec(`INSERT INTO "Preference" ("userId", "personalizationEnabled", "promoNotificationFrequency", "updatedAt")
		VALUES ($1, false, 'OFF', $2) ON CONFLICT ("userId") DO NOTHING`, user, s.now().UTC())
	if err != nil {
		return fmt.Errorf("simpan preferensi: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.Conflict, "Preferensi sudah ada")
	}
	return nil
}

func (s *Store) prefsExistDB(user string) error {
	var ok bool
	if err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM "Preference" WHERE "userId" = $1)`, user).Scan(&ok); err != nil {
		return fmt.Errorf("periksa preferensi: %w", err)
	}
	if !ok {
		return errs.New(errs.NotFound, "Preferensi tidak ada")
	}
	return nil
}

func (s *Store) setPersonalizationDB(user string, enabled bool) error {
	res, err := s.db.Exec(`UPDATE "Preference" SET "personalizationEnabled" = $2, "updatedAt" = $3 WHERE "userId" = $1`, user, enabled, s.now().UTC())
	if err != nil {
		return fmt.Errorf("simpan preferensi: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.NotFound, "Preferensi tidak ada")
	}
	return nil
}

func (s *Store) setFrequencyDB(user string, f Frequency) error {
	if err := s.prefsExistDB(user); err != nil { // urutan galat sama dengan versi memori
		return err
	}
	if f != Off && f != Weekly && f != EveryPromo {
		return errs.New(errs.Invalid, "Frekuensi tidak valid")
	}
	if _, err := s.db.Exec(`UPDATE "Preference" SET "promoNotificationFrequency" = $2::"NotifFrequency", "updatedAt" = $3 WHERE "userId" = $1`, user, string(f), s.now().UTC()); err != nil {
		return fmt.Errorf("simpan preferensi: %w", err)
	}
	return nil
}

func (s *Store) getPrefsDB(user string) (Preferences, error) {
	var p Preferences
	var f string
	err := s.db.QueryRow(`SELECT "personalizationEnabled", "promoNotificationFrequency"::text, "updatedAt" FROM "Preference" WHERE "userId" = $1`, user).
		Scan(&p.PersonalizationEnabled, &f, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Preferences{}, errs.New(errs.NotFound, "Preferensi tidak ada")
	}
	if err != nil {
		return Preferences{}, fmt.Errorf("ambil preferensi: %w", err)
	}
	p.PromoNotificationFrequency = Frequency(f)
	return p, nil
}

func (s *Store) removePrefsDB(user string) {
	if _, err := s.db.Exec(`DELETE FROM "Preference" WHERE "userId" = $1`, user); err != nil {
		slog.Error("promotion: hapus preferensi gagal", "err", err)
	}
}
