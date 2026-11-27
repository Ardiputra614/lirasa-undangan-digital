package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(p, []byte("# komentar\nAPP_ENV=development                 # production di server\nT_KOSONG=                # isi nanti\nT_KUTIP=\"a # b\"\nT_URL=postgresql://u:p@h/db?sslmode=require\nexport T_EXPORT=1\nT_ADA=dari-file\n"), 0o600)
	t.Setenv("T_ADA", "dari-env")
	for _, k := range []string{"T_KOSONG", "T_KUTIP", "T_URL", "T_EXPORT"} {
		os.Unsetenv(k)
	}
	loadDotEnv(filepath.Join(t.TempDir(), "tidak-ada"), p)
	want := map[string]string{"T_KOSONG": "", "T_KUTIP": "a # b", "T_URL": "postgresql://u:p@h/db?sslmode=require", "T_EXPORT": "1", "T_ADA": "dari-env"}
	for k, v := range want {
		if got := os.Getenv(k); got != v {
			t.Errorf("%s = %q, mau %q", k, got, v)
		}
	}
}
