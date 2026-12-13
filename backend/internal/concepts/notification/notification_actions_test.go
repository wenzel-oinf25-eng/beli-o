package notification

import "testing"

func TestUnreadCount(t *testing.T) {
	s := New(ticking())
	first, _ := s.Notify("u1", OrderPlaced, "o1")
	_, _ = s.Notify("u1", PaymentReported, "o2")
	_, _ = s.Notify("u2", OrderPlaced, "o3")
	t.Run("effects_counts_only_that_users_unread", func(t *testing.T) {
		if got := s.UnreadCount("u1"); got != 2 {
			t.Fatalf("u1 = %d, ingin 2", got)
		}
		if got := s.UnreadCount("nobody"); got != 0 {
			t.Fatalf("nobody = %d, ingin 0", got)
		}
	})
	t.Run("effects_decreases_after_mark_read", func(t *testing.T) {
		want(t, s.MarkRead(first, "u1"), "")
		if got := s.UnreadCount("u1"); got != 1 {
			t.Fatalf("u1 = %d, ingin 1", got)
		}
	})
}

func TestMarkAllRead(t *testing.T) {
	s := New(ticking())
	_, _ = s.Notify("u1", OrderPlaced, "o1")
	_, _ = s.Notify("u1", PaymentReported, "o2")
	_, _ = s.Notify("u2", OrderPlaced, "o3")
	t.Run("effects_marks_every_unread_of_user", func(t *testing.T) {
		s.MarkAllRead("u1")
		if s.UnreadCount("u1") != 0 {
			t.Fatal("u1 masih punya notifikasi belum dibaca")
		}
		for _, n := range s.List("u1", 0) {
			if n.ReadAt == nil {
				t.Fatalf("ReadAt kosong: %+v", n)
			}
		}
	})
	t.Run("effects_other_users_untouched", func(t *testing.T) {
		if s.UnreadCount("u2") != 1 {
			t.Fatal("notifikasi u2 ikut terbaca")
		}
	})
	t.Run("effects_idempotent_and_unknown_user_is_noop", func(t *testing.T) {
		s.MarkAllRead("u1")
		s.MarkAllRead("nobody")
		if s.UnreadCount("u1") != 0 {
			t.Fatal("u1 harus tetap 0")
		}
	})
}

func TestRemoveByUser(t *testing.T) {
	s := New(ticking())
	_, _ = s.Notify("u1", OrderPlaced, "o1")
	_, _ = s.Notify("u2", OrderPlaced, "o2")
	t.Run("effects_removes_all_of_that_user", func(t *testing.T) {
		s.RemoveByUser("u1")
		if len(s.List("u1", 0)) != 0 || s.UnreadCount("u1") != 0 {
			t.Fatal("notifikasi u1 masih ada")
		}
	})
	t.Run("effects_other_users_untouched", func(t *testing.T) {
		if len(s.List("u2", 0)) != 1 {
			t.Fatal("notifikasi u2 ikut terhapus")
		}
	})
	t.Run("effects_unknown_user_is_noop", func(t *testing.T) {
		s.RemoveByUser("nobody")
	})
}
