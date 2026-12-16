package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the server and engine configuration.
type Config struct {
	Mode               string        `yaml:"mode"`
	Listen             string        `yaml:"listen"`
	Port               int           `yaml:"port"`
	DBPath             string        `yaml:"db_path"`
	WebDir             string        `yaml:"web_dir"`
	APIToken           string        `yaml:"api_token"`
	LogLevel           string        `yaml:"log_level"`
	CORSAllowedOrigins []string      `yaml:"cors_allowed_origins"`
	Fetcher            FetcherConfig `yaml:"fetcher"`
	Cache              CacheConfig   `yaml:"cache"`
	JS                 JSConfig      `yaml:"js"`
	Profile            ProfileConfig `yaml:"profile"`
}

// JSConfig configures the Goja JavaScript sandbox.
type JSConfig struct {
	Enabled bool          `yaml:"enabled"`
	Timeout time.Duration `yaml:"timeout"`
}

// ProfileConfig configures profile and ruleset resolution limits.
type ProfileConfig struct {
	MaxRulesets int `yaml:"max_rulesets"`
	MaxRules    int `yaml:"max_rules"`
}

// FetcherConfig configures the upstream HTTP fetcher.
type FetcherConfig struct {
	Timeout         time.Duration `yaml:"timeout"`
	MaxDownloadSize int64         `yaml:"max_download_size"`
	AllowPrivateIP  bool          `yaml:"allow_private_ip"`
	ProxyURL        string        `yaml:"proxy_url"`
	UserAgent       string        `yaml:"user_agent"`
}

// CacheConfig configures in-memory TTL caches.
type CacheConfig struct {
	Enabled    bool          `yaml:"enabled"`
	SubTTL     time.Duration `yaml:"sub_ttl"`
	RulesetTTL time.Duration `yaml:"ruleset_ttl"`
}

// Default returns a Config populated with sensible defaults.
func Default() Config {
	return Config{
		Mode:               "stateless",
		Listen:             "0.0.0.0",
		Port:               25500,
		DBPath:             "./super-sub.db",
		LogLevel:           "info",
		CORSAllowedOrigins: []string{"*"},
		Fetcher: FetcherConfig{
			Timeout:         15 * time.Second,
			MaxDownloadSize: 10 * 1024 * 1024, // 10MB
			AllowPrivateIP:  false,
			UserAgent:       "clash.meta/1.18.0",
		},
		Cache: CacheConfig{
			Enabled:    true,
			SubTTL:     60 * time.Second,
			RulesetTTL: 6 * time.Hour,
		},
		JS: JSConfig{
			Enabled: true,
			Timeout: 2 * time.Second,
		},
		Profile: ProfileConfig{
			MaxRulesets: 64,
			MaxRules:    50000,
		},
	}
}

// Load reads configuration from a YAML file if path is non-empty,
// falling back to Default() values for omitted fields.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config %q: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %q: %w", path, err)
	}
	return cfg, nil
}

// ApplyOverrides applies non-zero CLI flag overrides onto the config.
func (c *Config) ApplyOverrides(mode, listen string, port int, webDir, dbPath string) {
	if mode != "" {
		c.Mode = mode
	}
	if listen != "" {
		c.Listen = listen
	}
	if port > 0 {
		c.Port = port
	}
	if webDir != "" {
		c.WebDir = webDir
	}
	if dbPath != "" {
		c.DBPath = dbPath
	}
}

// Addr returns the listen address in host:port form.
func (c Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Listen, c.Port)
}
