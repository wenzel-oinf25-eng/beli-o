package api

import (
	"io"
	"net/http"
	"strconv"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/upload"
	"belio/internal/errs"
)

// postUpload: POST /uploads, multipart/form-data dengan field `file` (JPG/PNG/WebP, maks. 4 MB) dan
// field opsional `purpose` = public (bawaan, gambar produk) atau private (foto identitas; hanya pemilik dan admin).
// Respons memuat url absolut. Bentuk {url} di tingkat atas dipertahankan agar kompatibel dengan klien unggah UI.
func (s *Server) postUpload(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxImageBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return errs.New(errs.Invalid, "Ukuran maksimal 4 MB")
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	f, hdr, err := r.FormFile("file")
	if err != nil {
		return errs.New(errs.Invalid, "Berkas tidak ditemukan")
	}
	defer func() { _ = f.Close() }()
	if hdr.Size > maxImageBytes {
		return errs.New(errs.Invalid, "Ukuran maksimal 4 MB")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil || len(data) > maxImageBytes {
		return errs.New(errs.Invalid, "Ukuran maksimal 4 MB")
	}
	ct, okImg := sniffImage(data)
	if !okImg {
		return errs.New(errs.Invalid, "Isi berkas bukan gambar JPG, PNG, atau WebP")
	}
	purpose := upload.Public
	if p := r.FormValue("purpose"); p != "" {
		purpose = upload.Purpose(p)
	}
	id, err := s.app.C.Upload.Put(userOf(r), purpose, ct, data)
	if err != nil {
		return err
	}
	url := s.cfg.FrontendOrigin + "/api/v1/uploads/" + id
	writeJSON(w, http.StatusCreated, map[string]any{"url": url, "data": map[string]string{"id": id, "url": url}})
	return nil
}

// getUpload: GET /uploads/{id}. public: siapa saja (cache panjang, id tidak bisa ditebak);
// private: hanya admin dan pemilik, selain itu 404 agar keberadaannya tidak bocor.
func (s *Server) getUpload(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	f, err := s.app.C.Upload.Get(id)
	if err != nil {
		return err
	}
	h := w.Header()
	if f.Purpose == upload.Private {
		if u := userOf(r); u == "" || (u != f.Owner && roleOf(r) != authentication.Admin) {
			return errs.New(errs.NotFound, "Berkas tidak ada")
		}
		h.Set("Cache-Control", "private, no-store")
	} else {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	h.Set("Content-Type", f.ContentType)
	h.Set("Content-Length", strconv.Itoa(len(f.Data)))
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(f.Data)
	return nil
}
