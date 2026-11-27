package app

import (
	"context"
	"log/slog"
	"time"

	"undangan-niskala/server/db"
	"undangan-niskala/server/internal/config"
	"undangan-niskala/server/internal/store"
)

func openStore(cfg config.Config, log *slog.Logger) (store.Store, error) {
	if cfg.DatabaseURL == "" {
		log.Warn("DATABASE_URL kosong: memakai store memori + data contoh")
		return store.NewMemory(), nil
	}
	if cfg.AutoMigrate {
		url := cfg.DatabaseURLDirect // advisory lock butuh koneksi langsung, bukan -pooler
		if url == "" {
			url = cfg.DatabaseURL
		}
		ms, err := store.LoadMigrations(db.Migrations, "migrations")
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		n, err := store.Migrate(ctx, url, ms, log)
		if err != nil {
			return nil, err
		}
		log.Info("AUTO_MIGRATE selesai", "baru", n, "total_file", len(ms))
	}
	pg, err := store.OpenNeon(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	log.Info("terhubung ke PostgreSQL")
	return pg, nil
}
