package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/tailscale/hujson"
)

var defaultConfig = Config{
	Port: 42069,
	UnixSocket: UnixSocketConfig{
		Enabled: true,
	},
	Logging: LoggingConfig{
		Enabled: true,
		Path:    "logs",
	},
	WebUI: WebUIConfig{
		Enabled: true,
		Port:    7877,
	},
	Redis:   RedisConfig{URL: "redis://localhost"},
	Servers: map[string]ServerConfig{},
}

func ReadConfig() (Config, error) {
	config := defaultConfig
	config.Servers = make(map[string]ServerConfig)
	contents, err := os.ReadFile(ConfigJsonPath)
	if err != nil {
		return config, err
	}
	contents, err = hujson.Standardize(contents)
	if err != nil {
		return config, err
	}
	err = json.Unmarshal(contents, &config)
	if err != nil {
		return config, err
	}
	if err := validateConfig(&config); err != nil {
		return config, err
	}
	return config, nil
}

func validateConfig(config *Config) error {
	for name, srv := range config.Servers {
		if srv.Renderer != "" {
			switch srv.Renderer {
			case "integrated", "systemd", "docker":
			default:
				return fmt.Errorf("server %q: unknown renderer %q", name, srv.Renderer)
			}
		}
		renderer := srv.EffectiveRenderer()
		switch renderer {
		case "integrated", "systemd", "docker":
		default:
			return fmt.Errorf("server %q: unknown renderer %q", name, srv.Renderer)
		}
		switch srv.RestartPolicy {
		case "", "on-failure", "always", "no":
		default:
			return fmt.Errorf("server %q: unknown restartPolicy %q", name, srv.RestartPolicy)
		}
		if renderer == "docker" && srv.EffectiveImage() == "" {
			return errors.New("server " + name + ": renderer \"docker\" requires an image")
		}
	}
	return nil
}

// Config is the main config for Octyne.
type Config struct {
	Port       uint16                  `json:"port"`
	UnixSocket UnixSocketConfig        `json:"unixSocket"`
	HTTPS      HTTPSConfig             `json:"https"`
	Redis      RedisConfig             `json:"redis"`
	Logging    LoggingConfig           `json:"logging"`
	WebUI      WebUIConfig             `json:"webUI"`
	Servers    map[string]ServerConfig `json:"servers"`
}

// WebUIConfig contains whether or not the Web UI is enabled.
type WebUIConfig struct {
	Enabled bool   `json:"enabled"`
	Port    uint16 `json:"port"`
}

// RedisConfig contains whether or not Redis is enabled, and if so, how to connect.
type RedisConfig struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
	Role    string `json:"role"`
}

// HTTPSConfig contains whether or not HTTPS is enabled, and if so, path to cert and key.
type HTTPSConfig struct {
	Enabled bool   `json:"enabled"`
	Cert    string `json:"cert"`
	Key     string `json:"key"`
}

// UnixSocketConfig contains whether or not Unix socket is enabled, and if so, path to socket.
type UnixSocketConfig struct {
	Enabled  bool   `json:"enabled"`
	Location string `json:"location"`
	Group    string `json:"group"`
}

// ServerConfig is the config for individual servers.
type ServerConfig struct {
	Enabled       bool   `json:"enabled"`
	Directory     string `json:"directory"`
	Command       string `json:"command"`
	Renderer      string `json:"renderer"`
	Image         string `json:"image"`
	CPULimit      string `json:"cpuLimit"`
	MemLimit      string `json:"memLimit"`
	RestartPolicy string `json:"restartPolicy"`
	MaxRestarts   int    `json:"maxRestarts"`
	Docker        map[string]interface{} `json:"EXPERIMENTAL_docker"`
}

// EffectiveRenderer returns the configured renderer, including legacy docker config.
func (c ServerConfig) EffectiveRenderer() string {
	switch c.Renderer {
	case "docker", "systemd", "integrated":
		return c.Renderer
	case "":
		if c.EffectiveImage() != "" {
			return "docker"
		}
		return "integrated"
	default:
		return c.Renderer
	}
}

// EffectiveImage returns the container image for docker mode.
func (c ServerConfig) EffectiveImage() string {
	if c.Image != "" {
		return c.Image
	}
	if c.Docker != nil {
		if img, ok := c.Docker["image"].(string); ok {
			return img
		}
	}
	return ""
}

// EffectiveRestartPolicy returns the restart policy with defaults applied.
func (c ServerConfig) EffectiveRestartPolicy() string {
	if c.RestartPolicy == "" {
		return "on-failure"
	}
	return c.RestartPolicy
}

// EffectiveMaxRestarts returns max restarts with defaults applied.
func (c ServerConfig) EffectiveMaxRestarts() int {
	if c.MaxRestarts == 0 {
		return 3
	}
	return c.MaxRestarts
}

// UnmarshalJSON unmarshals ServerConfig and sets default values.
func (c *ServerConfig) UnmarshalJSON(data []byte) error {
	type alias ServerConfig // Prevent recursive calls to UnmarshalJSON.
	conf := alias{Enabled: true, RestartPolicy: "on-failure", MaxRestarts: 3}
	err := json.Unmarshal(data, &conf)
	*c = ServerConfig(conf)
	return err
}

// LoggingConfig is the config for action logging.
type LoggingConfig struct {
	Enabled bool            `json:"enabled"`
	Path    string          `json:"path"`
	Actions map[string]bool `json:"actions"`
}

// ShouldLog returns whether or not a particular action should be logged.
func (c *LoggingConfig) ShouldLog(action string) bool {
	if !c.Enabled {
		return false
	} else if c.Actions == nil {
		return true
	}
	value, exists := c.Actions[action]
	return !exists || value
}