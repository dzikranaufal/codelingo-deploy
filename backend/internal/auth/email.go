package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"html"
	"log"
	"net/url"
	"strings"
	"time"

	"codelingo/backend/internal/mailer"
	"codelingo/backend/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrEmailNotVerified = errors.New("email belum diverifikasi")
	ErrInvalidToken     = errors.New("tautan tidak valid atau sudah kedaluwarsa")
	ErrWeakPassword     = errors.New("password harus 8 sampai 72 karakter")
)

const (
	purposeVerify = "verify"
	purposeReset  = "reset"

	verifyTTL = 24 * time.Hour
	resetTTL  = time.Hour

	// Jeda minimum antar email sejenis ke satu akun (mencegah spam lewat tombol kirim ulang).
	emailCooldown = 60 * time.Second
)

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// newToken membuat token acak 256-bit. Token mentah hanya dikirim lewat email;
// database hanya menyimpan hash-nya.
func newToken() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, hashToken(raw), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func validTokenShape(raw string) bool { return len(raw) >= 20 && len(raw) <= 128 }

func (s *Service) link(path, token string) string {
	base := strings.TrimRight(s.FrontendURL, "/")
	if base == "" {
		base = "http://localhost:5173"
	}
	return base + path + "?token=" + url.QueryEscape(token)
}

// issueEmailToken membuat token baru dan menghanguskan token lama yang belum dipakai
// untuk tujuan yang sama, sehingga hanya tautan email terbaru yang berlaku.
func (s *Service) issueEmailToken(userID uint, purpose string, ttl time.Duration) (string, error) {
	raw, hash, err := newToken()
	if err != nil {
		return "", err
	}
	now := s.now()
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.EmailToken{}).
			Where("user_id = ? AND purpose = ? AND used_at IS NULL", userID, purpose).
			Update("used_at", now).Error; err != nil {
			return err
		}
		return tx.Create(&models.EmailToken{
			UserID: userID, Purpose: purpose, TokenHash: hash,
			ExpiresAt: now.Add(ttl), CreatedAt: now,
		}).Error
	})
	if err != nil {
		return "", err
	}
	return raw, nil
}

// consumeEmailToken menandai token terpakai secara atomik. Satu UPDATE bersyarat
// (belum dipakai, belum kedaluwarsa, tujuan cocok) menjamin token hanya bisa dipakai sekali,
// walau ada dua request bersamaan. Mengembalikan user_id pemilik token.
func consumeEmailToken(tx *gorm.DB, raw, purpose string, now time.Time) (uint, error) {
	if !validTokenShape(raw) {
		return 0, ErrInvalidToken
	}
	hash := hashToken(raw)

	res := tx.Model(&models.EmailToken{}).
		Where("token_hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?", hash, purpose, now).
		Update("used_at", now)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected != 1 {
		return 0, ErrInvalidToken
	}

	var t models.EmailToken
	if err := tx.Where("token_hash = ?", hash).Take(&t).Error; err != nil {
		return 0, err
	}
	return t.UserID, nil
}

func (s *Service) recentlySent(userID uint, purpose string) (bool, error) {
	var n int64
	err := s.DB.Model(&models.EmailToken{}).
		Where("user_id = ? AND purpose = ? AND created_at > ?", userID, purpose, s.now().Add(-emailCooldown)).
		Count(&n).Error
	return n > 0, err
}

func (s *Service) deliver(m mailer.Message) error {
	if s.Mailer == nil {
		return mailer.ErrNotConfigured
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.Mailer.Send(ctx, m)
}

// sendVerificationEmail membuat token verifikasi baru dan mengirimkannya.
func (s *Service) sendVerificationEmail(u models.User) error {
	raw, err := s.issueEmailToken(u.ID, purposeVerify, verifyTTL)
	if err != nil {
		return err
	}
	return s.deliver(verifyMessage(u.Username, u.Email, s.link("/verifikasi-email", raw)))
}

// VerifyEmail memverifikasi email dari token di tautan. Token hanya berlaku sekali.
func (s *Service) VerifyEmail(token string) error {
	now := s.now()
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		userID, err := consumeEmailToken(tx, token, purposeVerify, now)
		if err != nil {
			return err
		}
		return tx.Model(&models.User{}).
			Where("id = ? AND email_verified_at IS NULL", userID).
			UpdateColumn("email_verified_at", now).Error
	})
	if err != nil {
		if errors.Is(err, ErrInvalidToken) {
			return err
		}
		log.Printf("auth: verifikasi email gagal: %v", err)
		return ErrInternal
	}
	return nil
}

