// Package sellerverification: concept SellerVerification. Tidak boleh mengimpor concept lain.
package sellerverification

import (
	"database/sql"
	"regexp"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Status string

const (
	Unverified Status = "UNVERIFIED"
	Pending    Status = "PENDING"
	Approved   Status = "APPROVED"
	Rejected   Status = "REJECTED"
)

type Request struct {
	ID, Seller, EvidenceURL string
	Status                  Status
	ReviewedBy              string
	RejectionReason         string
	SubmittedAt             time.Time
	ReviewedAt              *time.Time

	// Berkas form lengkap. Kosong pada pengajuan lama yang hanya berisi tautan bukti.
	StoreName, OwnerName, Phone, IDType, Reason string
	IDDocument, StoreDocument                   string
	NIK, Category, ShopDesc                     string // NIK hanya untuk admin; disimpan di PostgreSQL bersama foto KTP
}

// Form: isian pengajuan verifikasi dari penjual.
type Form struct {
	StoreName, OwnerName, Phone, IDType, Reason string
	NIK, Category, ShopDesc                     string // NIK wajib 16 digit bila IDType = KTP
}

// Image: foto yang diunggah (jenis isi sudah diperiksa oleh lapisan API).
type Image struct {
	ContentType string
	Data        []byte
}

// Document: foto tersimpan beserta pemiliknya.
type Document struct {
	ID, Seller, ContentType string
	Data                    []byte
}

// DocumentPath: alamat route untuk mengambil foto; disimpan sebagai evidenceUrl.
const DocumentPath = "/api/v1/verifications/documents/"

var (
	phoneRe = regexp.MustCompile(`^(\+62|62|0)8[0-9]{7,12}$`)
	nikRe   = regexp.MustCompile(`^[0-9]{16}$`)
)

func (f Form) validate() error {
	n := func(v string) int { return len([]rune(strings.TrimSpace(v))) }
	switch {
	case n(f.StoreName) < 3 || n(f.StoreName) > 80:
		return errs.New(errs.Invalid, "Nama toko 3 sampai 80 karakter")
	case n(f.OwnerName) < 3 || n(f.OwnerName) > 80:
		return errs.New(errs.Invalid, "Nama pemilik 3 sampai 80 karakter")
	case !phoneRe.MatchString(strings.TrimSpace(f.Phone)):
		return errs.New(errs.Invalid, "Nomor WhatsApp tidak valid")
	case f.IDType != "KTM" && f.IDType != "KTP":
		return errs.New(errs.Invalid, "Jenis identitas harus KTM atau KTP")
	case n(f.Reason) < 20 || n(f.Reason) > 500:
		return errs.New(errs.Invalid, "Alasan 20 sampai 500 karakter")
	case f.IDType == "KTP" && !nikRe.MatchString(f.NIK):
		return errs.New(errs.Invalid, "NIK harus 16 digit angka")
	case f.NIK != "" && !nikRe.MatchString(f.NIK):
		return errs.New(errs.Invalid, "NIK harus 16 digit angka")
	case n(f.Category) > 80 || n(f.ShopDesc) > 500:
		return errs.New(errs.Invalid, "Jenis barang maksimal 80 dan deskripsi maksimal 500 karakter")
	}
	return nil
}

type Store struct {
	docs map[string]*Document
	mu   sync.Mutex
	now  func() time.Time
	db   *sql.DB
	rows []*Request
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now, docs: map[string]*Document{}}
}

func (s *Store) pending(requestID string) (*Request, error) {
	for _, r := range s.rows {
		if r.ID == requestID {
			if r.Status != Pending {
				return nil, errs.New(errs.Conflict, "Pengajuan bukan PENDING")
			}
			return r, nil
		}
	}
	return nil, errs.New(errs.NotFound, "Pengajuan tidak ada")
}

func (s *Store) latest(seller string) *Request {
	var last *Request
	for _, r := range s.rows {
		if r.Seller == seller && (last == nil || !r.SubmittedAt.Before(last.SubmittedAt)) {
			last = r
		}
	}
	return last
}

