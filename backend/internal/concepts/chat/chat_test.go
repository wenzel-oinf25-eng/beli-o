package chat

import (
	"testing"
	"time"

	"belio/internal/errs"
)

func ticking() func() time.Time {
	t := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(time.Minute); return t }
}

func want(t *testing.T, err error, c errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != c {
		t.Fatalf("galat = %v, ingin %s", err, c)
	}
}

func TestSendValidation(t *testing.T) {
	t.Run("requires_valid_participants_and_body", func(t *testing.T) {
		s := New(ticking())
		_, err := s.Send("b", "b", "b", "x")
		want(t, err, errs.Invalid)
		_, err = s.Send("b", "s", "z", "x")
		want(t, err, errs.Forbidden)
		_, err = s.Send("b", "s", "b", "   ")
		want(t, err, errs.Invalid)
		long := make([]rune, MaxBody+1)
		for i := range long {
			long[i] = 'a'
		}
		_, err = s.Send("b", "s", "b", string(long))
		want(t, err, errs.Invalid)
	})
}

func TestSendBuyerStarts(t *testing.T) {
	t.Run("requires_buyer_to_start_conversation", func(t *testing.T) {
		s := New(ticking())
		_, err := s.Send("b", "s", "s", "halo")
		want(t, err, errs.Forbidden)
		if _, err := s.Send("b", "s", "b", "  Masih ada?  "); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Send("b", "s", "s", "Ada"); err != nil {
			t.Fatalf("balasan penjual: %v", err)
		}
	})
}

func TestSendTrimsAndOrders(t *testing.T) {
	t.Run("effects_trims_body_and_orders_thread", func(t *testing.T) {
		s := New(ticking())
		_, _ = s.Send("b", "s", "b", "  Masih ada?  ")
		_, _ = s.Send("b", "s", "s", "Ada")
		th := s.Thread("b", "s")
		if len(th) != 2 || th[0].Body != "Masih ada?" || th[1].Body != "Ada" {
			t.Fatalf("thread = %+v", th)
		}
	})
}

func TestUnreadAndMarkRead(t *testing.T) {
	t.Run("effects_unread_counts_per_recipient_and_markread", func(t *testing.T) {
		s := New(ticking())
		_, _ = s.Send("b", "s", "b", "satu")
		_, _ = s.Send("b", "s", "s", "dua")
		if s.UnreadCount("s") != 1 || s.UnreadCount("b") != 1 {
			t.Fatalf("unread s=%d b=%d", s.UnreadCount("s"), s.UnreadCount("b"))
		}
		s.MarkRead("b", "s", "s")
		if s.UnreadCount("s") != 0 || s.UnreadCount("b") != 1 {
			t.Fatalf("setelah baca: s=%d b=%d", s.UnreadCount("s"), s.UnreadCount("b"))
		}
	})
}

func TestConversations(t *testing.T) {
	t.Run("effects_conversations_newest_first_with_last_message", func(t *testing.T) {
		s := New(ticking())
		_, _ = s.Send("b", "s1", "b", "ke s1")
		_, _ = s.Send("b", "s2", "b", "ke s2")
		_, _ = s.Send("b", "s1", "b", "ke s1 lagi")
		cs := s.Conversations("b", AsBuyer)
		if len(cs) != 2 || cs[0].Seller != "s1" || cs[0].Last.Body != "ke s1 lagi" || cs[1].Seller != "s2" {
			t.Fatalf("daftar = %+v", cs)
		}
		if got := s.Conversations("s1", AsSeller); len(got) != 1 || got[0].Unread != 2 {
			t.Fatalf("sisi penjual = %+v", got)
		}
		if got := s.Conversations("s1", AsBuyer); len(got) != 0 {
			t.Fatalf("sisi salah = %+v", got)
		}
	})
}

func TestRemoveByUser(t *testing.T) {
	t.Run("effects_removes_only_messages_of_that_user", func(t *testing.T) {
		s := New(ticking())
		_, _ = s.Send("b1", "s", "b1", "a")
		_, _ = s.Send("b2", "s", "b2", "b")
		s.RemoveByUser("b1")
		if len(s.Thread("b1", "s")) != 0 || len(s.Thread("b2", "s")) != 1 {
			t.Fatal("hanya pesan b1 yang boleh terhapus")
		}
		s.RemoveByUser("s")
		if s.UnreadCount("b2") != 0 || len(s.Thread("b2", "s")) != 0 {
			t.Fatal("pesan yang melibatkan s harus terhapus")
		}
	})
}
