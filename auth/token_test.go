package auth

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
)

func TestIsValidTokenShape(t *testing.T) {
	cases := []struct {
		name  string
		token string
		ok    bool
	}{
		{"empty", "", false},
		{"short", "abc", false},
		{"valid_length", mustToken(t), true},
		{"bad_base64", strings.Repeat("!", 128), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if isValidToken(tc.token) != tc.ok {
				t.Fatalf("token validity mismatch for %q", tc.name)
			}
		})
	}
}

func TestGetTokenFromRequest(t *testing.T) {
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "header-token")
	if GetTokenFromRequest(req) != "header-token" {
		t.Fatal("expected header token")
	}
	req.Header.Del("Authorization")
	req.AddCookie(&http.Cookie{Name: "X-Authentication", Value: "cookie-token"})
	if GetTokenFromRequest(req) != "cookie-token" {
		t.Fatal("expected cookie token")
	}
}

func mustToken(t *testing.T) string {
	t.Helper()
	b := make([]byte, 96)
	for i := range b {
		b[i] = 'A'
	}
	return base64.StdEncoding.EncodeToString(b)
}