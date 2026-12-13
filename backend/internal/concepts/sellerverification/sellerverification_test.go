package sellerverification

import (
	"strings"

	"testing"
	"time"

	"belio/internal/errs"
)

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

func ticking() func() time.Time {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(time.Second); return t }
}

func TestSubmit(t *testing.T) {
	t.Run("requires_evidence_not_blank", func(t *testing.T) {
		_, err := New(nil).Submit("s", "  ")
		want(t, err, errs.Invalid)
	})
	t.Run("requires_no_pending_or_approved_request", func(t *testing.T) {
		s := New(ticking())
		id, _ := s.Submit("s", "x")
		_, err := s.Submit("s", "y")
		want(t, err, errs.Conflict) // PENDING
		want(t, s.Approve(id, "admin"), "")
		_, err = s.Submit("s", "y")
		want(t, err, errs.Conflict) // APPROVED
	})
	t.Run("effects_allowed_again_after_rejection", func(t *testing.T) {
		s := New(ticking())
		id, _ := s.Submit("s", "x")
		want(t, s.Reject(id, "admin", "buram"), "")
		_, err := s.Submit("s", "y")
		want(t, err, "")
		if s.StatusOf("s") != Pending {
			t.Fatal("status terakhir harus PENDING")
		}
	})
}

func TestApprove(t *testing.T) {
	s := New(ticking())
	id, _ := s.Submit("s", "x")
	t.Run("requires_request_exists", func(t *testing.T) { want(t, s.Approve("zz", "admin"), errs.NotFound) })
	t.Run("effects_records_reviewer", func(t *testing.T) {
		want(t, s.Approve(id, "admin1"), "")
		r := s.List(Approved)[0]
		if r.ReviewedBy != "admin1" || r.ReviewedAt == nil {
			t.Fatalf("r = %+v", r)
		}
	})
	t.Run("requires_pending", func(t *testing.T) { want(t, s.Approve(id, "admin"), errs.Conflict) })
}

func TestReject(t *testing.T) {
	s := New(ticking())
	id, _ := s.Submit("s", "x")
	t.Run("requires_request_exists", func(t *testing.T) { want(t, s.Reject("zz", "a", "x"), errs.NotFound) })
	t.Run("requires_reason_not_blank", func(t *testing.T) { want(t, s.Reject(id, "a", "  "), errs.Invalid) })
	t.Run("effects_stores_reason", func(t *testing.T) {
		want(t, s.Reject(id, "a", "buram"), "")
		if r := s.List(Rejected)[0]; r.RejectionReason != "buram" {
			t.Fatalf("r = %+v", r)
		}
	})
	t.Run("requires_pending", func(t *testing.T) { want(t, s.Reject(id, "a", "lagi"), errs.Conflict) })
}

func TestStatusAndLists(t *testing.T) {
	s := New(ticking())
	t.Run("status_unverified_then_latest", func(t *testing.T) {
		if s.StatusOf("s") != Unverified {
			t.Fatal("harus UNVERIFIED")
		}
		id, _ := s.Submit("s", "x")
		if s.StatusOf("s") != Pending {
			t.Fatal("harus PENDING")
		}
		_ = s.Reject(id, "a", "buram")
		if s.StatusOf("s") != Rejected {
			t.Fatal("harus REJECTED")
		}
	})
	t.Run("approvedSellers_and_list_filter", func(t *testing.T) {
		a, _ := s.Submit("s1", "x")
		_, _ = s.Submit("s2", "y")
		_ = s.Approve(a, "admin")
		if got := s.ApprovedSellers([]string{"s1", "s2", "s3"}); len(got) != 1 || got[0] != "s1" {
			t.Fatalf("approved = %v", got)
		}
		if len(s.List(Pending)) != 1 || len(s.List("")) != 3 {
			t.Fatal("filter list salah")
		}
	})
}

func okForm() Form {
	return Form{StoreName: "Toko Sari", OwnerName: "Sari Dewi", Phone: "081234567890", IDType: "KTM", Reason: "Saya menjual buku dan perlengkapan kuliah bekas."}
}

