package api

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/promotion"
	"belio/internal/database"
	"belio/internal/seed"
	"belio/internal/syncs"
)

// upScripts membaca ../../migrations/*.sql dan mengambil bagian di antara "-- +goose Up" dan "-- +goose Down".
func upScripts(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../../migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("migrasi tidak ditemukan: %v", err)
	}
	sort.Strings(files)
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		txt := string(b)
		if i := strings.Index(txt, "-- +goose Up"); i >= 0 {
			txt = txt[i+len("-- +goose Up"):]
		}
		if i := strings.Index(txt, "-- +goose Down"); i >= 0 {
			txt = txt[:i]
		}
		out = append(out, txt)
	}
	return out
}

// openTestDB menyiapkan skema kosong pada DATABASE_URL_TEST (nama basis data wajib memuat "test") lalu menerapkan
// migrasi. Dilewati bila variabel tidak diatur. Paket api dan syncs memakai basis data yang sama, jadi jalankan
// dengan `go test -p 1`.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL_TEST")
	if dsn == "" {
		t.Skip("DATABASE_URL_TEST tidak diatur; tes PostgreSQL dilewati")
	}
	if !strings.Contains(dsn[strings.LastIndex(dsn, "/"):], "test") {
		t.Fatalf("nama basis data pada DATABASE_URL_TEST harus memuat \"test\": tes ini menghapus skema public")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	for _, f := range upScripts(t) {
		if _, err := db.Exec(f); err != nil {
			t.Fatalf("migrasi: %v", err)
		}
	}
	return db
}

// newPGServer seperti newServer, tetapi seluruh concept memakai PostgreSQL asli (C8: tes integrasi).
func newPGServer(t *testing.T, mut func(*Config)) (*httptest.Server, *syncs.App) {
	t.Helper()
	db := openTestDB(t)
	c, err := syncs.NewPostgresConcepts(db, authentication.Options{}, promotion.Options{})
	if err != nil {
		t.Fatal(err)
	}
	app := syncs.New(c)
	if err := seed.Demo(app, pw); err != nil {
		t.Fatalf("seed: %v", err)
	}
	cfg := Config{FrontendOrigin: origin, ExposeVerificationToken: true}
	if mut != nil {
		mut(&cfg)
	}
	srv := httptest.NewServer(New(app, cfg))
	t.Cleanup(srv.Close)
	return srv, app
}
