package sellerverification

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Store yang menyimpan pengajuan verifikasi di PostgreSQL (tabel "SellerVerification").
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	s := New(nil)
	s.db = db
	return s, nil
}

const cols = `"id", "sellerId", "status"::text, "evidenceUrl", COALESCE("reviewedBy", ''), COALESCE("rejectionReason", ''), "submittedAt", "reviewedAt",
	COALESCE("storeName", ''), COALESCE("ownerName", ''), COALESCE("phone", ''), COALESCE("idType", ''), COALESCE("reason", ''), COALESCE("idDocumentId", ''), COALESCE("storeDocumentId", ''),
	COALESCE("nik", ''), COALESCE("category", ''), COALESCE("shopDesc", '')`

type scanner interface{ Scan(dest ...any) error }

func scan(sc scanner) (Request, error) {
	var r Request
	var status string
	var reviewedAt sql.NullTime
	if err := sc.Scan(&r.ID, &r.Seller, &status, &r.EvidenceURL, &r.ReviewedBy, &r.RejectionReason, &r.SubmittedAt, &reviewedAt,
		&r.StoreName, &r.OwnerName, &r.Phone, &r.IDType, &r.Reason, &r.IDDocument, &r.StoreDocument, &r.NIK, &r.Category, &r.ShopDesc); err != nil {
		return Request{}, err
	}
	r.Status = Status(status)
	if reviewedAt.Valid {
		t := reviewedAt.Time
		r.ReviewedAt = &t
	}
	return r, nil
}

