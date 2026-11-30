package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBearerToken(t *testing.T) {
	tests := []struct {
		header string
		want   string
	}{
		{"Bearer abc", "abc"},
		{"Bearer  abc ", "abc"},
		{"Token abc", ""},
		{"", ""},
	}

	for _, tt := range tests {
		if got := bearerToken(tt.header); got != tt.want {
			t.Errorf("bearerToken(%q) = %q, want %q", tt.header, got, tt.want)
		}
	}
}

func TestServer_SetAndClearRefreshCookie(t *testing.T) {
	srv := &Server{
		cfg: Config{RefreshCookieName: "refresh", CookieSecure: false},
	}

	// Установка
	rec := httptest.NewRecorder()
	exp := time.Now().Add(time.Hour)
	srv.setRefreshCookie(rec, "token123", exp)

	res := rec.Result()
	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}
	c := cookies[0]
	if c.Name != "refresh" || c.Value != "token123" || !c.HttpOnly {
		t.Errorf("invalid cookie: %+v", c)
	}

	// Очистка
	rec = httptest.NewRecorder()
	srv.clearRefreshCookie(rec)
	c = rec.Result().Cookies()[0]
	if c.MaxAge != -1 || c.Value != "" {
		t.Errorf("cookie not cleared: %+v", c)
	}
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusCreated, map[string]string{"ok": "yes"})

	if rec.Code != http.StatusCreated {
		t.Errorf("code = %d", rec.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != "yes" {
		t.Errorf("body = %v", body)
	}
}
