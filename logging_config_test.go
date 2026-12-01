package main

import "testing"

func TestLoggingConfigShouldLog(t *testing.T) {
	cases := []struct {
		name   string
		cfg    LoggingConfig
		action string
		want   bool
	}{
		{"disabled", LoggingConfig{Enabled: false}, "any", false},
		{"enabled default", LoggingConfig{Enabled: true}, "login", true},
		{"explicit deny", LoggingConfig{Enabled: true, Actions: map[string]bool{"login": false}}, "login", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.ShouldLog(tc.action); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}