var png = Image{ContentType: "image/png", Data: []byte{0x89, 'P', 'N', 'G', 1, 2, 3}}

func TestSubmitForm(t *testing.T) {
	t.Run("requires_valid_fields", func(t *testing.T) {
		for name, mut := range map[string]func(*Form){
			"nama_toko_pendek": func(f *Form) { f.StoreName = "ab" },
			"nama_pemilik":     func(f *Form) { f.OwnerName = " " },
			"telepon":          func(f *Form) { f.Phone = "12345" },
			"jenis_identitas":  func(f *Form) { f.IDType = "SIM" },
			"alasan_pendek":    func(f *Form) { f.Reason = "singkat" },
		} {
			f := okForm()
			mut(&f)
			_, err := New(nil).SubmitForm("s", f, png, nil)
			if errs.CodeOf(err) != errs.Invalid {
				t.Fatalf("%s: galat = %v", name, err)
			}
		}
	})
	t.Run("requires_16_digit_nik_for_ktp", func(t *testing.T) {
		f := okForm()
		f.IDType = "KTP"
		_, err := New(nil).SubmitForm("s", f, png, nil)
		want(t, err, errs.Invalid)
		f.NIK = "1234"
		_, err = New(nil).SubmitForm("s", f, png, nil)
		want(t, err, errs.Invalid)
		f.NIK = "3578123456789012"
		s := New(ticking())
		if _, err := s.SubmitForm("s", f, png, nil); err != nil {
			t.Fatal(err)
		}
		if r := s.List("")[0]; r.NIK != "3578123456789012" || strings.Contains(r.EvidenceURL, r.NIK) {
			t.Fatalf("baris = %+v", r)
		}
	})
	t.Run("requires_identity_photo", func(t *testing.T) {
		_, err := New(nil).SubmitForm("s", okForm(), Image{}, nil)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_no_pending_or_approved_request", func(t *testing.T) {
		s := New(ticking())
		if _, err := s.SubmitForm("s", okForm(), png, nil); err != nil {
			t.Fatal(err)
		}
		_, err := s.SubmitForm("s", okForm(), png, nil)
		want(t, err, errs.Conflict)
	})
	t.Run("effects_stores_form_photos_and_evidence_url", func(t *testing.T) {
		s := New(ticking())
		store := Image{ContentType: "image/jpeg", Data: []byte{0xff, 0xd8, 0xff}}
		rid, err := s.SubmitForm("s", okForm(), png, &store)
		if err != nil {
			t.Fatal(err)
		}
		r := s.List("")[0]
		if r.ID != rid || r.StoreName != "Toko Sari" || r.IDType != "KTM" || r.IDDocument == "" || r.StoreDocument == "" || r.EvidenceURL != DocumentPath+r.IDDocument {
			t.Fatalf("baris = %+v", r)
		}
		d, err := s.Document(r.IDDocument)
		if err != nil || d.Seller != "s" || d.ContentType != "image/png" {
			t.Fatalf("dokumen = %+v, %v", d, err)
		}
	})
	t.Run("requires_document_exists", func(t *testing.T) {
		_, err := New(nil).Document("x")
		want(t, err, errs.NotFound)
	})
	t.Run("effects_remove_documents_of_seller_only", func(t *testing.T) {
		s := New(ticking())
		_, _ = s.SubmitForm("a", okForm(), png, nil)
		_, _ = s.SubmitForm("b", okForm(), png, nil)
		var a, b string
		for _, r := range s.List("") {
			if r.Seller == "a" {
				a = r.IDDocument
			} else {
				b = r.IDDocument
			}
		}
		s.RemoveDocuments("a")
		if _, err := s.Document(a); errs.CodeOf(err) != errs.NotFound {
			t.Fatalf("dokumen a masih ada: %v", err)
		}
		if _, err := s.Document(b); err != nil {
			t.Fatalf("dokumen b hilang: %v", err)
		}
	})
}
