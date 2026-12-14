// Command seed memuat data demo ke PostgreSQL. Dijalankan terpisah dari API (C1):
//
//	DATABASE_URL=... SEED_PASSWORD=... go run ./cmd/seed
//
// Aman dijalankan berulang: bila data demo sudah ada (CONFLICT) perintah dilewati dan keluar dengan sukses.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/promotion"
	"belio/internal/database"
	"belio/internal/errs"
	"belio/internal/seed"
	"belio/internal/syncs"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	pw := os.Getenv("SEED_PASSWORD")
	if len(pw) < 8 {
		log.Error("SEED_PASSWORD wajib diisi, minimal 8 karakter")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	db, err := database.Open(ctx, os.Getenv("DATABASE_URL"))
	cancel()
	if err != nil {
		log.Error("gagal menghubungkan PostgreSQL", "err", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	concepts, err := syncs.NewPostgresConcepts(db, authentication.Options{}, promotion.Options{})
	if err != nil {
		log.Error("gagal membuat penyimpanan concept", "err", err)
		os.Exit(1)
	}
	app := syncs.New(concepts)

	switch err := seed.DemoKatalog(app, pw); {
	case err == nil:
		log.Info("data demo dimuat")
	case errs.CodeOf(err) == errs.Conflict:
		log.Info("data demo sudah ada, dilewati", "detail", err.Error())
	default:
		log.Error("seed gagal", "err", err)
		os.Exit(1)
	}
	if n := app.BackfillMemberships(); n > 0 {
		log.Info("keanggotaan komunitas disusulkan", "jumlah", n)
	}
}
