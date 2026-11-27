package ratelimit

import (
	"testing"
	"time"
)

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
