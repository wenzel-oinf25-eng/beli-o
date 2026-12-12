package upload

import (
	"testing"

	"belio/internal/errs"
)

func TestUpload(t *testing.T) {
	t.Run("requires_data_and_known_purpose", func(t *testing.T) {
		s := New(nil)
		if _, err := s.Put("u", Public, "image/png", nil); errs.CodeOf(err) != errs.Invalid {
			t.Fatalf("kosong: %v", err)
		}
		if _, err := s.Put("u", "rahasia", "image/png", []byte{1}); errs.CodeOf(err) != errs.Invalid {
			t.Fatalf("purpose: %v", err)
		}
	})
	t.Run("effects_put_then_get_roundtrip", func(t *testing.T) {
		s := New(nil)
		id, err := s.Put("u", Private, "image/png", []byte{1, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		f, err := s.Get(id)
		if err != nil || f.Owner != "u" || f.Purpose != Private || f.ContentType != "image/png" || len(f.Data) != 3 {
			t.Fatalf("berkas = %+v, %v", f, err)
		}
	})
	t.Run("requires_file_exists", func(t *testing.T) {
		if _, err := New(nil).Get("x"); errs.CodeOf(err) != errs.NotFound {
			t.Fatalf("galat = %v", err)
		}
	})
	t.Run("effects_remove_by_owner_keeps_others", func(t *testing.T) {
		s := New(nil)
		a, _ := s.Put("a", Public, "image/png", []byte{1})
		b, _ := s.Put("b", Public, "image/png", []byte{1})
		s.RemoveByOwner("a")
		if _, err := s.Get(a); err == nil {
			t.Fatal("berkas a masih ada")
		}
		if _, err := s.Get(b); err != nil {
			t.Fatal("berkas b hilang")
		}
	})
}
