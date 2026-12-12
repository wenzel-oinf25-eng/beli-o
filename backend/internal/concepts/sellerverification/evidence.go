package sellerverification

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"belio/internal/errs"
)

// EvidencePrefix menandai bukti berupa berkas form (JSON) yang dikemas frontend di kolom evidenceUrl.
const EvidencePrefix = "belio-verif:v1:"

// MaxEvidence: batas panjang bukti berkas form, dalam karakter.
const MaxEvidence = 4000

// EvidenceForm: isi form verifikasi yang dikirim frontend (nama field sama dengan UI).
type EvidenceForm struct {
	ShopName     string `json:"shopName"`
	OwnerName    string `json:"ownerName"`
	NIK          string `json:"nik"`
	KTPURL       string `json:"ktpUrl"`
	ShopPhotoURL string `json:"shopPhotoUrl"`
	WhatsApp     string `json:"whatsapp"`
	Category     string `json:"category"`
	ShopDesc     string `json:"shopDesc"`
	Reason       string `json:"reason"`
	Rating       struct {
		Avg   float64 `json:"avg"`
		Count int     `json:"count"`
	} `json:"rating"`
}

var (
	nikRe = regexp.MustCompile(`^[0-9]{16}$`)
	waRe  = regexp.MustCompile(`^(\+62|62|0)8[0-9]{7,12}$`)
)

func httpURL(v string) bool {
	u, err := url.Parse(v)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && len(v) <= 500
}

// ValidateEvidence: requires bukti berawalan EvidencePrefix dengan JSON valid dan isian lengkap.
// Bukti yang bukan berkas form (tautan biasa) tidak diperiksa di sini.
func ValidateEvidence(raw string) error {
	bad := func(msg string) error { return errs.New(errs.Invalid, msg) }
	if len(raw) > MaxEvidence {
		return bad("Berkas verifikasi terlalu panjang")
	}
	var f EvidenceForm
	if err := json.Unmarshal([]byte(strings.TrimPrefix(raw, EvidencePrefix)), &f); err != nil {
		return bad("Berkas verifikasi tidak valid")
	}
	n := func(v string) int { return len([]rune(strings.TrimSpace(v))) }
	switch {
	case n(f.ShopName) < 1 || n(f.ShopName) > 80:
		return bad("Nama toko wajib diisi (maksimal 80 karakter)")
	case n(f.OwnerName) < 1 || n(f.OwnerName) > 80:
		return bad("Nama pemilik wajib diisi (maksimal 80 karakter)")
	case !nikRe.MatchString(strings.TrimSpace(f.NIK)):
		return bad("NIK harus 16 digit angka")
	case !httpURL(strings.TrimSpace(f.KTPURL)):
		return bad("Foto KTP wajib diunggah")
	case strings.TrimSpace(f.ShopPhotoURL) != "" && !httpURL(strings.TrimSpace(f.ShopPhotoURL)):
		return bad("Foto toko tidak valid")
	case !waRe.MatchString(strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(f.WhatsApp))):
		return bad("Nomor WhatsApp tidak valid")
	case n(f.Category) > 80 || n(f.ShopDesc) > 500:
		return bad("Jenis barang atau deskripsi terlalu panjang")
	case n(f.Reason) < 20 || n(f.Reason) > 500:
		return bad("Alasan 20 sampai 500 karakter")
	}
	return nil
}
