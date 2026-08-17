package agent

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Gateway     string            `json:"gateway"`
	ClientToken string            `json:"clientToken"`
	Services    map[string]string `json:"services"`
}

func DefaultConfigPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "Neon", "tunnel.json")
}
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err = json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if err = cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
func (c Config) Validate() error {
	if c.Gateway == "" || c.ClientToken == "" || len(c.Services) == 0 {
		return fmt.Errorf("incomplete tunnel configuration")
	}
	if _, err := url.ParseRequestURI(c.Gateway); err != nil {
		return fmt.Errorf("invalid gateway")
	}
	for name, raw := range c.Services {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("invalid service %q", name)
		}
	}
	return nil
}
func saveConfig(path string, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return os.Chmod(path, 0600)
	}
	return nil
}
