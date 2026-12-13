package promotion

import (
	"reflect"
	"testing"

	"belio/internal/errs"
)

func TestIsPromotedAndPromotedAmong(t *testing.T) {
	s := New(Options{Now: fixed(), TotalSlots: 5})
	id, err := s.Apply("s", "l1", 1, true)
	want(t, err, "")
	t.Run("effects_true_only_for_active_listing", func(t *testing.T) {
		if !s.IsPromoted("l1") || s.IsPromoted("l2") {
			t.Fatal("hanya l1 yang dipromosikan")
		}
	})
	t.Run("effects_promotedAmong_keeps_only_promoted", func(t *testing.T) {
		got := s.PromotedAmong([]string{"l2", "l1"})
		if !reflect.DeepEqual(got, []string{"l1"}) {
			t.Fatalf("got = %v, ingin [l1]", got)
		}
		if got := s.PromotedAmong(nil); len(got) != 0 {
			t.Fatalf("got = %v, ingin kosong", got)
		}
	})
	t.Run("effects_cancelled_listing_is_no_longer_promoted", func(t *testing.T) {
		want(t, s.Cancel(id, "s"), "")
		if s.IsPromoted("l1") {
			t.Fatal("l1 sudah dibatalkan")
		}
	})
}

func TestListBySeller(t *testing.T) {
	s := New(Options{Now: fixed(), TotalSlots: 5})
	_, _ = s.Apply("s", "l1", 1, true)
	_, _ = s.Apply("s", "l2", 1, true)
	_, _ = s.Apply("t", "l3", 1, true)
	t.Run("effects_only_that_sellers_promotions", func(t *testing.T) {
		if got := s.ListBySeller("s"); len(got) != 2 {
			t.Fatalf("len = %d, ingin 2", len(got))
		}
	})
	t.Run("effects_unknown_seller_gets_empty_list", func(t *testing.T) {
		if got := s.ListBySeller("nobody"); len(got) != 0 {
			t.Fatalf("len = %d, ingin 0", len(got))
		}
	})
}

func TestCancelForListing(t *testing.T) {
	s := New(Options{Now: fixed(), TotalSlots: 1})
	_, _ = s.Apply("s", "l1", 1, true)
	t.Run("effects_cancels_active_promotion_and_frees_slot", func(t *testing.T) {
		s.CancelForListing("l1")
		if s.IsPromoted("l1") {
			t.Fatal("l1 masih dipromosikan")
		}
		_, err := s.Apply("s", "l2", 1, true)
		want(t, err, "")
	})
	t.Run("effects_unknown_listing_is_noop", func(t *testing.T) {
		s.CancelForListing("tidak-ada")
	})
}

func TestGetSetting(t *testing.T) {
	s := New(Options{Now: fixed()})
	t.Run("effects_defaults", func(t *testing.T) {
		st := s.GetSetting()
		if st.TotalSlots != 10 || st.SmallSellerSharePercent != 30 {
			t.Fatalf("setting = %+v", st)
		}
	})
	t.Run("effects_reflects_updates", func(t *testing.T) {
		want(t, s.SetTotalSlots(3), "")
		want(t, s.SetSmallSellerShare(50), "")
		st := s.GetSetting()
		if st.TotalSlots != 3 || st.SmallSellerSharePercent != 50 {
			t.Fatalf("setting = %+v", st)
		}
	})
	t.Run("requires_valid_slots", func(t *testing.T) {
		want(t, s.SetTotalSlots(-1), errs.Invalid)
	})
}
