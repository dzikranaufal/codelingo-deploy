// Package mailer mengirim email lewat Resend (https://resend.com).
// Kunci API dibaca dari environment variable di backend; tidak ada hubungannya dengan frontend.
package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

// ErrNotConfigured = RESEND_API_KEY belum diisi.
var ErrNotConfigured = errors.New("mailer: RESEND_API_KEY belum diatur")

type Message struct {
	To      string
	Subject string
	HTML    string
	Text    string
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

const defaultBaseURL = "https://api.resend.com"

// Resend memanggil POST /emails pada API Resend.
type Resend struct {
	APIKey  string
	From    string
	BaseURL string       // kosong = https://api.resend.com (diubah saat testing)
	Client  *http.Client // nil = klien dengan timeout 10 detik
}

func (r *Resend) Send(ctx context.Context, m Message) error {
	if r.APIKey == "" {
		return ErrNotConfigured
	}
	base := r.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	client := r.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	body, err := json.Marshal(map[string]any{
		"from":    r.From,
		"to":      []string{m.To},
		"subject": m.Subject,
		"html":    m.HTML,
		"text":    m.Text,
	})
	if err != nil {
		return fmt.Errorf("mailer: encode: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/emails", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("mailer: request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+r.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "codelingo-backend")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("mailer: kirim: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("mailer: Resend membalas %d: %s", resp.StatusCode, bytes.TrimSpace(detail))
	}
	return nil
}

// Brevo (https://www.brevo.com) mengirim lewat POST /v3/smtp/email. Paket gratisnya
// tidak mewajibkan domain sendiri: cukup verifikasi satu alamat pengirim ("Sender") di
// dashboard Brevo, lalu pakai alamat itu sebagai EMAIL_FROM.
type Brevo struct {
	APIKey  string
	From    string       // "Nama <alamat@email.com>" atau hanya alamat
	BaseURL string       // kosong = https://api.brevo.com (diubah saat testing)
	Client  *http.Client // nil = klien dengan timeout 10 detik
}

const defaultBrevoURL = "https://api.brevo.com"

// parseSender memecah "Nama <alamat>" menjadi nama dan alamat.
func parseSender(from string) (name, address string) {
	a, err := mail.ParseAddress(strings.TrimSpace(from))
	if err != nil {
		return "", strings.TrimSpace(from)
	}
	return a.Name, a.Address
}

func (b *Brevo) Send(ctx context.Context, m Message) error {
	if b.APIKey == "" {
		return ErrNotConfigured
	}
	base := b.BaseURL
	if base == "" {
		base = defaultBrevoURL
	}
	client := b.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	name, address := parseSender(b.From)
	sender := map[string]string{"email": address}
	if name != "" {
		sender["name"] = name
	}
	body, err := json.Marshal(map[string]any{
		"sender":      sender,
		"to":          []map[string]string{{"email": m.To}},
		"subject":     m.Subject,
		"htmlContent": m.HTML,
		"textContent": m.Text,
	})
	if err != nil {
		return fmt.Errorf("mailer: encode: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v3/smtp/email", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("mailer: request: %w", err)
	}
	req.Header.Set("api-key", b.APIKey)
	req.Header.Set("accept", "application/json")
	req.Header.Set("content-type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("mailer: kirim: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("mailer: Brevo membalas %d: %s", resp.StatusCode, bytes.TrimSpace(detail))
	}
	return nil
}

// LogSender hanya untuk pengembangan lokal (EMAIL_DEV_LOG=true): mencetak email ke log.
type LogSender struct{}

func (LogSender) Send(_ context.Context, m Message) error {
	log.Printf("[EMAIL DEV] kepada=%s subjek=%q\n%s", m.To, m.Subject, m.Text)
	return nil
}

// Disabled dipakai bila Resend belum dikonfigurasi: setiap pengiriman gagal dengan ErrNotConfigured.
type Disabled struct{}

func (Disabled) Send(context.Context, Message) error { return ErrNotConfigured }
