package api

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

func (s *Server) applyPromotion(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ListingID    string `json:"listingId"`
		DurationDays int    `json:"durationDays"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.id("listingId", in.ListingID)
	v.intIn("durationDays", in.DurationDays, 1, 90)
	if err := v.done(); err != nil {
		return err
	}
	id, err := s.app.ApplyPromotion(sessionOf(r), in.ListingID, in.DurationDays)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

func (s *Server) cancelPromotion(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.C.Promotion.Cancel(id, userOf(r)); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) sellerPromotions(w http.ResponseWriter, r *http.Request) error {
	out := []promotionDTO{}
	for _, p := range s.app.C.Promotion.ListBySeller(userOf(r)) {
		out = append(out, toPromotion(p))
	}
	ok(w, out)
	return nil
}

func (s *Server) getPromotionSettings(w http.ResponseWriter, _ *http.Request) error {
	st := s.app.C.Promotion.GetSetting()
	ok(w, map[string]any{"totalSlots": st.TotalSlots, "smallSellerSharePercent": st.SmallSellerSharePercent})
	return nil
}

func (s *Server) setPromotionSettings(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		SmallSellerSharePercent *int `json:"smallSellerSharePercent"`
		TotalSlots              *int `json:"totalSlots"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	if in.SmallSellerSharePercent == nil && in.TotalSlots == nil {
		v.add("body", "minimal satu field harus diisi")
	}
	if in.SmallSellerSharePercent != nil {
		v.intIn("smallSellerSharePercent", *in.SmallSellerSharePercent, 0, 100)
	}
	if in.TotalSlots != nil {
		v.intIn("totalSlots", *in.TotalSlots, 1, 1000)
	}
	if err := v.done(); err != nil {
		return err
	}
	if in.SmallSellerSharePercent != nil {
		if err := s.app.SetSmallSellerShare(sessionOf(r), *in.SmallSellerSharePercent); err != nil {
			return err
		}
	}
	if in.TotalSlots != nil {
		if err := s.app.SetTotalSlots(sessionOf(r), *in.TotalSlots); err != nil {
			return err
		}
	}
	return s.getPromotionSettings(w, r)
}

func (s *Server) recommendations(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.app.GetRecommendations(sessionOf(r))
	if err != nil {
		return err
	}
	out := make([]productDTO, len(rows))
	for i, p := range rows {
		out[i] = toProduct(p, s.app.C.Promotion.IsPromoted(p.ID))
	}
	ok(w, out)
	return nil
}

func (s *Server) notifications(w http.ResponseWriter, r *http.Request) error {
	user := userOf(r)
	items := []notificationDTO{}
	for _, n := range s.app.C.Notification.List(user, 50) {
		items = append(items, toNotification(n))
	}
	ok(w, map[string]any{"items": items, "unread": s.app.C.Notification.UnreadCount(user)})
	return nil
}

func (s *Server) readNotification(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.C.Notification.MarkRead(id, userOf(r)); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) readAllNotifications(w http.ResponseWriter, r *http.Request) error {
	s.app.C.Notification.MarkAllRead(userOf(r))
	noContent(w)
	return nil
}

func (s *Server) sellerStats(w http.ResponseWriter, r *http.Request) error {
	st, err := s.app.SellerStats(sessionOf(r))
	if err != nil {
		return err
	}
	ok(w, toStats(st))
	return nil
}

func (s *Server) verificationStatus(w http.ResponseWriter, r *http.Request) error {
	ok(w, map[string]string{"status": string(s.app.C.Verification.StatusOf(userOf(r)))})
	return nil
}

const maxVerificationBytes = 9 << 20 // dua foto @ 4 MB + isian

