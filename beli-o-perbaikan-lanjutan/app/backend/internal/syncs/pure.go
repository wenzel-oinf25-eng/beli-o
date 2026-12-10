package syncs

import (
	"sort"

	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
)

type CartLine struct {
	Item     string
	Quantity int
}

type SellerGroup struct {
	Seller string
	Lines  []order.Line
}

// GroupBySeller: satu kelompok per penjual (urutan kemunculan), snapshot judul dan harga dari Product.
func GroupBySeller(lines []CartLine, products []product.Product) []SellerGroup {
	byID := map[string]product.Product{}
	for _, p := range products {
		byID[p.ID] = p
	}
	var groups []SellerGroup
	idx := map[string]int{}
	for _, l := range lines {
		p, ok := byID[l.Item]
		if !ok {
			continue
		}
		i, seen := idx[p.Seller]
		if !seen {
			i = len(groups)
			idx[p.Seller] = i
			groups = append(groups, SellerGroup{Seller: p.Seller})
		}
		groups[i].Lines = append(groups[i].Lines, order.Line{Item: p.ID, TitleSnapshot: p.Title, UnitPriceIDR: p.PriceIDR, Quantity: l.Quantity})
	}
	return groups
}

// MostBoughtCategory: kategori terbanyak dibeli (dibobot jumlah). Seri: ID terkecil. Kosong bila tidak ada.
func MostBoughtCategory(history []CartLine, products []product.Product) string {
	byID := map[string]product.Product{}
	for _, p := range products {
		byID[p.ID] = p
	}
	score := map[string]int{}
	for _, h := range history {
		for _, c := range byID[h.Item].CategoryIDs {
			score[c] += h.Quantity
		}
	}
	keys := make([]string, 0, len(score))
	for k := range score {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if score[keys[i]] != score[keys[j]] {
			return score[keys[i]] > score[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) == 0 {
		return ""
	}
	return keys[0]
}
