package rss_atom

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eskridd/SearUp/internal/engine/drivers"
)

func TestRSSAtomRSS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<rss version="2.0">
<channel>
  <title>Test Feed</title>
  <item>
    <title>Result One</title>
    <link>https://example.com/one</link>
    <description>First snippet</description>
  </item>
  <item>
    <title>Result Two</title>
    <link>https://example.com/two</link>
    <description>Second snippet</description>
  </item>
</channel>
</rss>`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "rss_atom",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"feed_url": srv.URL + "/feed?q={query}",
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

func TestRSSAtomAtom(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <title>Atom Result</title>
    <link href="https://example.com/atom"/>
    <summary>Atom snippet</summary>
  </entry>
</feed>`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "rss_atom",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"feed_url": srv.URL + "/feed?q={query}",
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
	if results[0].Title != "Atom Result" {
		t.Errorf("title = %q", results[0].Title)
	}
}

func TestRSSAtomNoResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<rss version="2.0"><channel><title>Empty</title></channel></rss>`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "test",
		Driver:      "rss_atom",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"feed_url": srv.URL + "/feed?q={query}",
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

func TestRSSAtomStripsHTMLAndUnescapesEntities(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <title>A &amp;amp; B&#39;s &lt;b&gt;Paper&lt;/b&gt;</title>
    <link href="https://example.com/paper"/>
    <summary>&lt;p&gt;It&amp;#39;s a &amp;#34;great&amp;#34; &amp;amp; fast method.&lt;/p&gt;</summary>
  </entry>
</feed>`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "arxiv",
		Driver:      "rss_atom",
		ResultLimit: 10,
		Timeout:     "5s",
		Enabled:     true,
		Settings: map[string]interface{}{
			"feed_url": srv.URL + "/feed?q={query}",
		},
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	results, err := d.Search(context.Background(), "paper")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if got, want := results[0].Title, "A & B's Paper"; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got, want := results[0].Snippet, `It's a "great" & fast method.`; got != want {
		t.Errorf("snippet = %q, want %q", got, want)
	}
}
