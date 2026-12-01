package auth

import "testing"

func TestValidateUsername(t *testing.T) {
	cases := []struct {
		user string
		ok   bool
	}{
		{"admin", true},
		{"user_1", true},
		{"user@host", true},
		{"@local", false},
		{"bad name", false},
		{"", false},
	}
	for _, tc := range cases {
		t.Run(tc.user, func(t *testing.T) {
			msg := ValidateUsername(tc.user)
			if tc.ok && msg != "" {
				t.Fatalf("expected valid, got %q", msg)
			}
			if !tc.ok && msg == "" {
				t.Fatal("expected invalid username message")
			}
		})
	}
}