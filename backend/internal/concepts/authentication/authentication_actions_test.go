package authentication

import "testing"

func TestVerifiedUsers(t *testing.T) {
	s := New(Options{})
	_, err := s.Register("Belum", "belum@x.id", "rahasia123", Buyer)
	want(t, err, "")
	id, _ := verified(t, s, "sudah@x.id")
	admin := s.CreateAdmin("Admin", "admin@x.id", "rahasia123")
	t.Run("effects_lists_only_verified_accounts", func(t *testing.T) {
		got := s.VerifiedUsers()
		ids := map[string]bool{}
		for _, p := range got {
			ids[p.ID] = true
		}
		if len(got) != 2 || !ids[id] || !ids[admin] {
			t.Fatalf("got = %+v", got)
		}
	})
	t.Run("effects_profile_carries_role_and_email", func(t *testing.T) {
		for _, p := range s.VerifiedUsers() {
			if p.ID == id && (p.Email != "sudah@x.id" || p.Role != Buyer) {
				t.Fatalf("profil = %+v", p)
			}
		}
	})
}
