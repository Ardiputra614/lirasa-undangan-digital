package ratelimit

import (
	"fmt"
	"testing"
	"time"

	"undangan-lirasa/server/internal/redisx"
)

// Redis mati: batas tetap jalan lewat memori, bukan hilang.
func TestRedisFallback(t *testing.T) {
	c, err := redisx.New("redis://127.0.0.1:1") // klien tetap dikembalikan walau ping gagal
	if err == nil {
		t.Fatal("port 1 seharusnya tertutup")
	}
	l := Redis{C: c, Fallback: NewMemory()}
	for i := 0; i < 3; i++ {
		if ok, _, _ := l.Allow("login", 3, time.Minute); !ok {
			t.Fatalf("permintaan ke-%d harus lolos", i+1)
		}
	}
	if ok, _, _ := l.Allow("login", 3, time.Minute); ok {
		t.Fatal("batas hilang saat Redis mati")
	}
}

func TestMemoryDropsExpired(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewMemory()
	l.Now = func() time.Time { return now }
	for i := 0; i < 50; i++ {
		l.Allow(fmt.Sprint(i), 1, time.Minute)
	}
	now = now.Add(2 * time.Minute)
	l.Allow("baru", 1, time.Minute)
	if len(l.m) != 1 {
		t.Fatalf("hitungan kedaluwarsa tidak dibuang: %d", len(l.m))
	}
}

func TestMemoryWindow(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewMemory()
	l.Now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if ok, _, _ := l.Allow("otp:0812", 3, 10*time.Minute); !ok {
			t.Fatalf("request ke-%d harus lolos", i+1)
		}
	}
	if ok, ra, _ := l.Allow("otp:0812", 3, 10*time.Minute); ok || ra <= 0 {
		t.Fatal("request ke-4 dalam 10 menit harus ditolak")
	}
	now = now.Add(10*time.Minute + time.Second)
	if ok, _, _ := l.Allow("otp:0812", 3, 10*time.Minute); !ok {
		t.Fatal("window baru harus lolos")
	}
}