func (s *Service) userByEmail(email string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 100 {
		return nil, nil
	}
	var u models.User
	err := s.DB.Where("email = ?", email).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ResendVerification mengirim ulang email verifikasi. Hasilnya sama (nil) baik email
// terdaftar atau tidak, sudah terverifikasi atau belum, agar tidak membocorkan data akun.
func (s *Service) ResendVerification(email string) error {
	u, err := s.userByEmail(email)
	if err != nil {
		log.Printf("auth: cari user untuk kirim ulang: %v", err)
		return ErrInternal
	}
	if u == nil || u.Role != models.RoleUser || u.EmailVerifiedAt != nil {
		return nil
	}
	if recent, err := s.recentlySent(u.ID, purposeVerify); err != nil {
		log.Printf("auth: cek jeda kirim ulang: %v", err)
		return ErrInternal
	} else if recent {
		return nil
	}
	if err := s.sendVerificationEmail(*u); err != nil {
		log.Printf("auth: kirim ulang verifikasi gagal: %v", err)
	}
	return nil
}

// ForgotPassword mengirim tautan reset hanya jika email terdaftar DAN sudah terverifikasi.
// Hasilnya selalu nil agar tidak membocorkan apakah email terdaftar.
func (s *Service) ForgotPassword(email string) error {
	u, err := s.userByEmail(email)
	if err != nil {
		log.Printf("auth: cari user untuk reset: %v", err)
		return ErrInternal
	}
	if u == nil || u.Role != models.RoleUser || u.EmailVerifiedAt == nil {
		return nil
	}
	if recent, err := s.recentlySent(u.ID, purposeReset); err != nil {
		log.Printf("auth: cek jeda reset: %v", err)
		return ErrInternal
	} else if recent {
		return nil
	}

	raw, err := s.issueEmailToken(u.ID, purposeReset, resetTTL)
	if err != nil {
		log.Printf("auth: buat token reset: %v", err)
		return ErrInternal
	}
	if err := s.deliver(resetMessage(u.Username, u.Email, s.link("/reset-password", raw))); err != nil {
		log.Printf("auth: kirim email reset gagal: %v", err)
	}
	return nil
}

// ResetPassword mengganti password memakai token reset (sekali pakai, berlaku 1 jam).
// Email tidak perlu diverifikasi ulang. Semua token reset lain yang masih aktif ikut dihanguskan.
func (s *Service) ResetPassword(token, password string) error {
	if len(password) < 8 || len(password) > 72 {
		return ErrWeakPassword
	}
	if !validTokenShape(token) {
		return ErrInvalidToken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return ErrInternal
	}

	now := s.now()
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		userID, err := consumeEmailToken(tx, token, purposeReset, now)
		if err != nil {
			return err
		}
		if err := tx.Model(&models.User{}).Where("id = ?", userID).
			UpdateColumn("password", string(hash)).Error; err != nil {
			return err
		}
		return tx.Model(&models.EmailToken{}).
			Where("user_id = ? AND purpose = ? AND used_at IS NULL", userID, purposeReset).
			Update("used_at", now).Error
	})
	if err != nil {
		if errors.Is(err, ErrInvalidToken) {
			return err
		}
		log.Printf("auth: reset password gagal: %v", err)
		return ErrInternal
	}
	return nil
}

// ---------- isi email ----------

func verifyMessage(username, to, link string) mailer.Message {
	name := html.EscapeString(username)
	l := html.EscapeString(link)
	return mailer.Message{
		To:      to,
		Subject: "Verifikasi email CodeLingo kamu",
		HTML: `<div style="font-family:Arial,sans-serif;max-width:480px;margin:auto;color:#3c3c3c">` +
			`<h2 style="color:#58cc02">Halo, ` + name + `!</h2>` +
			`<p>Terima kasih sudah mendaftar di CodeLingo. Klik tombol di bawah untuk memverifikasi email kamu.</p>` +
			`<p><a href="` + l + `" style="display:inline-block;background:#58cc02;color:#fff;padding:12px 24px;border-radius:12px;text-decoration:none;font-weight:bold">VERIFIKASI EMAIL</a></p>` +
			`<p style="font-size:13px;color:#777">Tautan berlaku 24 jam dan hanya bisa dipakai sekali. Jika tombol tidak berfungsi, salin alamat ini ke browser:<br>` + l + `</p>` +
			`<p style="font-size:13px;color:#777">Jika kamu tidak mendaftar, abaikan email ini.</p></div>`,
		Text: "Halo, " + username + "!\n\nVerifikasi email CodeLingo kamu dengan membuka tautan berikut (berlaku 24 jam, sekali pakai):\n" +
			link + "\n\nJika kamu tidak mendaftar, abaikan email ini.",
	}
}

func resetMessage(username, to, link string) mailer.Message {
	name := html.EscapeString(username)
	l := html.EscapeString(link)
	return mailer.Message{
		To:      to,
		Subject: "Reset password CodeLingo",
		HTML: `<div style="font-family:Arial,sans-serif;max-width:480px;margin:auto;color:#3c3c3c">` +
			`<h2 style="color:#1cb0f6">Reset password</h2>` +
			`<p>Halo ` + name + `, kami menerima permintaan untuk mengatur ulang password akunmu.</p>` +
			`<p><a href="` + l + `" style="display:inline-block;background:#1cb0f6;color:#fff;padding:12px 24px;border-radius:12px;text-decoration:none;font-weight:bold">BUAT PASSWORD BARU</a></p>` +
			`<p style="font-size:13px;color:#777">Tautan berlaku 1 jam dan hanya bisa dipakai sekali. Jika tombol tidak berfungsi, salin alamat ini ke browser:<br>` + l + `</p>` +
			`<p style="font-size:13px;color:#777">Jika kamu tidak meminta ini, abaikan email ini; passwordmu tidak berubah.</p></div>`,
		Text: "Halo " + username + ",\n\nBuat password baru dengan membuka tautan berikut (berlaku 1 jam, sekali pakai):\n" +
			link + "\n\nJika kamu tidak meminta ini, abaikan email ini; passwordmu tidak berubah.",
	}
}
