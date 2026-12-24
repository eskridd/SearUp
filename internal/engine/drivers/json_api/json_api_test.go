package json_api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/eskridd/SearUp/internal/engine/drivers"
)

func TestJSONAPISearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"results": []interface{}{
				map[string]interface{}{
					"title":   "Result One",
					"url":     "https://example.com/one",
					"snippet": "First snippet",
				},
				map[string]interface{}{
					"title":   "Result Two",
					"url":     "https://example.com/two",
					"snippet": "Second snippet",
				},
			},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "json_api",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"endpoint":     srv.URL + "/search.json?q={query}",
			"results_path": ".results",
			"field_mapping": map[string]interface{}{
				"title":   ".title",
				"url":     ".url",
				"snippet": ".snippet",
			},
		},
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	results, err := d.Search(context.Background(), "hello")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Title != "Result One" {
		t.Errorf("title = %q", results[0].Title)
	}
	if results[0].URL != "https://example.com/one" {
		t.Errorf("url = %q", results[0].URL)
	}
	if results[0].Engine != "test" {
		t.Errorf("engine = %q", results[0].Engine)
	}
}

func TestJSONAPINoResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"results": []interface{}{},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "json_api",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"endpoint":     srv.URL + "/search.json?q={query}",
			"results_path": ".results",
		},
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = d.Search(context.Background(), "hello")
	if err == nil {
		t.Fatal("expected ErrNoResults")
	}
}

func TestJSONAPIRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":"rate limited"}`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "json_api",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"endpoint":     srv.URL + "/search.json?q={query}",
			"results_path": ".results",
		},
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = d.Search(context.Background(), "hello")
	if err == nil {
		t.Fatal("expected error for 429")
	}
}

var _ = time.Second

func TestJSONAPIWikidataURLTemplateAndEntities(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"search": []interface{}{
				map[string]interface{}{
					"label":       "Go &amp; Friends&#39;s",
					"id":          "Q37315170",
					"description": "A <b>programming</b> language &#34;test&#34;",
				},
				map[string]interface{}{
					"label":       "Already Full URL",
					"id":          "https://www.wikidata.org/wiki/Q42",
					"description": "Should not double-wrap",
				},
			},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "wikidata",
		Driver:      "json_api",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"endpoint":     srv.URL + "/w/api.php?search={query}",
			"results_path": ".search",
			"field_mapping": map[string]interface{}{
				"title":   ".label",
				"url":     ".id",
				"snippet": ".description",
			},
			"url_template": "https://www.wikidata.org/wiki/%s",
		},
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	results, err := d.Search(context.Background(), "go")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if got, want := results[0].URL, "https://www.wikidata.org/wiki/Q37315170"; got != want {
		t.Errorf("wikidata url = %q, want %q", got, want)
	}
	if got, want := results[0].Title, "Go & Friends's"; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got, want := results[0].Snippet, `A programming language "test"`; got != want {
		t.Errorf("snippet = %q, want %q", got, want)
	}
	if got, want := results[1].URL, "https://www.wikidata.org/wiki/Q42"; got != want {
		t.Errorf("full url = %q, want %q", got, want)
	}
}
