package auth

import (
	"strings"
	"testing"
)

func TestNewTokenIsRandomAndHashed(t *testing.T) {
	a, ha, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	b, hb, _ := newToken()
	if a == b || ha == hb {
		t.Error("token harus acak dan berbeda tiap pemanggilan")
	}
	if len(a) < 40 {
		t.Errorf("token terlalu pendek: %d karakter", len(a))
	}
	if ha != hashToken(a) || len(ha) != 64 {
		t.Errorf("hash harus SHA-256 hex 64 karakter, dapat %q", ha)
	}
	if ha == a || strings.Contains(ha, a) {
		t.Error("hash tidak boleh sama dengan token mentah")
	}
}

func TestValidTokenShape(t *testing.T) {
	if validTokenShape("") || validTokenShape("pendek") || validTokenShape(strings.Repeat("a", 200)) {
		t.Error("token dengan panjang tidak wajar harus ditolak")
	}
	if !validTokenShape(strings.Repeat("a", 43)) {
		t.Error("token 43 karakter harus lolos pemeriksaan bentuk")
	}
}

func TestLinkUsesFrontendURL(t *testing.T) {
	s := &Service{FrontendURL: "https://app.example.com/"}
	got := s.link("/reset-password", "a+b/c")
	want := "https://app.example.com/reset-password?token=a%2Bb%2Fc"
	if got != want {
		t.Errorf("link = %q, mau %q", got, want)
	}
	if got := (&Service{}).link("/x", "t"); !strings.HasPrefix(got, "http://localhost:5173/x?token=") {
		t.Errorf("fallback link = %q", got)
	}
}

func TestMessagesEscapeUsernameAndContainLink(t *testing.T) {
	m := verifyMessage("<script>x</script>", "u@x.com", "https://a.b/v?token=abc")
	if strings.Contains(m.HTML, "<script>") {
		t.Error("username harus di-escape di HTML")
	}
	if !strings.Contains(m.HTML, "https://a.b/v?token=abc") || !strings.Contains(m.Text, "https://a.b/v?token=abc") {
		t.Error("email harus memuat tautan")
	}
	if m.To != "u@x.com" || m.Subject == "" {
		t.Errorf("pesan tidak lengkap: %+v", m)
	}

	r := resetMessage("budi", "b@x.com", "https://a.b/r?token=xyz")
	if !strings.Contains(r.Text, "1 jam") || !strings.Contains(r.HTML, "https://a.b/r?token=xyz") {
		t.Error("email reset harus memuat masa berlaku dan tautan")
	}
}

func TestResetPasswordRejectsBadInputBeforeTouchingDB(t *testing.T) {
	s := &Service{} // DB nil: pemeriksaan input harus terjadi lebih dulu
	if err := s.ResetPassword(strings.Repeat("a", 43), "pendek"); err != ErrWeakPassword {
		t.Errorf("password pendek: err = %v", err)
	}
	if err := s.ResetPassword("x", "passwordpanjang"); err != ErrInvalidToken {
		t.Errorf("token rusak: err = %v", err)
	}
}
