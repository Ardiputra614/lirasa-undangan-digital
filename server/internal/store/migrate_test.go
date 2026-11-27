package store

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"testing/fstest"

	"undangan-niskala/server/db"
)

func TestLoadMigrationsEmbedded(t *testing.T) {
	ms, err := LoadMigrations(db.Migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) < 6 || ms[0].Version != 1 {
		t.Fatalf("migrasi: %d", len(ms))
	}
	for _, m := range ms {
		if m.Up == "" || contains(m.Up, "+goose Down") {
			t.Errorf("%s: bagian Up salah", m.Name)
		}
	}
	if _, err := LoadMigrations(fstest.MapFS{"m/1_a.sql": {Data: []byte("-- +goose Up\nx")}, "m/01_b.sql": {Data: []byte("-- +goose Up\ny")}}, "m"); err == nil {
		t.Error("versi ganda harus ditolak")
	}
}

func contains(s, sub string) bool { return indexOf(s, sub) >= 0 }
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// Integrasi: TANDANG_TEST_PG=postgres://... go test ./server/internal/store -run Migrate
func TestMigrateIntegration(t *testing.T) {
	url := os.Getenv("TANDANG_TEST_PG")
	if url == "" {
		t.Skip("TANDANG_TEST_PG kosong")
	}
	ms, _ := LoadMigrations(db.Migrations, "migrations")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := Migrate(context.Background(), url, ms, log); err != nil { // DB bisa sudah termigrasi oleh test lain
		t.Fatalf("pertama: %v", err)
	}
	n, err := Migrate(context.Background(), url, ms, log)
	if err != nil || n != 0 {
		t.Fatalf("kedua harus no-op: n=%d err=%v", n, err)
	}
}
