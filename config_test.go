package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var configPathMu sync.Mutex

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	configPathMu.Lock()
	t.Cleanup(func() { configPathMu.Unlock() })
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	old := ConfigJsonPath
	ConfigJsonPath = path
	t.Cleanup(func() { ConfigJsonPath = old })
	return path
}

func TestServerConfigDefaults(t *testing.T) {
	var s ServerConfig
	if err := s.UnmarshalJSON([]byte(`{"directory":"/x","command":"echo hi"}`)); err != nil {
		t.Fatal(err)
	}
	if !s.Enabled || s.EffectiveRenderer() != "integrated" || s.RestartPolicy != "on-failure" || s.MaxRestarts != 3 {
		t.Fatalf("unexpected defaults: %+v", s)
	}
}

func TestReadConfigCommentsAndTrailingCommas(t *testing.T) {
	writeConfig(t, `{
		"port": 42069,
		"servers": {},
	}`)
	cfg, err := ReadConfig()
	if err != nil || cfg.Port != 42069 {
		t.Fatalf("ReadConfig: %+v err=%v", cfg, err)
	}
}

func TestReadConfigRejectsUnknownRenderer(t *testing.T) {
	writeConfig(t, `{
		"servers": {
			"a": {"directory": "/tmp", "command": "true", "renderer": "kvm"}
		}
	}`)
	_, err := ReadConfig()
	if err == nil || !strings.Contains(err.Error(), "unknown renderer") {
		t.Fatalf("expected unknown renderer error, got %v", err)
	}
}

func TestReadConfigRejectsDockerWithoutImage(t *testing.T) {
	writeConfig(t, `{
		"servers": {
			"a": {"directory": "/tmp", "command": "true", "renderer": "docker"}
		}
	}`)
	_, err := ReadConfig()
	if err == nil || !strings.Contains(err.Error(), "requires an image") {
		t.Fatalf("expected image error, got %v", err)
	}
}