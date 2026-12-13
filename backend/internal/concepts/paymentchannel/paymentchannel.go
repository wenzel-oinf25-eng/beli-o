// Package paymentchannel: concept PaymentChannel. Kanal pembayaran non-tunai yang diterima tiap penjual
// (transfer bank, QRIS, paylater; simulasi) dan penyedia yang dipilih pembeli untuk sebuah pesanan.
// Concept ini tidak mengimpor concept lain; pemeriksaan peran dan keranjang dilakukan di lapisan sync.
package paymentchannel

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"belio/internal/errs"
	"belio/internal/id"
)

// Catalog: metode non-tunai dan penyedianya (simulasi). Urutan metode tetap agar UI stabil.
var Methods = []string{"TRANSFER_SIM", "QRIS_SIM", "PAYLATER_SIM"}

var Catalog = map[string][]string{
	"TRANSFER_SIM": {"BCA", "BRI", "BNI", "Mandiri"},
	"QRIS_SIM":     {"BCA", "DANA", "GoPay", "OVO"},
	"PAYLATER_SIM": {"Shopee PayLater", "GoPay Later", "Kredivo"},
}

// ValidProvider melaporkan apakah penyedia dikenal untuk metode non-tunai tersebut.
func ValidProvider(method, provider string) bool {
	for _, p := range Catalog[method] {
		if p == provider {
			return true
		}
	}
	return false
}

type Channel struct {
	ID, Seller, Method, Provider, AccountName, AccountNo string
}

type Input struct{ Method, Provider, AccountName, AccountNo string }

var accountNoRe = regexp.MustCompile(`^[0-9A-Za-z .\-+]*$`)

type Store struct {
	mu        sync.Mutex
	db        *sql.DB
	channels  []Channel
	selection map[string]string
}

func New() *Store { return &Store{selection: map[string]string{}} }

func validate(in []Input) error {
	if len(in) > 30 {
		return errs.New(errs.Invalid, "Terlalu banyak kanal pembayaran")
	}
	seen := map[string]bool{}
	for _, c := range in {
		if !ValidProvider(c.Method, c.Provider) {
			return errs.New(errs.Invalid, "Metode atau penyedia pembayaran tidak dikenal")
		}
		k := c.Method + "|" + c.Provider
		if seen[k] {
			return errs.New(errs.Invalid, "Kanal pembayaran ganda")
		}
		seen[k] = true
		if len(c.AccountName) > 80 || len(c.AccountNo) > 40 {
			return errs.New(errs.Invalid, "Nama atau nomor rekening terlalu panjang")
		}
		if !accountNoRe.MatchString(c.AccountNo) {
			return errs.New(errs.Invalid, "Nomor rekening tidak valid")
		}
	}
	return nil
}

// Replace: requires setiap kanal punya metode dan penyedia yang dikenal, tanpa duplikat, nama rekening
// maksimal 80 dan nomor maksimal 40 karakter (huruf, angka, spasi, titik, minus, plus).
// effects: seluruh kanal penjual diganti dengan daftar baru (daftar kosong = kembali ke bawaan platform).
func (s *Store) Replace(seller string, in []Input) error {
	if err := validate(in); err != nil {
		return err
	}
	if s.db != nil {
		return s.replaceDB(seller, in)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.channels[:0:0]
	for _, c := range s.channels {
		if c.Seller != seller {
			kept = append(kept, c)
		}
	}
	for _, c := range in {
		kept = append(kept, Channel{id.New(), seller, c.Method, c.Provider, strings.TrimSpace(c.AccountName), strings.TrimSpace(c.AccountNo)})
	}
	s.channels = kept
	return nil
}

// ListBySeller mengembalikan kanal terdaftar penjual (kosong = memakai bawaan platform).
func (s *Store) ListBySeller(seller string) ([]Channel, error) {
	if s.db != nil {
		return s.listDB(seller)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Channel{}
	for _, c := range s.channels {
		if c.Seller == seller {
			out = append(out, c)
		}
	}
	return out, nil
}

// Supports: penjual tanpa kanal sama sekali menerima semua penyedia bawaan; bila punya kanal, hanya yang terdaftar.
func (s *Store) Supports(seller, method, provider string) (bool, error) {
	cs, err := s.ListBySeller(seller)
	if err != nil {
		return false, err
	}
	if len(cs) == 0 {
		return ValidProvider(method, provider), nil
	}
	for _, c := range cs {
		if c.Method == method && c.Provider == provider {
			return true, nil
		}
	}
	return false, nil
}

// Select mencatat penyedia yang dipilih pembeli untuk pesanan (hanya untuk metode non-tunai).
func (s *Store) Select(orderID, provider string) error {
	if orderID == "" || provider == "" {
		return errs.New(errs.Invalid, "Pesanan dan penyedia wajib diisi")
	}
	if s.db != nil {
		return s.selectDB(orderID, provider)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.selection[orderID] = provider
	return nil
}

// ProvidersOf mengembalikan penyedia per pesanan (pesanan tanpa catatan tidak muncul).
func (s *Store) ProvidersOf(orderIDs []string) (map[string]string, error) {
	if s.db != nil {
		return s.providersDB(orderIDs)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]string{}
	for _, o := range orderIDs {
		if p, ok := s.selection[o]; ok {
			out[o] = p
		}
	}
	return out, nil
}

// RemoveBySeller menghapus kanal penjual (hapus akun).
func (s *Store) RemoveBySeller(seller string) error {
	if s.db != nil {
		if _, err := s.db.Exec(`DELETE FROM "PaymentChannel" WHERE "sellerId" = $1`, seller); err != nil {
			return fmt.Errorf("hapus kanal pembayaran: %w", err)
		}
		return nil
	}
	return s.Replace(seller, nil)
}
