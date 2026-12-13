package paymentchannel

import (
	"testing"

	"belio/internal/errs"
)

func want(t *testing.T, err error, c errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != c {
		t.Fatalf("galat = %v, ingin %s", err, c)
	}
}

func TestReplaceValidation(t *testing.T) {
	t.Run("requires_known_method_and_provider", func(t *testing.T) {
		s := New()
		want(t, s.Replace("s", []Input{{Method: "QRIS_SIM", Provider: "BRI"}}), errs.Invalid)
		want(t, s.Replace("s", []Input{{Method: "CASH", Provider: "BCA"}}), errs.Invalid)
	})
	t.Run("requires_no_duplicates_and_sane_account", func(t *testing.T) {
		s := New()
		dup := Input{Method: "QRIS_SIM", Provider: "DANA"}
		want(t, s.Replace("s", []Input{dup, dup}), errs.Invalid)
		want(t, s.Replace("s", []Input{{Method: "TRANSFER_SIM", Provider: "BCA", AccountNo: "12;DROP"}}), errs.Invalid)
		long := make([]byte, 81)
		for i := range long {
			long[i] = 'a'
		}
		want(t, s.Replace("s", []Input{{Method: "TRANSFER_SIM", Provider: "BCA", AccountName: string(long)}}), errs.Invalid)
	})
	t.Run("requires_at_most_30_channels", func(t *testing.T) {
		want(t, New().Replace("s", make([]Input, 31)), errs.Invalid)
	})
}

func TestReplaceEffects(t *testing.T) {
	t.Run("effects_replaces_all_channels_of_one_seller", func(t *testing.T) {
		s := New()
		if err := s.Replace("a", []Input{{Method: "QRIS_SIM", Provider: "DANA", AccountName: " Sari "}}); err != nil {
			t.Fatal(err)
		}
		if err := s.Replace("b", []Input{{Method: "TRANSFER_SIM", Provider: "BCA", AccountNo: "123 456"}}); err != nil {
			t.Fatal(err)
		}
		if err := s.Replace("a", []Input{{Method: "TRANSFER_SIM", Provider: "BRI"}}); err != nil {
			t.Fatal(err)
		}
		a, _ := s.ListBySeller("a")
		b, _ := s.ListBySeller("b")
		if len(a) != 1 || a[0].Provider != "BRI" || len(b) != 1 {
			t.Fatalf("a=%+v b=%+v", a, b)
		}
	})
	t.Run("effects_trims_account_name", func(t *testing.T) {
		s := New()
		_ = s.Replace("a", []Input{{Method: "QRIS_SIM", Provider: "DANA", AccountName: " Sari "}})
		if c, _ := s.ListBySeller("a"); c[0].AccountName != "Sari" {
			t.Fatalf("nama = %q", c[0].AccountName)
		}
	})
	t.Run("effects_empty_list_restores_platform_default", func(t *testing.T) {
		s := New()
		_ = s.Replace("a", []Input{{Method: "QRIS_SIM", Provider: "DANA"}})
		_ = s.Replace("a", nil)
		if c, _ := s.ListBySeller("a"); len(c) != 0 {
			t.Fatalf("kanal tersisa: %+v", c)
		}
	})
}

func TestSupports(t *testing.T) {
	t.Run("requires_known_provider_even_without_channels", func(t *testing.T) {
		s := New()
		if ok, _ := s.Supports("s", "QRIS_SIM", "DANA"); !ok {
			t.Fatal("penjual tanpa kanal harus menerima penyedia bawaan")
		}
		if ok, _ := s.Supports("s", "QRIS_SIM", "BRI"); ok {
			t.Fatal("penyedia tak dikenal harus ditolak")
		}
	})
	t.Run("effects_registered_channels_restrict_acceptance", func(t *testing.T) {
		s := New()
		_ = s.Replace("s", []Input{{Method: "TRANSFER_SIM", Provider: "BCA"}})
		if ok, _ := s.Supports("s", "TRANSFER_SIM", "BCA"); !ok {
			t.Fatal("kanal terdaftar harus diterima")
		}
		if ok, _ := s.Supports("s", "TRANSFER_SIM", "BRI"); ok {
			t.Fatal("kanal tak terdaftar harus ditolak")
		}
		if ok, _ := s.Supports("s", "PAYLATER_SIM", "Kredivo"); ok {
			t.Fatal("metode tak terdaftar harus ditolak")
		}
	})
}

func TestSelection(t *testing.T) {
	t.Run("requires_order_and_provider", func(t *testing.T) {
		s := New()
		want(t, s.Select("", "BCA"), errs.Invalid)
		want(t, s.Select("o1", ""), errs.Invalid)
	})
	t.Run("effects_records_provider_per_order", func(t *testing.T) {
		s := New()
		_ = s.Select("o1", "BCA")
		_ = s.Select("o2", "DANA")
		_ = s.Select("o1", "BRI")
		m, _ := s.ProvidersOf([]string{"o1", "o2", "o3"})
		if m["o1"] != "BRI" || m["o2"] != "DANA" || len(m) != 2 {
			t.Fatalf("m = %v", m)
		}
	})
}

func TestRemoveBySeller(t *testing.T) {
	t.Run("effects_removes_only_that_seller", func(t *testing.T) {
		s := New()
		_ = s.Replace("a", []Input{{Method: "QRIS_SIM", Provider: "DANA"}})
		_ = s.Replace("b", []Input{{Method: "QRIS_SIM", Provider: "OVO"}})
		_ = s.RemoveBySeller("a")
		a, _ := s.ListBySeller("a")
		b, _ := s.ListBySeller("b")
		if len(a) != 0 || len(b) != 1 {
			t.Fatalf("a=%v b=%v", a, b)
		}
	})
	t.Run("requires_catalog_to_list_every_method", func(t *testing.T) {
		for _, m := range Methods {
			if len(Catalog[m]) == 0 {
				t.Fatalf("metode %s tanpa penyedia", m)
			}
		}
	})
}
