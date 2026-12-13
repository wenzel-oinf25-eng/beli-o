package product

import "testing"

func TestCategories(t *testing.T) {
	p, cat := setup()
	t.Run("effects_addCategory_then_listed", func(t *testing.T) {
		alat := p.AddCategory("Alat Tulis")
		got := p.ListCategories()
		seen := map[string]string{}
		for _, c := range got {
			seen[c.ID] = c.Name
		}
		if len(got) != 2 || seen[cat] != "Buku" || seen[alat] != "Alat Tulis" {
			t.Fatalf("kategori = %+v", got)
		}
	})
	t.Run("effects_listCategories_returns_copy", func(t *testing.T) {
		got := p.ListCategories()
		got[0].Name = "diubah"
		if p.ListCategories()[0].Name == "diubah" {
			t.Fatal("daftar kategori harus berupa salinan")
		}
	})
}
