package opensearch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eskridd/SearUp/internal/engine/drivers"
)

func TestOpenSearchJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]interface{}{
			"query",
			[]interface{}{"Result One", "Result Two"},
			[]interface{}{"First snippet", "Second snippet"},
			[]interface{}{"https://example.com/one", "https://example.com/two"},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "opensearch",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"endpoint": srv.URL + "/search?q={query}",
			"format":   "json",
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
}

func TestOpenSearchNoResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]interface{}{
			"query",
			[]interface{}{},
			[]interface{}{},
			[]interface{}{},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "opensearch",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"endpoint": srv.URL + "/search?q={query}",
			"format":   "json",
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
