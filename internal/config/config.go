package config

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type EngineConfig struct {
	Name        string                 `yaml:"name"`
	Driver      string                 `yaml:"driver"`
	Category    string                 `yaml:"category"`
	Bang        string                 `yaml:"bang"`
	BaseURL     string                 `yaml:"base_url"`
	QueryParam  string                 `yaml:"query_param"`
	ResultLimit int                    `yaml:"result_limit"`
	Timeout     string                 `yaml:"timeout"`
	Weight      float64                `yaml:"weight"`
	Enabled     bool                   `yaml:"enabled"`
	Disabled    bool                   `yaml:"disabled"`
	APIKeyEnv   string                 `yaml:"api_key_env"`
	Settings    map[string]interface{} `yaml:"settings"`
}

type Config struct {
	Port           string
	SecretKey      string
	QueryTimeout   time.Duration
	TrustedProxies string
	Engines        []EngineConfig
}

type rawConfig struct {
	Port         string         `yaml:"port"`
	SecretKey    string         `yaml:"secret_key"`
	QueryTimeout string         `yaml:"query_timeout"`
	Engines      []EngineConfig `yaml:"engines"`
}

func Default() Config {
	return Config{
		Port:         "8080",
		QueryTimeout: 15 * time.Second,
	}
}

func Load(yamlPath string) (Config, error) {
	cfg := Default()

	if yamlPath != "" {
		data, err := os.ReadFile(yamlPath)
		if err != nil {
			if os.IsNotExist(err) {
				return cfg, fmt.Errorf("config file %s does not exist", yamlPath)
			}
			return cfg, fmt.Errorf("read config %s: %w", yamlPath, err)
		}
		var parsed rawConfig
		if err := yaml.Unmarshal(data, &parsed); err != nil {
			return cfg, fmt.Errorf("parse config %s: %w", yamlPath, err)
		}
		if parsed.Port != "" {
			cfg.Port = parsed.Port
		}
		if parsed.SecretKey != "" {
			cfg.SecretKey = parsed.SecretKey
		}
		if parsed.QueryTimeout != "" {
			d, err := time.ParseDuration(parsed.QueryTimeout)
			if err != nil {
				return cfg, fmt.Errorf("query_timeout %q is not a duration: %w", parsed.QueryTimeout, err)
			}
			cfg.QueryTimeout = d
		}
		cfg.Engines = parsed.Engines
	}

	if v := os.Getenv("SEARUP_PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("SEARUP_SECRET_KEY"); v != "" {
		cfg.SecretKey = v
	}
	if v := os.Getenv("SEARUP_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, fmt.Errorf("SEARUP_TIMEOUT %q is not a duration: %w", v, err)
		}
		cfg.QueryTimeout = d
	}
	if v := os.Getenv("SEARUP_TRUSTED_PROXIES"); v != "" {
		cfg.TrustedProxies = v
	}

	if strings.TrimSpace(cfg.Port) == "" {
		return cfg, fmt.Errorf("port must not be empty")
	}
	if cfg.QueryTimeout <= 0 {
		return cfg, fmt.Errorf("query timeout must be positive, got %s", cfg.QueryTimeout)
	}
	if len(cfg.Engines) == 0 {
		return cfg, fmt.Errorf("at least one engine must be configured")
	}

	seen := make(map[string]struct{}, len(cfg.Engines))
	for i := range cfg.Engines {
		engine := &cfg.Engines[i]
		engine.Name = strings.TrimSpace(engine.Name)
		engine.BaseURL = strings.TrimSpace(engine.BaseURL)
		engine.QueryParam = strings.TrimSpace(engine.QueryParam)
		engine.Category = strings.TrimSpace(engine.Category)
		engine.Bang = strings.TrimSpace(engine.Bang)
		if engine.Name == "" {
			return cfg, fmt.Errorf("engine at index %d requires a name", i)
		}
		if _, dup := seen[engine.Name]; dup {
			return cfg, fmt.Errorf("duplicate engine name %q", engine.Name)
		}
		seen[engine.Name] = struct{}{}
		if engine.QueryParam == "" {
			engine.QueryParam = "q"
		}
		if engine.ResultLimit <= 0 {
			engine.ResultLimit = 10
		}
		if engine.Timeout == "" {
			engine.Timeout = "5s"
		}
		if engine.Weight <= 0 {
			engine.Weight = 1.0
		}
		if engine.Disabled {
			engine.Enabled = false
		}
		if engine.Enabled {
			if _, err := time.ParseDuration(engine.Timeout); err != nil {
				return cfg, fmt.Errorf("engine %q timeout %q is not a duration: %w", engine.Name, engine.Timeout, err)
			}
		}
	}

	sort.SliceStable(cfg.Engines, func(i, j int) bool {
		return cfg.Engines[i].Name < cfg.Engines[j].Name
	})

	return cfg, nil
}

func (c Config) EnabledEngines() []EngineConfig {
	enabled := make([]EngineConfig, 0, len(c.Engines))
	for _, engine := range c.Engines {
		if engine.Enabled {
			enabled = append(enabled, engine)
		}
	}
	return enabled
}

func (c Config) EnginesByCategory(category string) []EngineConfig {
	if category == "" {
		return c.EnabledEngines()
	}
	enabled := make([]EngineConfig, 0, len(c.Engines))
	for _, engine := range c.Engines {
		if engine.Enabled && engine.Category == category {
			enabled = append(enabled, engine)
		}
	}
	return enabled
}

func (c Config) Lookup(name string) (EngineConfig, bool) {
	for _, engine := range c.Engines {
		if engine.Name == name {
			return engine, true
		}
	}
	return EngineConfig{}, false
}

func (c Config) LookupByBang(bang string) (EngineConfig, bool) {
	for _, engine := range c.Engines {
		if engine.Bang == bang {
			return engine, true
		}
	}
	return EngineConfig{}, false
}

func (c Config) Categories() []string {
	seen := make(map[string]struct{})
	for _, engine := range c.Engines {
		if engine.Enabled && engine.Category != "" {
			seen[engine.Category] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for cat := range seen {
		out = append(out, cat)
	}
	sort.Strings(out)
	return out
}
