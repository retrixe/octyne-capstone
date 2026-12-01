package main

import "testing"

func TestEffectiveRenderer(t *testing.T) {
	cases := []struct {
		name string
		cfg  ServerConfig
		want string
	}{
		{"explicit_integrated", ServerConfig{Renderer: "integrated"}, "integrated"},
		{"explicit_docker", ServerConfig{Renderer: "docker", Image: "alpine"}, "docker"},
		{"explicit_systemd", ServerConfig{Renderer: "systemd"}, "systemd"},
		{"legacy_docker_map", ServerConfig{Renderer: "", Docker: map[string]interface{}{"image": "openjdk:17"}}, "docker"},
		{"image_field", ServerConfig{Image: "nginx"}, "docker"},
		{"integrated_with_image_wins_explicit", ServerConfig{Renderer: "integrated", Image: "nginx"}, "integrated"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.EffectiveRenderer(); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestEffectiveImage(t *testing.T) {
	cases := []struct {
		name string
		cfg  ServerConfig
		want string
	}{
		{"image_field", ServerConfig{Image: "redis:7"}, "redis:7"},
		{"legacy_map", ServerConfig{Docker: map[string]interface{}{"image": "mc"}}, "mc"},
		{"empty", ServerConfig{}, ""},
		{"image_precedence", ServerConfig{Image: "a", Docker: map[string]interface{}{"image": "b"}}, "a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.EffectiveImage(); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestEffectiveRestartPolicy(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", "on-failure"},
		{"always", "always"},
		{"no", "no"},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			cfg := ServerConfig{RestartPolicy: tc.in}
			if got := cfg.EffectiveRestartPolicy(); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestEffectiveMaxRestarts(t *testing.T) {
	cases := []struct {
		in, want int
	}{
		{0, 3},
		{5, 5},
		{1, 1},
	}
	for _, tc := range cases {
		t.Run("", func(t *testing.T) {
			cfg := ServerConfig{MaxRestarts: tc.in}
			if got := cfg.EffectiveMaxRestarts(); got != tc.want {
				t.Fatalf("got %d want %d", got, tc.want)
			}
		})
	}
}

func TestReadConfigAcceptsValidRenderers(t *testing.T) {
	writeConfig(t, `{
		"servers": {
			"a": {"directory": "/tmp", "command": "true", "renderer": "systemd"},
			"b": {"directory": "/tmp", "command": "true", "renderer": "docker", "image": "alpine"}
		}
	}`)
	cfg, err := ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Servers["a"].EffectiveRenderer() != "systemd" {
		t.Fatal("expected systemd server")
	}
	if cfg.Servers["b"].EffectiveImage() != "alpine" {
		t.Fatal("expected docker image")
	}
}

func TestReadConfigLegacyExperimentalDocker(t *testing.T) {
	writeConfig(t, `{
		"servers": {
			"paper": {
				"directory": "/srv/mc",
				"command": "java -jar paper.jar",
				"EXPERIMENTAL_docker": { "image": "openjdk:17" }
			}
		}
	}`)
	cfg, err := ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Servers["paper"].EffectiveRenderer() != "docker" {
		t.Fatal("expected legacy docker renderer")
	}
}

func TestReadConfigRejectsBadRestartPolicy(t *testing.T) {
	writeConfig(t, `{
		"servers": {
			"a": {"directory": "/tmp", "command": "true", "restartPolicy": "sometimes"}
		}
	}`)
	_, err := ReadConfig()
	if err == nil {
		t.Fatal("expected invalid restart policy error")
	}
}