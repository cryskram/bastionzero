package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"time"

	"go.yaml.in/yaml/v3"
)

type Monitor struct {
	ID       string `yaml:"id" json:"id"`
	Name     string `yaml:"name" json:"name"`
	URL      string `yaml:"url" json:"url"`
	Enabled  bool   `yaml:"enabled" json:"enabled"`
	Interval string `yaml:"interval" json:"interval"`
	Timeout  string `yaml:"timeout" json:"timeout"`
}

type Config struct {
	Monitors []Monitor `yaml:"monitors"`
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}$`)

func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open monitor config: %w", err)
	}
	defer f.Close()

	var cfg Config
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true) // typos in YAML keys fail loudly instead of being ignored
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode monitor config: %w", err)
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if len(c.Monitors) == 0 {
		return errors.New("at least one monitor must be configured")
	}
	seen := make(map[string]struct{}, len(c.Monitors))
	for i, m := range c.Monitors {
		where := fmt.Sprintf("monitors[%d]", i)
		if !validID.MatchString(m.ID) {
			return fmt.Errorf("%s: id must be 2-63 lowercase letters, digits or hyphens", where)
		}
		if _, dup := seen[m.ID]; dup {
			return fmt.Errorf("%s: duplicate monitor id %q", where, m.ID)
		}
		seen[m.ID] = struct{}{}
		if m.Name == "" {
			return fmt.Errorf("%s: name is required", where)
		}
		u, err := url.ParseRequestURI(m.URL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
			return fmt.Errorf("%s: url must be absolute http(s) without credentials", where)
		}
		interval, err := time.ParseDuration(m.Interval)
		if err != nil || interval < 10*time.Second {
			return fmt.Errorf("%s: interval must be at least 10s", where)
		}
		timeout, err := time.ParseDuration(m.Timeout)
		if err != nil || timeout <= 0 || timeout > 30*time.Second || timeout >= interval {
			return fmt.Errorf("%s: timeout must be >0, <=30s and shorter than interval", where)
		}
	}
	return nil
}
