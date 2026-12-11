// Command api menjalankan REST API Beli-O. Konfigurasi hanya lewat variabel lingkungan (C7).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"belio/internal/api"
	"belio/internal/concepts/authentication"
	"belio/internal/concepts/promotion"
	"belio/internal/database"
	"belio/internal/errs"
	"belio/internal/seed"
	"belio/internal/syncs"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func flag(key string) bool { return strings.EqualFold(os.Getenv(key), "true") }

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	origin := os.Getenv("FRONTEND_ORIGIN")
	if origin == "" {
		log.Error("FRONTEND_ORIGIN wajib diisi (satu-satunya origin yang diizinkan)")
		os.Exit(1)
	}
	sameSite := http.SameSiteLaxMode
	switch strings.ToLower(env("COOKIE_SAMESITE", "lax")) {
	case "strict":
		sameSite = http.SameSiteStrictMode
	case "none":
		sameSite = http.SameSiteNoneMode // wajib bersama COOKIE_SECURE=true
	}
	cfg := api.Config{
		FrontendOrigin:          origin,
		CookieSecure:            flag("COOKIE_SECURE"),
		SameSite:                sameSite,
		TrustProxy:              flag("TRUST_PROXY"),
		ExposeVerificationToken: flag("EXPOSE_VERIFICATION_TOKEN"),
	}
	if sameSite == http.SameSiteNoneMode && !cfg.CookieSecure {
		log.Error("COOKIE_SAMESITE=none membutuhkan COOKIE_SECURE=true")
		os.Exit(1)
	}

	// Hubungkan backend ke PostgreSQL.
	dbCtx, cancelDB := context.WithTimeout(context.Background(), 5*time.Second)
	db, err := database.Open(dbCtx, os.Getenv("DATABASE_URL"))
	cancelDB()

	if err != nil {
		log.Error("gagal menghubungkan PostgreSQL", "err", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	// Semua concept memakai PostgreSQL (Neon): tidak ada data yang hilang saat server restart.
	concepts, err := syncs.NewPostgresConcepts(db, authentication.Options{}, promotion.Options{})
	if err != nil {
		log.Error("gagal membuat penyimpanan concept", "err", err)
		os.Exit(1)
	}

	app := syncs.New(concepts)
	if flag("SEED_DEMO") {
		pw := os.Getenv("SEED_PASSWORD")
		if len(pw) < 8 {
			log.Error("SEED_DEMO=true membutuhkan SEED_PASSWORD minimal 8 karakter")
			os.Exit(1)
		}
		switch err := seed.Demo(app, pw); {
		case err == nil:
			log.Info("data demo dimuat")
		case errs.CodeOf(err) == errs.Conflict:
			// Basis data persisten: data demo sudah ada dari start sebelumnya.
			log.Info("data demo sudah ada, dilewati", "detail", err.Error())
		default:
			log.Error("seed gagal", "err", err)
			os.Exit(1)
		}
	}
	if n := app.BackfillMemberships(); n > 0 {
		log.Info("keanggotaan komunitas disusulkan", "jumlah", n)
	}

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           api.New(app, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { // promosi kedaluwarsa diakhiri berkala
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				app.C.Promotion.ExpireDue()
			}
		}
	}()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	log.Info("API berjalan", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server berhenti", "err", err)
		os.Exit(1)
	}
}
