// Package media: signed upload Cloudinary. API secret hanya ada di server; browser hanya
// menerima signature + timestamp untuk parameter yang sudah ditentukan server.
package media

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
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
		"folder":        "tandang/inv/" + invitationID,
		"timestamp":     ts,
		"upload_preset": c.UploadPreset,
	}
	sig := SignParams(p, c.APISecret)
	p["signature"] = sig
	p["api_key"] = c.APIKey
	return UploadTicket{
		URL:          fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", c.CloudName),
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
	prefix := "tandang/inv/" + invitationID
	for _, u := range []string{
		fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/resources/image/upload?prefix=%s", c.CloudName, url.QueryEscape(prefix)),
		fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/folders/%s", c.CloudName, prefix),
	} {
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
