package store

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Migration = satu file goose (NNNNN_nama.sql), hanya bagian "-- +goose Up".
type Migration struct {
	Version int64
	Name    string
	Up      string
}

// LoadMigrations membaca & mengurutkan file migrasi dari fs (embed di binary).
func LoadMigrations(fsys fs.FS, dir string) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	var out []Migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		num, _, ok := strings.Cut(e.Name(), "_")
		v, err := strconv.ParseInt(num, 10, 64)
		if !ok || err != nil {
			return nil, fmt.Errorf("nama migrasi tidak valid: %s", e.Name())
		}
		b, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		up, err := upSection(string(b))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		out = append(out, Migration{Version: v, Name: e.Name(), Up: up})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	for i := 1; i < len(out); i++ {
		if out[i].Version == out[i-1].Version {
			return nil, fmt.Errorf("versi migrasi ganda: %d", out[i].Version)
		}
	}
	return out, nil
}

func upSection(s string) (string, error) {
	i := strings.Index(s, "-- +goose Up")
	if i < 0 {
		return "", fmt.Errorf("tidak ada '-- +goose Up'")
	}
	s = s[i+len("-- +goose Up"):]
	if j := strings.Index(s, "-- +goose Down"); j >= 0 {
		s = s[:j]
	}
	return strings.TrimSpace(s), nil
}

// Migrate menjalankan migrasi yang belum diterapkan. Kompatibel dengan tabel goose_db_version,
// jadi bisa dicampur dengan `goose up` manual. Aman untuk banyak instance: dikunci pg_advisory_lock,
// dan tiap file berjalan dalam SATU transaksi (gagal = batal semua isi file itu).
// Pakai koneksi DIRECT Neon (bukan -pooler): advisory lock butuh sesi tetap.
func Migrate(ctx context.Context, url string, ms []Migration, log *slog.Logger) (applied int, err error) {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return 0, fmt.Errorf("DATABASE_URL tidak valid: %w", err)
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return 0, err
	}
	defer conn.Close(context.Background())

	const lockID = 7262636 // "tandang"
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", lockID); err != nil {
		return 0, err
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", lockID) //nolint:errcheck

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS goose_db_version (
		id serial PRIMARY KEY, version_id bigint NOT NULL, is_applied boolean NOT NULL, tstamp timestamp DEFAULT now())`); err != nil {
		return 0, err
	}
	var cur int64
	if err := conn.QueryRow(ctx, `SELECT COALESCE(MAX(version_id), -1) FROM goose_db_version WHERE is_applied`).Scan(&cur); err != nil {
		return 0, err
	}
	if cur < 0 { // sama seperti goose: baris versi 0
		if _, err := conn.Exec(ctx, `INSERT INTO goose_db_version (version_id, is_applied) VALUES (0, true)`); err != nil {
			return 0, err
		}
		cur = 0
	}
	for _, m := range ms {
		if m.Version <= cur {
			continue
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return applied, err
		}
		// Protokol simple: satu file boleh berisi banyak statement.
		if _, err := tx.Conn().PgConn().Exec(ctx, m.Up).ReadAll(); err != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("migrasi %s gagal (dibatalkan): %w", m.Name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, true)`, m.Version); err != nil {
			_ = tx.Rollback(ctx)
			return applied, err
		}
		if err := tx.Commit(ctx); err != nil {
			return applied, err
		}
		applied++
		log.Info("migrasi diterapkan", "file", m.Name)
	}
	return applied, nil
}
