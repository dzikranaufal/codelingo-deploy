package mailer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResendSendsExpectedRequest(t *testing.T) {
	var gotAuth, gotPath, gotMethod string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath, gotMethod = r.Header.Get("Authorization"), r.URL.Path, r.Method
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"abc"}`))
	}))
	defer srv.Close()

	r := &Resend{APIKey: "re_test", From: "CodeLingo <a@b.c>", BaseURL: srv.URL}
	err := r.Send(context.Background(), Message{To: "u@x.com", Subject: "Halo", HTML: "<p>hi</p>", Text: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/emails" {
		t.Errorf("request = %s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer re_test" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotBody["subject"] != "Halo" || gotBody["from"] != "CodeLingo <a@b.c>" {
		t.Errorf("body = %v", gotBody)
	}
	if to, _ := gotBody["to"].([]any); len(to) != 1 || to[0] != "u@x.com" {
		t.Errorf("to = %v", gotBody["to"])
	}
}

func TestResendReturnsErrorOnNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"domain belum diverifikasi"}`))
	}))
	defer srv.Close()

	r := &Resend{APIKey: "re_test", From: "a@b.c", BaseURL: srv.URL}
	if err := r.Send(context.Background(), Message{To: "u@x.com"}); err == nil {
		t.Fatal("harus error saat Resend membalas 403")
	}
}

func TestResendWithoutKeyIsNotConfigured(t *testing.T) {
	err := (&Resend{}).Send(context.Background(), Message{To: "u@x.com"})
	if !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v", err)
	}
	if !errors.Is(Disabled{}.Send(context.Background(), Message{}), ErrNotConfigured) {
		t.Error("Disabled harus mengembalikan ErrNotConfigured")
	}
}

func TestParseSender(t *testing.T) {
	name, addr := parseSender("CodeLingo <noreply@x.com>")
	if name != "CodeLingo" || addr != "noreply@x.com" {
		t.Errorf("got %q, %q", name, addr)
	}
	name, addr = parseSender("  solo@x.com ")
	if name != "" || addr != "solo@x.com" {
		t.Errorf("alamat saja: got %q, %q", name, addr)
	}
}

func TestBrevoSendsExpectedRequest(t *testing.T) {
	var gotKey, gotPath string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotPath = r.Header.Get("api-key"), r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"messageId":"<1@x>"}`))
	}))
	defer srv.Close()

	b := &Brevo{APIKey: "xkeysib-test", From: "CodeLingo <me@gmail.com>", BaseURL: srv.URL}
	err := b.Send(context.Background(), Message{To: "u@x.com", Subject: "Halo", HTML: "<p>hi</p>", Text: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v3/smtp/email" || gotKey != "xkeysib-test" {
		t.Errorf("path=%q key=%q", gotPath, gotKey)
	}
	sender, _ := gotBody["sender"].(map[string]any)
	if sender["email"] != "me@gmail.com" || sender["name"] != "CodeLingo" {
		t.Errorf("sender = %v", gotBody["sender"])
	}
	to, _ := gotBody["to"].([]any)
	if len(to) != 1 || to[0].(map[string]any)["email"] != "u@x.com" {
		t.Errorf("to = %v", gotBody["to"])
	}
	if gotBody["subject"] != "Halo" || gotBody["htmlContent"] != "<p>hi</p>" {
		t.Errorf("body = %v", gotBody)
	}
}

func TestBrevoErrorsAndMissingKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Key not found"}`))
	}))
	defer srv.Close()

	b := &Brevo{APIKey: "salah", From: "a@b.c", BaseURL: srv.URL}
	if err := b.Send(context.Background(), Message{To: "u@x.com"}); err == nil {
		t.Fatal("harus error saat Brevo membalas 401")
	}
	if err := (&Brevo{}).Send(context.Background(), Message{To: "u@x.com"}); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("tanpa key: err = %v", err)
	}
}
