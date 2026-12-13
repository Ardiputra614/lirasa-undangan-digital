// Package media: signed upload Cloudinary. API secret hanya ada di server; browser hanya
// menerima signature + timestamp untuk parameter yang sudah ditentukan server.
package media

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Cloudinary struct {
	CloudName, APIKey, APISecret, UploadPreset string
	HTTP                                       *http.Client
	Now                                        func() time.Time
	API                                        string // kosong = https://api.cloudinary.com (diisi di tes)
}

// Folder foto undangan. Nama lama "tandang/inv/" masih dikenali sampai semua foto lama diganti namanya.
const (
	Prefix    = "lirasa/inv/"
	OldPrefix = "tandang/inv/"
)

func Folder(invitationID string) string { return Prefix + invitationID }

// ErrNotFound: aset tidak ada di Cloudinary.
var ErrNotFound = errors.New("aset cloudinary tidak ditemukan")

func (c *Cloudinary) api() string {
	if c.API != "" {
		return c.API
	}
	return "https://api.cloudinary.com"
}

// SignParams: sha1("k1=v1&k2=v2..." + api_secret), parameter diurutkan alfabetis,
// tanpa file, cloud_name, resource_type, api_key (sesuai dokumentasi Cloudinary).
func SignParams(params map[string]string, secret string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + "=" + params[k]
	}
	h := sha1.Sum([]byte(strings.Join(parts, "&") + secret))
	return hex.EncodeToString(h[:])
}

type UploadTicket struct {
	URL          string            `json:"upload_url"`
	Fields       map[string]string `json:"fields"`
	MaxBytes     int               `json:"max_bytes"`
	AllowedTypes []string          `json:"allowed_types"`
}

const MaxUploadBytes = 20 << 20

// Sign membuat tiket upload untuk folder undangan. Preset "signed" di Cloudinary membatasi
// format (jpg, png, heic) dan ukuran 20 MB, serta menghapus metadata EXIF.
func (c *Cloudinary) Sign(invitationID string) UploadTicket {
	ts := strconv.FormatInt(c.Now().Unix(), 10)
	p := map[string]string{
		"folder":        Folder(invitationID),
		"timestamp":     ts,
		"upload_preset": c.UploadPreset,
	}
	sig := SignParams(p, c.APISecret)
	p["signature"] = sig
	p["api_key"] = c.APIKey
	return UploadTicket{
		URL:          fmt.Sprintf("%s/v1_1/%s/image/upload", c.api(), c.CloudName),
		Fields:       p,
		MaxBytes:     MaxUploadBytes,
		AllowedTypes: []string{"image/jpeg", "image/png", "image/heic", "image/heif"},
	}
}

// URL membuat URL foto dengan lebar maksimal (480, 960, atau 1600), tanpa crop.
// c_limit tidak boleh digabung dengan gravity (g_auto/g_xy_center): Cloudinary menolak URL-nya
// sehingga foto tidak tampil. Titik fokus dipakai di CSS (object-position) saat foto dipotong tampilan.
func URL(cloud, publicID string, width int, focalX, focalY *float64) string {
	return fmt.Sprintf("https://res.cloudinary.com/%s/image/upload/c_limit,w_%d/f_auto/q_auto/%s", cloud, width, publicID)
}

var Widths = []int{480, 960, 1600}

// DeleteFolder menghapus semua aset undangan (dipanggil job hapus data 90 hari).
func (c *Cloudinary) DeleteFolder(ctx context.Context, invitationID string) error {
	if c.APISecret == "" {
		return nil // dev tanpa kredensial
	}
	var urls []string
	for _, prefix := range []string{Folder(invitationID), OldPrefix + invitationID} {
		urls = append(urls,
			fmt.Sprintf("%s/v1_1/%s/resources/image/upload?prefix=%s", c.api(), c.CloudName, url.QueryEscape(prefix+"/")),
			fmt.Sprintf("%s/v1_1/%s/folders/%s", c.api(), c.CloudName, prefix))
	}
	for _, u := range urls {
		req, _ := http.NewRequestWithContext(ctx, http.MethodDelete, u, nil)
		req.SetBasicAuth(c.APIKey, c.APISecret)
		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		res.Body.Close()
		if res.StatusCode >= 300 && res.StatusCode != 404 {
			return fmt.Errorf("cloudinary delete %s: HTTP %d", u, res.StatusCode)
		}
	}
	return nil
}

// Rename mengganti public_id aset (Upload API, bertanda tangan). invalidate=true supaya CDN
// berhenti menyajikan alamat lama. Aset tetap di folder Media Library yang sama.
func (c *Cloudinary) Rename(ctx context.Context, from, to string) error {
	p := map[string]string{
		"from_public_id": from,
		"to_public_id":   to,
		"invalidate":     "true",
		"timestamp":      strconv.FormatInt(c.Now().Unix(), 10),
	}
	form := url.Values{}
	for k, v := range p {
		form.Set(k, v)
	}
	form.Set("signature", SignParams(p, c.APISecret))
	form.Set("api_key", c.APIKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/v1_1/%s/image/rename", c.api(), c.CloudName), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return c.do(req)
}

// Exists memeriksa apakah public_id ada (Admin API).
func (c *Cloudinary) Exists(ctx context.Context, publicID string) (bool, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/v1_1/%s/resources/image/upload/%s", c.api(), c.CloudName, publicID), nil)
	req.SetBasicAuth(c.APIKey, c.APISecret)
	err := c.do(req)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (c *Cloudinary) do(req *http.Request) error {
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	switch {
	case res.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case res.StatusCode >= 300:
		return fmt.Errorf("cloudinary HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}
