package renderer

import (
	"strings"
	"testing"
)

func TestSystemdRestartProperty(t *testing.T) {
	cases := []struct {
		policy string
		want   string
	}{
		{"always", "Restart=always"},
		{"no", "Restart=no"},
		{"on-failure", "Restart=on-failure"},
	}
	for _, tc := range cases {
		t.Run(tc.policy, func(t *testing.T) {
			spec := Spec{
				Name: "x", Directory: "/tmp", Command: "true",
				RestartPolicy: tc.policy, MaxRestarts: 1,
			}
			args, err := SystemdRunArgs(spec, "/tmp/fifo")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(strings.Join(args, " "), tc.want) {
				t.Fatalf("missing %q", tc.want)
			}
		})
	}
}

func TestSystemdRunArgs(t *testing.T) {
	spec := Spec{
		Name: "paper", Directory: "/srv/mc", Command: "java -jar paper.jar",
		CPULimit: "1.5", MemLimit: "512M", RestartPolicy: "on-failure", MaxRestarts: 3,
	}
	fifo := "/run/user/1000/octyne/paper.stdin"
	args, err := SystemdRunArgs(spec, fifo)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--unit", "octyne-paper.service",
		"WorkingDirectory=/srv/mc",
		"Restart=on-failure",
		"StartLimitBurst=4",
		"CPUQuota=150%",
		"MemoryMax=512M",
		"exec \"$@\" <>\"$0\"",
		fifo,
		"java",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %q", want, joined)
		}
	}
}