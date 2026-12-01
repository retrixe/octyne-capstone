package renderer

import (
	"strings"
	"testing"
)

func TestDockerRunArgs(t *testing.T) {
	spec := Spec{
		Name: "paper", Directory: "/srv/mc", Command: "java -jar paper.jar",
		Image: "openjdk:17", CPULimit: "1.5", MemLimit: "512M",
		RestartPolicy: "on-failure", MaxRestarts: 3,
	}
	args, err := DockerRunArgs(spec, true)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--detach", "--replace", "octyne-paper", "--network", "host",
		"/srv/mc:/data:Z", "--cpus", "1.5", "--memory", "512M",
		"--restart", "on-failure:3", "openjdk:17", "java",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %q", want, joined)
		}
	}
}

func TestDockerRunArgsRestartVariants(t *testing.T) {
	cases := []struct {
		name   string
		policy string
		max    int
		want   string
	}{
		{"always", "always", 3, "--restart always"},
		{"no", "no", 1, "--restart no"},
		{"failure", "on-failure", 2, "--restart on-failure:2"},
	}
	spec := Spec{Name: "x", Directory: "/tmp", Command: "sleep", Image: "alpine"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec.RestartPolicy = tc.policy
			spec.MaxRestarts = tc.max
			args, err := DockerRunArgs(spec, false)
			if err != nil {
				t.Fatal(err)
			}
			joined := strings.Join(args, " ")
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("missing %q in %q", tc.want, joined)
			}
		})
	}
}

func TestDockerAttachArgs(t *testing.T) {
	args := DockerAttachArgs("hub")
	got := strings.Join(args, " ")
	if got != "attach --sig-proxy=false --detach-keys= octyne-hub" {
		t.Fatalf("unexpected attach args: %q", got)
	}
}