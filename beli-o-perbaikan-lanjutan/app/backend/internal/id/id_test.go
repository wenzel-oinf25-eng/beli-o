package id

import (
	"regexp"
	"sync"
	"testing"
)

// Ganti pola ini sesuai format ID Anda (contoh di sini: UUID v4).
var formatID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func TestNewTidakKosongDanFormatBenar(t *testing.T) {
	got := New()
	if got == "" {
		t.Fatal("ID tidak boleh kosong")
	}
	if !formatID.MatchString(got) {
		t.Fatalf("format ID tidak sesuai: %q", got)
	}
}

func TestNewUnik(t *testing.T) {
	const n = 10000
	seen := make(map[string]struct{}, n)
	for i := 0; i < n; i++ {
		v := New()
		if _, ada := seen[v]; ada {
			t.Fatalf("ID duplikat di iterasi %d: %q", i, v)
		}
		seen[v] = struct{}{}
	}
}

func TestNewAmanDipakaiBersamaan(t *testing.T) {
	const workers, perWorker = 8, 1000
	var (
		mu   sync.Mutex
		seen = make(map[string]struct{}, workers*perWorker)
		wg   sync.WaitGroup
	)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				v := New()
				mu.Lock()
				if _, ada := seen[v]; ada {
					mu.Unlock()
					t.Errorf("ID duplikat saat paralel: %q", v)
					return
				}
				seen[v] = struct{}{}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
}
