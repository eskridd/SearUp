package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err == nil {
		t.Fatalf("expected error for missing config, got %+v", cfg)
	}
}

func TestLoadAppliesYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "engines.yaml")
	content := `
port: "9099"
query_timeout: "7s"
engines:
  - name: "duckduckgo"
    driver: "html_css"
    category: "general"
    bang: '!ddg'
    base_url: "https://html.duckduckgo.com/html/"
    timeout: "3s"
    enabled: true
    settings:
      search_url: "https://html.duckduckgo.com/html/?q={query}"
  - name: "disabled-engine"
    driver: "html_css"
    category: "general"
    base_url: "https://example.com"
    enabled: false
    disabled: true
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != "9099" {
		t.Errorf("port = %q", cfg.Port)
	}
	if cfg.QueryTimeout != 7*time.Second {
		t.Errorf("query timeout = %s", cfg.QueryTimeout)
	}
	if len(cfg.Engines) != 2 {
		t.Fatalf("expected 2 engines, got %d", len(cfg.Engines))
	}
	if len(cfg.EnabledEngines()) != 1 {
		t.Fatalf("expected 1 enabled engine, got %d", len(cfg.EnabledEngines()))
	}
	ec, ok := cfg.Lookup("duckduckgo")
	if !ok {
		t.Fatal("expected duckduckgo engine")
	}
	if ec.Driver != "html_css" {
		t.Errorf("driver = %q", ec.Driver)
	}
	if ec.Category != "general" {
		t.Errorf("category = %q", ec.Category)
	}
	if ec.Bang != "!ddg" {
		t.Errorf("bang = %q", ec.Bang)
	}
	if len(ec.Settings) == 0 {
		t.Fatal("expected settings map")
	}
	searchURL, _ := ec.Settings["search_url"].(string)
	if searchURL != "https://html.duckduckgo.com/html/?q={query}" {
		t.Errorf("search_url = %q", searchURL)
	}
}

func TestDisabledTakesPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "disabled.yaml")
	content := `
engines:
  - name: "test-engine"
    base_url: "https://example.com"
    enabled: true
    disabled: true
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.EnabledEngines()) != 0 {
		t.Fatalf("expected 0 enabled engines when disabled=true, got %d", len(cfg.EnabledEngines()))
	}
}

func TestLookupByBang(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bang.yaml")
	content := `
engines:
  - name: "wikipedia"
    driver: "mediawiki"
    bang: '!w'
    base_url: "https://en.wikipedia.org/"
    enabled: true
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	ec, ok := cfg.LookupByBang("!w")
	if !ok {
		t.Fatal("expected to find engine by bang !w")
	}
	if ec.Name != "wikipedia" {
		t.Errorf("name = %q", ec.Name)
	}
	if _, ok := cfg.LookupByBang("!nope"); ok {
		t.Fatal("expected no engine for unknown bang")
	}
}

func TestCategories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cats.yaml")
	content := `
engines:
  - name: "wikipedia"
    driver: "mediawiki"
    category: "general"
    base_url: "https://en.wikipedia.org/"
    enabled: true
  - name: "wiktionary"
    driver: "mediawiki"
    category: "dictionaries"
    base_url: "https://en.wiktionary.org/"
    enabled: true
  - name: "arxiv"
    driver: "rss_atom"
    category: "science"
    base_url: "https://export.arxiv.org/api/"
    enabled: false
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cats := cfg.Categories()
	if len(cats) != 2 {
		t.Fatalf("expected 2 categories, got %d: %v", len(cats), cats)
	}
	general := cfg.EnginesByCategory("general")
	if len(general) != 1 {
		t.Fatalf("expected 1 general engine, got %d", len(general))
	}
	dicts := cfg.EnginesByCategory("dictionaries")
	if len(dicts) != 1 {
		t.Fatalf("expected 1 dictionaries engine, got %d", len(dicts))
	}
}

func TestLoadRejectsDuplicateNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dup.yaml")
	content := `
engines:
  - name: "same"
    base_url: "https://example.com"
    enabled: true
  - name: "same"
    base_url: "https://example.org"
    enabled: true
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatalf("expected duplicate name error")
	}
}

func TestLoadRejectsBadTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.yaml")
	content := `
engines:
  - name: "bad"
    base_url: "https://example.com"
    timeout: "not-a-duration"
    enabled: true
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatalf("expected duration error")
	}
}

func TestLoadRequiresAtLeastOneEngine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.yaml")
	if err := os.WriteFile(path, []byte("engines: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatalf("expected error for no engines")
	}
}

func TestEnvironmentOverridesFile(t *testing.T) {
	t.Setenv("SEARUP_PORT", "1234")
	t.Setenv("SEARUP_TIMEOUT", "3s")

	path := filepath.Join(t.TempDir(), "env.yaml")
	content := `
port: "9999"
query_timeout: "9s"
engines:
  - name: "duckduckgo"
    driver: "html_css"
    base_url: "https://html.duckduckgo.com/html/"
    enabled: true
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != "1234" {
		t.Errorf("expected env port 1234, got %q", cfg.Port)
	}
	if cfg.QueryTimeout != 3*time.Second {
		t.Errorf("expected env timeout 3s, got %s", cfg.QueryTimeout)
	}
}