// submitVerification menerima dua bentuk:
//   - multipart/form-data (form lengkap): storeName, ownerName, phone, nik (16 digit, wajib bila idType KTP),
//     idType (KTM|KTP, bawaan KTP), category, shopDesc, reason, idPhoto (wajib), storePhoto (opsional); foto JPG/PNG/WebP maks. 4 MB, isinya diperiksa (bukan hanya Content-Type);
//   - JSON {"evidenceUrl": "https://..."} untuk klien lama (tautan bukti).
//
// NIK dan foto KTP tidak pernah dikemas di evidenceUrl; keduanya tersimpan di PostgreSQL.
func (s *Server) submitVerification(w http.ResponseWriter, r *http.Request) error {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		return s.submitVerificationForm(w, r)
	}
	var in struct {
		EvidenceURL string `json:"evidenceUrl"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	if in.EvidenceURL == "" {
		v.add("evidenceUrl", "wajib diisi")
	}
	v.url("evidenceUrl", in.EvidenceURL, 500)
	if err := v.done(); err != nil {
		return err
	}
	id, err := s.app.C.Verification.Submit(userOf(r), in.EvidenceURL)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

func (s *Server) submitVerificationForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxVerificationBytes)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return errs.New(errs.Invalid, "Ukuran berkas terlalu besar (maksimal 4 MB per foto)")
		}
		return errs.New(errs.Invalid, "Form tidak valid")
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	photo := func(field string, required bool) (*sellerverification.Image, error) {
		f, hdr, err := r.FormFile(field)
		if err != nil {
			if required {
				return nil, errs.New(errs.Invalid, "Foto identitas wajib diunggah")
			}
			return nil, nil
		}
		defer func() { _ = f.Close() }()
		if hdr.Size > maxImageBytes {
			return nil, errs.New(errs.Invalid, "Ukuran maksimal 4 MB")
		}
		data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
		if err != nil || len(data) > maxImageBytes {
			return nil, errs.New(errs.Invalid, "Ukuran maksimal 4 MB")
		}
		ct, ok := sniffImage(data)
		if !ok {
			return nil, errs.New(errs.Invalid, "Isi berkas bukan gambar JPG, PNG, atau WebP")
		}
		return &sellerverification.Image{ContentType: ct, Data: data}, nil
	}
	idPhoto, err := photo("idPhoto", true)
	if err != nil {
		return err
	}
	storePhoto, err := photo("storePhoto", false)
	if err != nil {
		return err
	}
	idType := r.FormValue("idType")
	if idType == "" {
		idType = "KTP"
	}
	form := sellerverification.Form{
		StoreName: r.FormValue("storeName"), OwnerName: r.FormValue("ownerName"), Phone: r.FormValue("phone"),
		IDType: idType, Reason: r.FormValue("reason"),
		NIK: r.FormValue("nik"), Category: r.FormValue("category"), ShopDesc: r.FormValue("shopDesc"),
	}
	id, err := s.app.C.Verification.SubmitForm(userOf(r), form, *idPhoto, storePhoto)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

// verificationDocument: foto identitas hanya untuk ADMIN dan penjual pemiliknya.
// Pemilik lain mendapat 404 (bukan 403) agar keberadaan dokumen tidak bocor.
func (s *Server) verificationDocument(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	d, err := s.app.C.Verification.Document(id)
	if err != nil {
		return err
	}
	if roleOf(r) != authentication.Admin && d.Seller != userOf(r) {
		return errs.New(errs.NotFound, "Dokumen tidak ada")
	}
	h := w.Header()
	h.Set("Content-Type", d.ContentType)
	h.Set("Cache-Control", "private, no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Disposition", "inline")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(d.Data)
	return nil
}

func (s *Server) listVerifications(w http.ResponseWriter, r *http.Request) error {
	v := &validator{}
	status := v.qStr(r, "status", 20)
	if status != "" {
		v.oneOf("status", status, "PENDING", "APPROVED", "REJECTED")
	}
	email := v.qStr(r, "email", 100)
	if err := v.done(); err != nil {
		return err
	}
	rows, err := s.app.ListVerifications(sessionOf(r), sellerverification.Status(status), email)
	if err != nil {
		return err
	}
	out := make([]verificationDTO, len(rows))
	for i, x := range rows {
		out[i] = toVerificationView(x)
	}
	ok(w, out)
	return nil
}

func (s *Server) approveVerification(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.ApproveVerification(sessionOf(r), id); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) rejectVerification(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("reason", in.Reason, 1, 300)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.RejectVerification(sessionOf(r), id, in.Reason); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) adminSummary(w http.ResponseWriter, r *http.Request) error {
	v := &validator{}
	now := time.Now()
	parse := func(name string, def time.Time) time.Time {
		raw := r.URL.Query().Get(name)
		if raw == "" {
			return def
		}
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			v.add(name, "format harus RFC 3339, misalnya 2026-12-01T00:00:00Z")
			return def
		}
		return t
	}
	from := parse("from", now.AddDate(0, 0, -30))
	to := parse("to", now)
	if err := v.done(); err != nil {
		return err
	}
	rep, err := s.app.OrderSummary(sessionOf(r), from, to)
	if err != nil {
		return err
	}
	ok(w, map[string]int{"orderCount": rep.OrderCount, "totalIdr": rep.TotalIDR, "activeSellers": rep.ActiveSellers})
	return nil
}
