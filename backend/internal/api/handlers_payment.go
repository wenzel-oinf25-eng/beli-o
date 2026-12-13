package api

import (
	"net/http"

	"belio/internal/concepts/paymentchannel"
	"belio/internal/errs"
)

type channelDTO struct {
	Method      string `json:"method"`
	Provider    string `json:"provider"`
	AccountName string `json:"accountName"`
	AccountNo   string `json:"accountNo"`
}

func toChannels(cs []paymentchannel.Channel) []channelDTO {
	out := make([]channelDTO, len(cs))
	for i, c := range cs {
		out[i] = channelDTO{c.Method, c.Provider, c.AccountName, c.AccountNo}
	}
	return out
}

// withProviders mengisi penyedia pembayaran pilihan pembeli pada pesanan non-tunai.
func (s *Server) withProviders(orders []orderDTO) {
	ids := make([]string, 0, len(orders))
	for _, o := range orders {
		if o.PaymentMethod != "COD" {
			ids = append(ids, o.ID)
		}
	}
	m, err := s.app.C.Payment.ProvidersOf(ids)
	if err != nil {
		return // tampilan tanpa nama penyedia lebih baik daripada gagal memuat pesanan
	}
	for i := range orders {
		orders[i].PaymentProvider = m[orders[i].ID]
	}
}

// paymentOptions: penyedia non-tunai yang diterima semua penjual di keranjang.
func (s *Server) paymentOptions(w http.ResponseWriter, r *http.Request) error {
	out, err := s.app.PaymentOptions(sessionOf(r))
	if err != nil {
		return err
	}
	ok(w, out)
	return nil
}

func (s *Server) myPaymentChannels(w http.ResponseWriter, r *http.Request) error {
	cs, err := s.app.C.Payment.ListBySeller(userOf(r))
	if err != nil {
		return err
	}
	ok(w, toChannels(cs))
	return nil
}

func (s *Server) savePaymentChannels(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Channels []struct {
			Method      string `json:"method"`
			Provider    string `json:"provider"`
			AccountName string `json:"accountName"`
			AccountNo   string `json:"accountNo"`
		} `json:"channels"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	if len(in.Channels) > 30 {
		return errs.New(errs.Invalid, "Terlalu banyak kanal pembayaran")
	}
	chs := make([]paymentchannel.Input, len(in.Channels))
	for i, c := range in.Channels {
		chs[i] = paymentchannel.Input{Method: c.Method, Provider: c.Provider, AccountName: c.AccountName, AccountNo: c.AccountNo}
	}
	if err := s.app.C.Payment.Replace(userOf(r), chs); err != nil {
		return err
	}
	return s.myPaymentChannels(w, r)
}

// sellerPaymentChannels: pembeli melihat rekening penjual untuk instruksi bayar.
func (s *Server) sellerPaymentChannels(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	cs, err := s.app.C.Payment.ListBySeller(id)
	if err != nil {
		return err
	}
	ok(w, toChannels(cs))
	return nil
}
