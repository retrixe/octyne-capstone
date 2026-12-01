package renderer

import (
	"runtime"
	"strings"
	"testing"
)

func TestFor(t *testing.T) {
	cases := []struct {
		name    string
		wantErr bool
	}{
		{"integrated", false},
		{"", false},
		{"kvm", true},
	}
	if runtime.GOOS == "linux" {
		cases = append(cases,
			struct{ name string; wantErr bool }{"docker", false},
			struct{ name string; wantErr bool }{"systemd", false},
		)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := For(tc.name)
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestContainerNameAndUnit(t *testing.T) {
	if ContainerName("hub") != "octyne-hub" {
		t.Fatal("unexpected container name")
	}
	if SystemdUnitName("hub") != "octyne-hub.service" {
		t.Fatal("unexpected unit name")
	}
	if !strings.Contains(StdinFIFOPath("hub"), "hub.stdin") {
		t.Fatal("unexpected fifo path")
	}
}

func TestDockerRestartFlag(t *testing.T) {
	cases := []struct {
		policy string
		max    int
		want   string
	}{
		{"always", 3, "always"},
		{"no", 3, "no"},
		{"on-failure", 0, "on-failure"},
		{"on-failure", 5, "on-failure:5"},
		{"", 2, "on-failure:2"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			got := dockerRestartFlag(tc.policy, tc.max)
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}