package community

import "testing"

func TestMatchesDomain(t *testing.T) {
	s, _ := setup(t)
	t.Run("effects_true_for_registered_domain", func(t *testing.T) {
		if !s.MatchesDomain("kampus.ac.id") {
			t.Fatal("domain terdaftar harus cocok")
		}
	})
	t.Run("effects_false_for_unknown_or_blank_domain", func(t *testing.T) {
		if s.MatchesDomain("lain.id") || s.MatchesDomain("") {
			t.Fatal("domain tak dikenal tidak boleh cocok")
		}
	})
}

func TestRemoveUser(t *testing.T) {
	s, id := setup(t)
	want(t, s.JoinByDomain("u1", "kampus.ac.id"), "")
	want(t, s.JoinByDomain("u2", "kampus.ac.id"), "")
	t.Run("effects_removes_user_from_every_community", func(t *testing.T) {
		s.RemoveUser("u1")
		members, err := s.Members(id)
		want(t, err, "")
		if len(members) != 1 || members[0] != "u2" {
			t.Fatalf("members = %v, ingin [u2]", members)
		}
		if len(s.CommunityOf("u1")) != 0 {
			t.Fatal("u1 masih punya komunitas")
		}
	})
	t.Run("effects_unknown_user_is_noop", func(t *testing.T) {
		s.RemoveUser("nobody")
		if members, _ := s.Members(id); len(members) != 1 {
			t.Fatalf("members = %v", members)
		}
	})
}
