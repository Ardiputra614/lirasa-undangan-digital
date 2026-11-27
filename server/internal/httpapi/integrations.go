package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"undangan-niskala/server/internal/domain"
)

// CloudflarePurger mem-purge cache per URL undangan. Tanpa token (dev) hanya mencatat log.
type CloudflarePurger struct {
	ZoneID, Token, PublicURL string
	HTTP                     *http.Client
	Log                      *slog.Logger
}

func (p *CloudflarePurger) PurgeSlug(ctx context.Context, slug string) {
	if p.Token == "" || p.ZoneID == "" {
		p.Log.Info("purge cache (dev)", "slug", slug)
		return
	}
	body, _ := json.Marshal(map[string][]string{"files": {p.PublicURL + "/" + slug}})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.cloudflare.com/client/v4/zones/"+p.ZoneID+"/purge_cache", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := p.HTTP.Do(req)
	if err != nil {
		p.Log.Error("purge cloudflare", "slug", slug, "err", err)
		return
	}
	res.Body.Close()
}

// Turnstile memverifikasi token Cloudflare Turnstile. Tanpa secret (dev) selalu lolos.
type Turnstile struct {
	Secret string
	HTTP   *http.Client
}

func (t *Turnstile) Verify(ctx context.Context, token, ip string) bool {
	if t.Secret == "" {
		return true
	}
	if token == "" {
		return false
	}
	form := url.Values{"secret": {t.Secret}, "response": {token}, "remoteip": {ip}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := t.HTTP.Do(req)
	if err != nil {
		return true // fail-open agar tamu tidak terblokir saat Cloudflare gangguan; rate limit tetap berlaku
	}
	defer res.Body.Close()
	var out struct {
		Success bool `json:"success"`
	}
	_ = json.NewDecoder(res.Body).Decode(&out)
	return out.Success
}

// LogNotifier: invoice & pengingat. Produksi: email (SMTP/Resend) + WhatsApp Business API.
type LogNotifier struct{ Log *slog.Logger }

func (n LogNotifier) Invoice(_ context.Context, o *domain.Order, inv *domain.Invitation) {
	n.Log.Info("invoice terkirim", "ref", o.ReferenceID, "amount", o.Amount-o.Discount, "slug", inv.Slug)
}
func (n LogNotifier) Reminder(_ context.Context, inv *domain.Invitation, days int) {
	n.Log.Info("pengingat masa aktif", "slug", inv.Slug, "hari", days)
}

var defaultHTTP = &http.Client{Timeout: 10 * time.Second}
