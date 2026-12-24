package html_css

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eskridd/SearUp/internal/engine/drivers"
)

func TestHTMLCSSSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html><body>
<div class="result">
  <a class="result__a" href="https://example.com/one">Result One</a>
  <p class="result__snippet">First snippet</p>
</div>
<div class="result">
  <a class="result__a" href="https://example.com/two">Result Two</a>
  <p class="result__snippet">Second snippet</p>
</div>
</body></html>`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "html_css",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"search_url": srv.URL + "/?q={query}",
			"selectors": map[string]interface{}{
				"container": ".result",
				"title":     ".result__a",
				"url":       ".result__a",
				"snippet":   ".result__snippet",
				"thumbnail": "",
			},
			"url_attribute": "href",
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
	if results[0].Snippet != "First snippet" {
		t.Errorf("snippet = %q", results[0].Snippet)
	}
}

func TestHTMLCSINoResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html><body><p>No results</p></body></html>`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "html_css",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"search_url": srv.URL + "/?q={query}",
			"selectors": map[string]interface{}{
				"container": ".result",
				"title":     ".result__a",
				"url":       ".result__a",
				"snippet":   ".result__snippet",
			},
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

func TestHTMLCSSRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "html_css",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"search_url": srv.URL + "/?q={query}",
			"selectors": map[string]interface{}{
				"container": ".result",
				"title":     ".result__a",
				"url":       ".result__a",
			},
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

var _ = strings.TrimSpace
