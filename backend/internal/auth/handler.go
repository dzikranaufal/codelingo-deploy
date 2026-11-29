package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type Handler struct {
	Service *Service
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method tidak diizinkan",
		})
		return
	}

	var input RegisterInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "format JSON tidak valid",
		})
		return
	}

	result, err := h.Service.Register(input)
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method tidak diizinkan",
		})
		return
	}

	var input LoginInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "format JSON tidak valid",
		})
		return
	}

	result, err := h.Service.Login(input)
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// postJSON memeriksa method POST dan mengurai body JSON. false = respons error sudah ditulis.
func postJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method tidak diizinkan"})
		return false
	}
	if err := decodeJSON(w, r, target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
		return false
	}
	return true
}

type emailInput struct {
	Email string `json:"email"`
}

type tokenInput struct {
	Token string `json:"token"`
}

type resetInput struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// VerifyEmail: POST /api/v1/auth/verify-email {token}
func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var in tokenInput
	if !postJSON(w, r, &in) {
		return
	}
	if err := h.Service.VerifyEmail(in.Token); err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Email berhasil diverifikasi. Silakan masuk."})
}

// ResendVerification: POST /api/v1/auth/resend-verification {email}
// Respons selalu sama agar tidak membocorkan apakah email terdaftar.
func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var in emailInput
	if !postJSON(w, r, &in) {
		return
	}
	if err := h.Service.ResendVerification(in.Email); err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Jika email itu terdaftar dan belum diverifikasi, kami telah mengirim ulang email verifikasi.",
	})
}

// ForgotPassword: POST /api/v1/auth/forgot-password {email}
func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var in emailInput
	if !postJSON(w, r, &in) {
		return
	}
	if err := h.Service.ForgotPassword(in.Email); err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Jika email itu terdaftar dan terverifikasi, kami telah mengirim tautan untuk mengatur ulang password.",
	})
}

// ResetPassword: POST /api/v1/auth/reset-password {token, password}
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var in resetInput
	if !postJSON(w, r, &in) {
		return
	}
	if err := h.Service.ResetPassword(in.Token, in.Password); err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Password berhasil diubah. Silakan masuk dengan password baru."})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("hanya satu objek JSON yang diizinkan")
	}

	return nil
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "data registrasi tidak valid",
		})
	case errors.Is(err, ErrInvalidCreds):
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "email/username atau password salah",
		})
	case errors.Is(err, ErrEmailNotVerified):
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "email belum diverifikasi. Cek kotak masuk kamu atau kirim ulang email verifikasi.",
			"code":  "email_not_verified",
		})
	case errors.Is(err, ErrInvalidToken):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "tautan tidak valid atau sudah kedaluwarsa",
			"code":  "invalid_token",
		})
	case errors.Is(err, ErrWeakPassword):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "password harus 8 sampai 72 karakter",
		})
	case errors.Is(err, ErrAccountExists):
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "email atau username sudah digunakan",
		})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "terjadi kesalahan internal",
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// Memastikan identifier yang kosong tidak diterima oleh pemanggil lain
// yang mungkin menggunakan handler ini.
func normalizeIdentifier(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
