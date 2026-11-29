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
