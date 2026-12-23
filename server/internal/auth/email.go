package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Mailer mengirim email teks.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// LogMailer (dev): email tidak dikirim, isinya dicetak ke log server.
type LogMailer struct{ Log *slog.Logger }

func (l LogMailer) Send(_ context.Context, to, subject, body string) error {
	l.Log.Warn("SMTP kosong: email tidak dikirim (dev)", "to", to, "subject", subject, "isi", body)
	return nil
}

// SMTPMailer: Gmail (smtp.gmail.com:587 + App Password) atau SMTP lain dengan STARTTLS wajib.
type SMTPMailer struct {
	Host, User, Pass, From string
	Port                   int
}

func (m SMTPMailer) Send(ctx context.Context, to, subject, body string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("header email tidak valid")
	}
	d := net.Dialer{Timeout: 10 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(m.Host, strconv.Itoa(m.Port)))
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	var c *smtp.Client
	if m.Port == 465 { // SMTPS
		tc := tls.Client(conn, &tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12})
		if c, err = smtp.NewClient(tc, m.Host); err != nil {
			return err
		}
	} else {
		if c, err = smtp.NewClient(conn, m.Host); err != nil {
			return err
		}
		if err = c.StartTLS(&tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("STARTTLS: %w", err)
		}
	}
	defer c.Close()
	if err = c.Auth(smtp.PlainAuth("", m.User, m.Pass, m.Host)); err != nil {
		return fmt.Errorf("login SMTP gagal (cek SMTP_USER & App Password): %w", err)
	}
	from := m.From
	if from == "" {
		from = m.User
	}
	if err = c.Mail(m.User); err != nil {
		return err
	}
	if err = c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	msg := "From: " + mime.QEncoding.Encode("utf-8", "Lirasa") + " <" + addrOnly(from) + ">\r\n" +
		"To: " + to + "\r\nSubject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n" +
		"Date: " + time.Now().Format(time.RFC1123Z) + "\r\n\r\n" + strings.ReplaceAll(body, "\n", "\r\n")
	if _, err = w.Write([]byte(msg)); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func addrOnly(s string) string {
	if i, j := strings.Index(s, "<"), strings.Index(s, ">"); i >= 0 && j > i {
		return s[i+1 : j]
	}
	return s
}

// EmailCode: kode 6 digit sekali pakai (verifikasi email / reset kata sandi).
// Disimpan sebagai HMAC (bukan kode asli), berlaku 15 menit, maksimal 5 percobaan.
type EmailCode struct {
	KV     KV
	Mailer Mailer
	Secret []byte
}

const codeTTL = 15 * time.Minute

func (e *EmailCode) key(purpose, email string) string { return "ecode:" + purpose + ":" + email }

func (e *EmailCode) hash(purpose, email, code string) string {
	m := hmac.New(sha256.New, e.Secret)
	m.Write([]byte(purpose + "|" + email + "|" + code))
	return hex.EncodeToString(m.Sum(nil))
}

// Send membuat kode baru (menimpa yang lama) lalu mengirimnya.
func (e *EmailCode) Send(ctx context.Context, purpose, email string) error {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	if err := e.KV.Set(e.key(purpose, email), "0:"+e.hash(purpose, email, code), codeTTL); err != nil {
		return err
	}
	subject, why := "Kode verifikasi Lirasa", "memverifikasi email Anda"
	switch purpose {
	case "reset":
		subject, why = "Kode reset kata sandi Lirasa", "mengganti kata sandi akun Anda"
	case "login":
		subject, why = "Kode masuk Lirasa", "masuk sebagai Super Admin. Kata sandi Anda baru saja dimasukkan dengan benar; bila itu bukan Anda, segera ganti kata sandi"
	}
	body := fmt.Sprintf("Kode Anda: %s\n\nMasukkan kode ini untuk %s. Berlaku 15 menit.\nJangan berikan kode ini kepada siapa pun, termasuk yang mengaku dari Lirasa.\n\nBila Anda tidak meminta kode ini, abaikan email ini.\n\n— Lirasa", code, why)
	return e.Mailer.Send(ctx, email, subject, body)
}

// Check memvalidasi kode; kode terhapus setelah benar atau setelah 5x salah.
func (e *EmailCode) Check(purpose, email, code string) error {
	k := e.key(purpose, email)
	v, err := e.KV.Get(k)
	if err != nil || v == "" {
		return ErrInvalidCode
	}
	tries, h, _ := strings.Cut(v, ":")
	n, _ := strconv.Atoi(tries)
	code = strings.TrimSpace(code)
	if hmac.Equal([]byte(h), []byte(e.hash(purpose, email, code))) {
		_ = e.KV.Del(k)
		return nil
	}
	if n+1 >= 5 {
		_ = e.KV.Del(k)
	} else {
		_ = e.KV.Set(k, strconv.Itoa(n+1)+":"+h, codeTTL)
	}
	return ErrInvalidCode
}
