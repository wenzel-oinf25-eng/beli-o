package community

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Store yang menyimpan komunitas, domain, dan keanggotaan di PostgreSQL
// (tabel "Community", "CommunityDomain", "Membership").
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	s := New(nil)
	s.db = db
	return s, nil
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func (s *Store) createDB(name, location string) (string, error) {
	cid := id.New()
	_, err := s.db.Exec(`INSERT INTO "Community" ("id", "name", "location", "createdAt") VALUES ($1, $2, $3, $4)`,
		cid, name, location, s.now().UTC())
	if isUnique(err) {
		return "", errs.New(errs.Conflict, "Nama komunitas sudah ada")
	}
	if err != nil {
		return "", fmt.Errorf("simpan komunitas: %w", err)
	}
	return cid, nil
}

func (s *Store) existsDB(communityID string) (bool, error) {
	var ok bool
	err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM "Community" WHERE "id" = $1)`, communityID).Scan(&ok)
	return ok, err
}

func (s *Store) addDomainDB(communityID, emailDomain string) error {
	ok, err := s.existsDB(communityID)
	if err != nil {
		return fmt.Errorf("periksa komunitas: %w", err)
	}
	if !ok {
		return errs.New(errs.NotFound, "Komunitas tidak ada")
	}
	if strings.TrimSpace(emailDomain) == "" {
		return errs.New(errs.Invalid, "emailDomain wajib")
	}
	_, err = s.db.Exec(`INSERT INTO "CommunityDomain" ("id", "communityId", "emailDomain") VALUES ($1, $2, $3)`,
		id.New(), communityID, strings.ToLower(emailDomain))
	if isUnique(err) {
		return errs.New(errs.Conflict, "Domain sudah terdaftar")
	}
	if err != nil {
		return fmt.Errorf("simpan domain: %w", err)
	}
	return nil
}

func (s *Store) joinByDomainDB(user, emailDomain string) error {
	var cid string
	err := s.db.QueryRow(`SELECT "communityId" FROM "CommunityDomain" WHERE $1 = "emailDomain" OR $1 LIKE '%.' || "emailDomain" ORDER BY length("emailDomain") DESC LIMIT 1`, strings.ToLower(emailDomain)).Scan(&cid)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Domain tidak cocok dengan komunitas")
	}
	if err != nil {
		return fmt.Errorf("cari domain: %w", err)
	}
	res, err := s.db.Exec(`INSERT INTO "Membership" ("id", "userId", "communityId", "joinedAt") VALUES ($1, $2, $3, $4)
		ON CONFLICT ("userId", "communityId") DO NOTHING`, id.New(), user, cid, s.now().UTC())
	if err != nil {
		return fmt.Errorf("simpan keanggotaan: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.Conflict, "Sudah menjadi anggota")
	}
	return nil
}

func (s *Store) leaveDB(user, communityID string) error {
	res, err := s.db.Exec(`DELETE FROM "Membership" WHERE "userId" = $1 AND "communityId" = $2`, user, communityID)
	if err != nil {
		return fmt.Errorf("keluar komunitas: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.NotFound, "Bukan anggota komunitas ini")
	}
	return nil
}

func (s *Store) membersDB(communityID string) ([]string, error) {
	ok, err := s.existsDB(communityID)
	if err != nil {
		return nil, fmt.Errorf("periksa komunitas: %w", err)
	}
	if !ok {
		return nil, errs.New(errs.NotFound, "Komunitas tidak ada")
	}
	return s.strings(`SELECT "userId" FROM "Membership" WHERE "communityId" = $1 ORDER BY "joinedAt", "id"`, communityID)
}

func (s *Store) strings(q string, args ...any) ([]string, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("query komunitas: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("baca baris: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) matchesDomainDB(emailDomain string) bool {
	var ok bool
	if err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM "CommunityDomain" WHERE $1 = "emailDomain" OR $1 LIKE '%.' || "emailDomain")`, strings.ToLower(emailDomain)).Scan(&ok); err != nil {
		slog.Error("community: cek domain gagal", "err", err)
		return false
	}
	return ok
}

func (s *Store) communityOfDB(user string) []Community {
	rows, err := s.db.Query(`SELECT c."id", c."name", c."location", c."createdAt" FROM "Community" c
		JOIN "Membership" m ON m."communityId" = c."id" WHERE m."userId" = $1 ORDER BY c."createdAt", c."id"`, user)
	if err != nil {
		slog.Error("community: daftar komunitas gagal", "err", err)
		return []Community{}
	}
	defer func() { _ = rows.Close() }()
	out := []Community{}
	for rows.Next() {
		var c Community
		if err := rows.Scan(&c.ID, &c.Name, &c.Location, &c.CreatedAt); err != nil {
			slog.Error("community: baca baris gagal", "err", err)
			return []Community{}
		}
		out = append(out, c)
	}
	return out
}

func (s *Store) fellowMembersDB(user string) []string {
	out, err := s.strings(`SELECT DISTINCT m2."userId" FROM "Membership" m1
		JOIN "Membership" m2 ON m2."communityId" = m1."communityId" WHERE m1."userId" = $1 ORDER BY 1`, user)
	if err != nil {
		slog.Error("community: sesama anggota gagal", "err", err)
		return []string{}
	}
	return out
}

func (s *Store) removeUserDB(user string) {
	if _, err := s.db.Exec(`DELETE FROM "Membership" WHERE "userId" = $1`, user); err != nil {
		slog.Error("community: hapus keanggotaan gagal", "err", err)
	}
}