// Submit: requires bukti tidak kosong dan tidak ada pengajuan PENDING atau APPROVED.
func (s *Store) Submit(seller, evidenceURL string) (string, error) {
	if strings.TrimSpace(evidenceURL) == "" {
		return "", errs.New(errs.Invalid, "Bukti tidak boleh kosong")
	}
	if s.db != nil {
		return s.submitDB(seller, evidenceURL)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.rows {
		if r.Seller == seller && (r.Status == Pending || r.Status == Approved) {
			return "", errs.New(errs.Conflict, "Sudah ada pengajuan PENDING atau APPROVED")
		}
	}
	r := &Request{ID: id.New(), Seller: seller, EvidenceURL: evidenceURL, Status: Pending, SubmittedAt: s.now()}
	s.rows = append(s.rows, r)
	return r.ID, nil
}

// Approve: requires pengajuan ada dan PENDING.
func (s *Store) Approve(requestID, reviewer string) error {
	if s.db != nil {
		return s.reviewDB(requestID, reviewer, Approved, "")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.pending(requestID)
	if err != nil {
		return err
	}
	t := s.now()
	r.Status, r.ReviewedBy, r.ReviewedAt = Approved, reviewer, &t
	return nil
}

// Reject: requires pengajuan ada dan PENDING, alasan tidak kosong.
func (s *Store) Reject(requestID, reviewer, reason string) error {
	if s.db != nil {
		return s.reviewDB(requestID, reviewer, Rejected, reason)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.pending(requestID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(reason) == "" {
		return errs.New(errs.Invalid, "Alasan tidak boleh kosong")
	}
	t := s.now()
	r.Status, r.RejectionReason, r.ReviewedBy, r.ReviewedAt = Rejected, reason, reviewer, &t
	return nil
}

// StatusOf: status pengajuan terakhir, atau UNVERIFIED.
func (s *Store) StatusOf(seller string) Status {
	if s.db != nil {
		return s.statusOfDB(seller)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.latest(seller); r != nil {
		return r.Status
	}
	return Unverified
}

// List: semua pengajuan, atau yang berstatus tertentu bila filter tidak kosong.
func (s *Store) List(filter Status) []Request {
	if s.db != nil {
		return s.listDB(filter)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Request{}
	for _, r := range s.rows {
		if filter == "" || r.Status == filter {
			out = append(out, *r)
		}
	}
	return out
}

func (s *Store) ApprovedSellers(sellers []string) []string {
	if s.db != nil {
		return s.approvedSellersDB(sellers)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []string{}
	for _, x := range sellers {
		if r := s.latest(x); r != nil && r.Status == Approved {
			out = append(out, x)
		}
	}
	return out
}

// SubmitForm: requires isian valid, foto identitas ada, dan tidak ada pengajuan PENDING atau APPROVED.
// Foto dan pengajuan tersimpan bersama atau tidak sama sekali. storePhoto boleh nil.
func (s *Store) SubmitForm(seller string, f Form, idPhoto Image, storePhoto *Image) (string, error) {
	f.StoreName, f.OwnerName, f.Reason = strings.TrimSpace(f.StoreName), strings.TrimSpace(f.OwnerName), strings.TrimSpace(f.Reason)
	f.Phone = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(f.Phone))
	f.NIK, f.Category, f.ShopDesc = strings.TrimSpace(f.NIK), strings.TrimSpace(f.Category), strings.TrimSpace(f.ShopDesc)
	if err := f.validate(); err != nil {
		return "", err
	}
	if len(idPhoto.Data) == 0 {
		return "", errs.New(errs.Invalid, "Foto identitas wajib diunggah")
	}
	if storePhoto != nil && len(storePhoto.Data) == 0 {
		storePhoto = nil
	}
	if s.db != nil {
		return s.submitFormDB(seller, f, idPhoto, storePhoto)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.rows {
		if r.Seller == seller && (r.Status == Pending || r.Status == Approved) {
			return "", errs.New(errs.Conflict, "Sudah ada pengajuan PENDING atau APPROVED")
		}
	}
	idDoc := id.New()
	s.docs[idDoc] = &Document{ID: idDoc, Seller: seller, ContentType: idPhoto.ContentType, Data: idPhoto.Data}
	storeDoc := ""
	if storePhoto != nil {
		storeDoc = id.New()
		s.docs[storeDoc] = &Document{ID: storeDoc, Seller: seller, ContentType: storePhoto.ContentType, Data: storePhoto.Data}
	}
	r := &Request{ID: id.New(), Seller: seller, EvidenceURL: DocumentPath + idDoc, Status: Pending, SubmittedAt: s.now(),
		StoreName: f.StoreName, OwnerName: f.OwnerName, Phone: f.Phone, IDType: f.IDType, Reason: f.Reason, IDDocument: idDoc, StoreDocument: storeDoc,
		NIK: f.NIK, Category: f.Category, ShopDesc: f.ShopDesc}
	s.rows = append(s.rows, r)
	return r.ID, nil
}

// Document: requires foto ada. Tidak mengubah state.
func (s *Store) Document(docID string) (Document, error) {
	if s.db != nil {
		return s.documentDB(docID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.docs[docID]
	if !ok {
		return Document{}, errs.New(errs.NotFound, "Dokumen tidak ada")
	}
	return *d, nil
}

// RemoveDocuments: menghapus semua foto milik seller (dipakai saat akun dihapus).
func (s *Store) RemoveDocuments(seller string) {
	if s.db != nil {
		s.removeDocumentsDB(seller)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, d := range s.docs {
		if d.Seller == seller {
			delete(s.docs, k)
		}
	}
}
