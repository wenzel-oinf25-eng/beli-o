package review

import "testing"

func TestList(t *testing.T) {
	s := New(ticking())
	_, _ = s.Add("b1", "o1", "p1", 5, "bagus")
	_, _ = s.Add("b2", "o2", "p1", 3, "")
	_, _ = s.Add("b3", "o3", "p2", 4, "")
	t.Run("effects_only_reviews_of_that_product", func(t *testing.T) {
		got := s.List("p1")
		if len(got) != 2 {
			t.Fatalf("len = %d, ingin 2", len(got))
		}
		for _, r := range got {
			if r.Product != "p1" {
				t.Fatalf("review produk lain: %+v", r)
			}
		}
	})
	t.Run("effects_unknown_product_gets_empty_list", func(t *testing.T) {
		if got := s.List("p9"); len(got) != 0 {
			t.Fatalf("len = %d, ingin 0", len(got))
		}
	})
}

func TestRemoveByBuyer(t *testing.T) {
	s := New(ticking())
	_, _ = s.Add("b1", "o1", "p1", 5, "")
	_, _ = s.Add("b1", "o2", "p2", 4, "")
	_, _ = s.Add("b2", "o3", "p1", 3, "")
	t.Run("effects_removes_every_review_of_that_buyer", func(t *testing.T) {
		s.RemoveByBuyer("b1")
		if got := s.List("p1"); len(got) != 1 || got[0].Buyer != "b2" {
			t.Fatalf("p1 = %+v", got)
		}
		if got := s.List("p2"); len(got) != 0 {
			t.Fatalf("p2 = %+v", got)
		}
	})
	t.Run("effects_unknown_buyer_is_noop", func(t *testing.T) {
		s.RemoveByBuyer("nobody")
		if len(s.List("p1")) != 1 {
			t.Fatal("review b2 ikut terhapus")
		}
	})
}
