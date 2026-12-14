// Package agentreport mengirim ringkasan harian Lirasa ke penerima laporan ARVE Agent
// (lihat docs/REPORT_INGEST.md di repo arve-agent).
//
// Aktif hanya bila ARVE_AGENT_REPORT_URL dan ARVE_AGENT_REPORT_TOKEN diisi. Isinya hanya angka:
// order per status, pendapatan lunas, paket, undangan dibuat/terbit per tema, dan pengguna baru.
// Tidak ada nama, email, nomor HP, data tamu, RSVP, ucapan, atau slug undangan.
package agentreport

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"undangan-lirasa/server/internal/store"
)

var WIB = time.FixedZone("WIB", 7*3600)

type Config struct {
	URL   string
	Token string
}

func FromEnv() Config {
	return Config{URL: strings.TrimSpace(os.Getenv("ARVE_AGENT_REPORT_URL")), Token: strings.TrimSpace(os.Getenv("ARVE_AGENT_REPORT_TOKEN"))}
}

func (c Config) Enabled() bool { return c.URL != "" && c.Token != "" }

// Valid: https wajib, kecuali ke mesin sendiri.
func (c Config) Valid() error {
	u, err := url.Parse(c.URL)
	if err != nil || u.Host == "" {
		return errors.New("ARVE_AGENT_REPORT_URL tidak valid")
	}
	if u.Scheme == "https" {
		return nil
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()) {
		return nil
	}
	return errors.New("ARVE_AGENT_REPORT_URL harus https (http hanya untuk localhost)")
}

type money struct {
	Count  int `json:"count"`
	Amount int `json:"amount"`
}

func inDay(t *time.Time, a, b time.Time) bool { return t != nil && !t.Before(a) && t.Before(b) }

// Build menyusun laporan satu hari (tanggal WIB).
func Build(ctx context.Context, st store.Store, day time.Time, now time.Time) (map[string]any, error) {
	d := day.In(WIB)
	a := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, WIB)
	b := a.AddDate(0, 0, 1)

	orders, err := st.ListOrders(ctx, "")
	if err != nil {
		return nil, err
	}
	created := map[string]int{}
	paid, refunded := money{}, money{}
	var discount int
	paidByPkg, paidByKind := map[string]money{}, map[string]money{}
	for i := range orders {
		o := &orders[i]
		if inDay(&o.CreatedAt, a, b) {
			created[string(o.Status)]++
		}
		if inDay(o.PaidAt, a, b) {
			paid.Count++
			paid.Amount += o.Amount
			discount += o.Discount
			m := paidByPkg[string(o.Package)]
			m.Count++
			m.Amount += o.Amount
			paidByPkg[string(o.Package)] = m
			k := paidByKind[o.Kind]
			k.Count++
			k.Amount += o.Amount
			paidByKind[o.Kind] = k
		}
		if inDay(o.RefundedAt, a, b) {
			refunded.Count++
			refunded.Amount += o.Amount
		}
	}

	invs, err := st.ListInvitations(ctx, "")
	if err != nil {
		return nil, err
	}
	var invCreated, invPublished int
	byTheme, publishedByTheme, byStatus := map[string]int{}, map[string]int{}, map[string]int{}
	for i := range invs {
		inv := &invs[i]
		if inv.CreatedAt.Before(b) {
			byStatus[string(inv.Status)]++
		}
		if inDay(&inv.CreatedAt, a, b) {
			invCreated++
			byTheme[inv.Theme]++
		}
		if inDay(inv.FirstPaidAt, a, b) {
			invPublished++
			publishedByTheme[inv.Theme]++
		}
	}

	users, err := st.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	newUsers := 0
	for i := range users {
		if inDay(&users[i].CreatedAt, a, b) {
			newUsers++
		}
	}

	return map[string]any{
		"kind":         "daily_summary",
		"schema":       "lirasa.daily.v1",
		"date":         a.Format("2006-01-02"),
		"currency":     "IDR",
		"timezone":     "Asia/Jakarta",
		"generated_at": now.In(WIB).Format(time.RFC3339),
		"data": map[string]any{
			"orders": map[string]any{
				"created_by_status": created,
				"paid":              paid,
				"discount":          discount,
				"paid_by_package":   paidByPkg,
				"paid_by_kind":      paidByKind,
				"refunded":          refunded,
			},
			"invitations": map[string]any{
				"created":            invCreated,
				"published":          invPublished,
				"created_by_theme":   byTheme,
				"published_by_theme": publishedByTheme,
				"total_by_status":    byStatus,
			},
			"users": map[string]any{"new": newUsers},
		},
	}, nil
}

var client = &http.Client{Timeout: 20 * time.Second}

// Send mengirim satu laporan dengan Bearer token dan tanda tangan HMAC-SHA256 atas "<ts>.<body>".
func Send(ctx context.Context, c Config, payload map[string]any, now time.Time) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	ts := strconv.FormatInt(now.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(c.Token))
	mac.Write([]byte(ts + "." + string(body)))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("X-Arve-Timestamp", ts)
	req.Header.Set("X-Arve-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("ARVE Agent menjawab %d: %s", res.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}

// Sender mengirim laporan kemarin dan lusa (WIB) sekali sehari; gagal dicoba lagi di putaran berikutnya.
// Penerima menimpa laporan bertanggal sama, jadi kiriman ulang aman.
type Sender struct {
	Store  store.Store
	Config Config
	Now    func() time.Time

	mu   sync.Mutex
	sent string
}

func (s *Sender) Run(ctx context.Context) error {
	if !s.Config.Enabled() {
		return nil
	}
	if err := s.Config.Valid(); err != nil {
		return err
	}
	now := s.Now()
	y := now.In(WIB).AddDate(0, 0, -1)
	key := y.Format("2006-01-02")
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sent == key {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for _, day := range []time.Time{y.AddDate(0, 0, -1), y} {
		p, err := Build(ctx, s.Store, day, now)
		if err != nil {
			return err
		}
		if err := Send(ctx, s.Config, p, now); err != nil {
			return err
		}
	}
	s.sent = key
	return nil
}