// submitDB: kunci advisory per penjual membuat dua pengajuan serentak tidak bisa sama-sama lolos.
func (s *Store) submitDB(seller, evidenceURL string) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, "sellerverification:"+seller); err != nil {
		return "", fmt.Errorf("kunci pengajuan: %w", err)
	}
	var busy bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM "SellerVerification" WHERE "sellerId" = $1 AND "status" IN ('PENDING', 'APPROVED'))`, seller).Scan(&busy); err != nil {
		return "", fmt.Errorf("periksa pengajuan: %w", err)
	}
	if busy {
		return "", errs.New(errs.Conflict, "Sudah ada pengajuan PENDING atau APPROVED")
	}
	rid := id.New()
	if _, err := tx.Exec(`INSERT INTO "SellerVerification" ("id", "sellerId", "status", "evidenceUrl", "submittedAt")
		VALUES ($1, $2, 'PENDING', $3, $4)`, rid, seller, evidenceURL, s.now().UTC()); err != nil {
		return "", fmt.Errorf("simpan pengajuan: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit pengajuan: %w", err)
	}
	return rid, nil
}

// reviewDB menyetujui atau menolak. Urutan galat sama dengan versi memori:
// tidak ada (NOT_FOUND), bukan PENDING (CONFLICT), alasan kosong saat menolak (INVALID).
func (s *Store) reviewDB(requestID, reviewer string, to Status, reason string) error {
	var cur string
	err := s.db.QueryRow(`SELECT "status"::text FROM "SellerVerification" WHERE "id" = $1`, requestID).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Pengajuan tidak ada")
	}
	if err != nil {
		return fmt.Errorf("ambil pengajuan: %w", err)
	}
	if Status(cur) != Pending {
		return errs.New(errs.Conflict, "Pengajuan bukan PENDING")
	}
	if to == Rejected && strings.TrimSpace(reason) == "" {
		return errs.New(errs.Invalid, "Alasan tidak boleh kosong")
	}
	res, err := s.db.Exec(`UPDATE "SellerVerification" SET "status" = $2::"VerificationStatus", "reviewedBy" = $3,
		"rejectionReason" = NULLIF($4, ''), "reviewedAt" = $5 WHERE "id" = $1 AND "status" = 'PENDING'`,
		requestID, string(to), reviewer, reason, s.now().UTC())
	if err != nil {
		return fmt.Errorf("simpan keputusan: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 { // keduluan permintaan lain
		return errs.New(errs.Conflict, "Pengajuan bukan PENDING")
	}
	return nil
}

func (s *Store) statusOfDB(seller string) Status {
	var st string
	err := s.db.QueryRow(`SELECT "status"::text FROM "SellerVerification" WHERE "sellerId" = $1 ORDER BY "submittedAt" DESC, "id" DESC LIMIT 1`, seller).Scan(&st)
	if errors.Is(err, sql.ErrNoRows) {
		return Unverified
	}
	if err != nil {
		slog.Error("sellerverification: status gagal", "err", err)
		return Unverified
	}
	return Status(st)
}

func (s *Store) listDB(filter Status) []Request {
	if filter == Unverified { // UNVERIFIED hanya status turunan, tidak pernah tersimpan
		return []Request{}
	}
	rows, err := s.db.Query(`SELECT `+cols+` FROM "SellerVerification" WHERE ($1 = '' OR "status"::text = $1) ORDER BY "submittedAt", "id"`, string(filter))
	if err != nil {
		slog.Error("sellerverification: daftar gagal", "err", err)
		return []Request{}
	}
	defer func() { _ = rows.Close() }()
	out := []Request{}
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			slog.Error("sellerverification: baca baris gagal", "err", err)
			return []Request{}
		}
		out = append(out, r)
	}
	return out
}

func (s *Store) approvedSellersDB(sellers []string) []string {
	out := []string{}
	if len(sellers) == 0 {
		return out
	}
	rows, err := s.db.Query(`SELECT DISTINCT ON ("sellerId") "sellerId", "status"::text FROM "SellerVerification"
		WHERE "sellerId" = ANY($1) ORDER BY "sellerId", "submittedAt" DESC, "id" DESC`, sellers)
	if err != nil {
		slog.Error("sellerverification: penjual terverifikasi gagal", "err", err)
		return out
	}
	defer func() { _ = rows.Close() }()
	approved := map[string]bool{}
	for rows.Next() {
		var seller, st string
		if err := rows.Scan(&seller, &st); err != nil {
			slog.Error("sellerverification: baca baris gagal", "err", err)
			return out
		}
		approved[seller] = Status(st) == Approved
	}
	for _, x := range sellers {
		if approved[x] {
			out = append(out, x)
		}
	}
	return out
}

func insertDoc(tx *sql.Tx, seller string, img Image, at time.Time) (string, error) {
	did := id.New()
	if _, err := tx.Exec(`INSERT INTO "VerificationDocument" ("id", "sellerId", "contentType", "data", "createdAt") VALUES ($1, $2, $3, $4, $5)`,
		did, seller, img.ContentType, img.Data, at); err != nil {
		return "", fmt.Errorf("simpan foto: %w", err)
	}
	return did, nil
}

// submitFormDB: foto dan pengajuan dalam satu transaksi; kunci advisory seperti submitDB.
func (s *Store) submitFormDB(seller string, f Form, idPhoto Image, storePhoto *Image) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, "sellerverification:"+seller); err != nil {
		return "", fmt.Errorf("kunci pengajuan: %w", err)
	}
	var busy bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM "SellerVerification" WHERE "sellerId" = $1 AND "status" IN ('PENDING', 'APPROVED'))`, seller).Scan(&busy); err != nil {
		return "", fmt.Errorf("periksa pengajuan: %w", err)
	}
	if busy {
		return "", errs.New(errs.Conflict, "Sudah ada pengajuan PENDING atau APPROVED")
	}
	now := s.now().UTC()
	idDoc, err := insertDoc(tx, seller, idPhoto, now)
	if err != nil {
		return "", err
	}
	storeDoc := ""
	if storePhoto != nil {
		if storeDoc, err = insertDoc(tx, seller, *storePhoto, now); err != nil {
			return "", err
		}
	}
	rid := id.New()
	if _, err := tx.Exec(`INSERT INTO "SellerVerification" ("id", "sellerId", "status", "evidenceUrl", "submittedAt",
		"storeName", "ownerName", "phone", "idType", "reason", "idDocumentId", "storeDocumentId", "nik", "category", "shopDesc")
		VALUES ($1, $2, 'PENDING', $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11, ''), NULLIF($12, ''), NULLIF($13, ''), NULLIF($14, ''))`,
		rid, seller, DocumentPath+idDoc, now, f.StoreName, f.OwnerName, f.Phone, f.IDType, f.Reason, idDoc, storeDoc, f.NIK, f.Category, f.ShopDesc); err != nil {
		return "", fmt.Errorf("simpan pengajuan: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit pengajuan: %w", err)
	}
	return rid, nil
}

func (s *Store) documentDB(docID string) (Document, error) {
	var d Document
	err := s.db.QueryRow(`SELECT "id", "sellerId", "contentType", "data" FROM "VerificationDocument" WHERE "id" = $1`, docID).Scan(&d.ID, &d.Seller, &d.ContentType, &d.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, errs.New(errs.NotFound, "Dokumen tidak ada")
	}
	if err != nil {
		return Document{}, fmt.Errorf("ambil foto: %w", err)
	}
	return d, nil
}

func (s *Store) removeDocumentsDB(seller string) {
	if _, err := s.db.Exec(`DELETE FROM "VerificationDocument" WHERE "sellerId" = $1`, seller); err != nil {
		slog.Error("sellerverification: hapus foto gagal", "err", err)
	}
}
