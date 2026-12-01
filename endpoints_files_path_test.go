package main

import "testing"

func TestFilepathHasPrefix(t *testing.T) {
	cases := []struct {
		path, prefix string
		want         bool
	}{
		{"/srv/mc/plugins", "/srv/mc", true},
		{"/srv/mc", "/srv/mc", true},
		{"/srv/mcextra", "/srv/mc", false},
		{"/srv/other", "/srv/mc", false},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			if got := filepathHasPrefix(tc.path, tc.prefix); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}