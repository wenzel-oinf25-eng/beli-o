// Package upload: concept Upload. Menyimpan gambar unggahan penjual di PostgreSQL.
// purpose "public" (gambar produk) boleh dibaca siapa saja yang tahu id-nya; "private" (mis. foto KTP) hanya pemilik dan admin.
// Pemeriksaan peran dan isi gambar dilakukan di lapisan API.
package upload

import (
	"database/sql"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Purpose string

const (
	Public  Purpose = "public"
	Private Purpose = "private"
)

type File struct {
	ID, Owner, ContentType string
	Purpose                Purpose
	Data                   []byte
	CreatedAt              time.Time
}

type Store struct {
	mu    sync.Mutex
	now   func() time.Time
	db    *sql.DB
	files map[string]*File
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now, files: map[string]*File{}}
}

// Put: requires isi tidak kosong dan purpose dikenal. effects: menambah berkas baru, mengembalikan id-nya.
func (s *Store) Put(owner string, purpose Purpose, contentType string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", errs.New(errs.Invalid, "Berkas kosong")
	}
	if purpose != Public && purpose != Private {
		return "", errs.New(errs.Invalid, "purpose harus public atau private")
	}
	if s.db != nil {
		return s.putDB(owner, purpose, contentType, data)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f := &File{ID: id.New(), Owner: owner, Purpose: purpose, ContentType: contentType, Data: data, CreatedAt: s.now()}
	s.files[f.ID] = f
	return f.ID, nil
}

// Get: requires berkas ada.
func (s *Store) Get(fileID string) (File, error) {
	if s.db != nil {
		return s.getDB(fileID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.files[fileID]
	if !ok {
		return File{}, errs.New(errs.NotFound, "Berkas tidak ada")
	}
	return *f, nil
}

// RemoveByOwner: menghapus semua berkas milik owner (dipakai saat akun dihapus).
func (s *Store) RemoveByOwner(owner string) {
	if s.db != nil {
		s.removeByOwnerDB(owner)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, f := range s.files {
		if f.Owner == owner {
			delete(s.files, k)
		}
	}
}
