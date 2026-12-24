package mediawiki

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eskridd/SearUp/internal/engine/drivers"
)

func TestMediaWikiSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/w/api.php" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"query": map[string]interface{}{
				"search": []interface{}{
					map[string]interface{}{
						"title":   "Result One",
						"pageid":  1,
						"snippet": "First snippet",
					},
					map[string]interface{}{
						"title":   "Result Two",
						"pageid":  2,
						"snippet": "Second snippet",
					},
				},
			},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "mediawiki",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"api_url":      srv.URL + "/w/api.php",
			"search_limit": 10,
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
	if results[0].Engine != "test" {
		t.Errorf("engine = %q", results[0].Engine)
	}
}

func TestMediaWikiStripsHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"query": map[string]interface{}{
				"search": []interface{}{
					map[string]interface{}{
						"title":   "Result <span class=\"searchmatch\">One</span>",
						"pageid":  1,
						"snippet": "Snippet with <b>bold</b> text",
					},
				},
			},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "mediawiki",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"api_url":      srv.URL + "/w/api.php",
			"search_limit": 10,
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
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if strings.Contains(results[0].Title, "<") || strings.Contains(results[0].Title, ">") {
		t.Errorf("title contains HTML tags: %q", results[0].Title)
	}
	if strings.Contains(results[0].Snippet, "<") || strings.Contains(results[0].Snippet, ">") {
		t.Errorf("snippet contains HTML tags: %q", results[0].Snippet)
	}
}

func TestMediaWikiUnescapesEntitiesAfterStripping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"query": map[string]interface{}{
				"search": []interface{}{
					map[string]interface{}{
						"title":   "AT&amp;T &#39;Guide&#39;",
						"pageid":  42,
						"snippet": `<span class="searchmatch">Go&#39;s</span> &amp; &#34;concurrency&#34;`,
					},
				},
			},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "wikipedia",
		Driver:      "mediawiki",
		BaseURL:     "https://en.wikipedia.org/",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"api_url":      srv.URL + "/w/api.php",
			"search_limit": 10,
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
	if got, want := results[0].Title, "AT&T 'Guide'"; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got, want := results[0].Snippet, `Go's & "concurrency"`; got != want {
		t.Errorf("snippet = %q, want %q", got, want)
	}
}

func TestMediaWikiNoResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"query": map[string]interface{}{
				"search": []interface{}{},
			},
		})
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "mediawiki",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"api_url":      srv.URL + "/w/api.php",
			"search_limit": 10,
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
