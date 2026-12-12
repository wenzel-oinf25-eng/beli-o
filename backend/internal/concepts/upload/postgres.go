package upload

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB memakai tabel "UploadedImage" (migrasi 202612110004_uploaded_image.sql).
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, fmt.Errorf("upload: koneksi nil")
	}
	s := New(nil)
	s.db = db
	return s, nil
}

func (s *Store) putDB(owner string, purpose Purpose, ct string, data []byte) (string, error) {
	fid := id.New()
	if _, err := s.db.Exec(`INSERT INTO "UploadedImage" ("id", "ownerId", "purpose", "contentType", "data", "createdAt") VALUES ($1, $2, $3, $4, $5, $6)`,
		fid, owner, string(purpose), ct, data, s.now().UTC()); err != nil {
		return "", fmt.Errorf("simpan gambar: %w", err)
	}
	return fid, nil
}

func (s *Store) getDB(fileID string) (File, error) {
	var f File
	var p string
	err := s.db.QueryRow(`SELECT "id", "ownerId", "purpose", "contentType", "data", "createdAt" FROM "UploadedImage" WHERE "id" = $1`, fileID).
		Scan(&f.ID, &f.Owner, &p, &f.ContentType, &f.Data, &f.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return File{}, errs.New(errs.NotFound, "Berkas tidak ada")
	}
	if err != nil {
		return File{}, fmt.Errorf("ambil gambar: %w", err)
	}
	f.Purpose = Purpose(p)
	return f, nil
}

func (s *Store) removeByOwnerDB(owner string) {
	if _, err := s.db.Exec(`DELETE FROM "UploadedImage" WHERE "ownerId" = $1`, owner); err != nil {
		slog.Error("upload: hapus gambar gagal", "err", err)
	}
}
