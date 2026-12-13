package sellerverification

import (
	"reflect"
	"testing"
)

func TestApprovedSellers(t *testing.T) {
	s := New(ticking())
	id1, _ := s.Submit("s1", "x")
	id2, _ := s.Submit("s2", "y")
	_, _ = s.Submit("s3", "z")
	want(t, s.Approve(id1, "admin"), "")
	want(t, s.Reject(id2, "admin", "buram"), "")
	t.Run("effects_only_sellers_with_latest_approved", func(t *testing.T) {
		got := s.ApprovedSellers([]string{"s1", "s2", "s3", "s4"})
		if !reflect.DeepEqual(got, []string{"s1"}) {
			t.Fatalf("got = %v, ingin [s1]", got)
		}
	})
	t.Run("effects_empty_input_gets_empty_result", func(t *testing.T) {
		if got := s.ApprovedSellers(nil); len(got) != 0 {
			t.Fatalf("got = %v", got)
		}
	})
}

func TestStatusOf(t *testing.T) {
	s := New(ticking())
	t.Run("effects_unverified_when_never_submitted", func(t *testing.T) {
		if s.StatusOf("nobody") != Unverified {
			t.Fatal("seller tanpa pengajuan harus UNVERIFIED")
		}
	})
	t.Run("effects_follows_latest_request", func(t *testing.T) {
		id, _ := s.Submit("s", "x")
		if s.StatusOf("s") != Pending {
			t.Fatal("harus PENDING")
		}
		want(t, s.Approve(id, "admin"), "")
		if s.StatusOf("s") != Approved {
			t.Fatal("harus APPROVED")
		}
	})
}
