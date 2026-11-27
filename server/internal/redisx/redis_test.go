package redisx

import (
	"os"
	"testing"
	"time"
)

// Butuh Redis: REDIS_TEST_URL=redis://localhost:6379 go test ./internal/redisx
func TestRoundTrip(t *testing.T) {
	u := os.Getenv("REDIS_TEST_URL")
	if u == "" {
		t.Skip("REDIS_TEST_URL kosong")
	}
	c, err := New(u)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Del("t:k")
	if n, _ := c.Incr("t:k"); n != 1 {
		t.Fatal(n)
	}
	if err := c.Set("t:s", "halo", time.Minute); err != nil {
		t.Fatal(err)
	}
	if v, _ := c.Get("t:s"); v != "halo" {
		t.Fatal(v)
	}
	if _, err := c.Get("t:tidak-ada"); err != Nil {
		t.Fatal("harus Nil", err)
	}
	if ttl, _ := c.PTTL("t:s"); ttl <= 0 {
		t.Fatal(ttl)
	}
}
