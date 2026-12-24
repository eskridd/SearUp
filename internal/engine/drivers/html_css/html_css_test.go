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

func TestUnwrapDDG(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "protocol-relative ddg redirect",
			in:   "//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fpage%3Fa%3D1%26b%3D2&rut=abc",
			want: "https://example.com/page?a=1&b=2",
		},
		{
			name: "relative /l/ redirect preserves plus",
			in:   "/l/?uddg=https%3A%2F%2Fexample.com%2Fsearch%3Fq%3Da%2Bb",
			want: "https://example.com/search?q=a+b",
		},
		{
			name: "full https ddg redirect",
			in:   "https://html.duckduckgo.com/l/?uddg=https%3A%2F%2Fgo.dev%2Fdoc%2F",
			want: "https://go.dev/doc/",
		},
		{
			name: "normal url unchanged",
			in:   "https://example.com/normal",
			want: "https://example.com/normal",
		},
		{
			name: "lookalike host unchanged",
			in:   "https://notduckduckgo.com/l/?uddg=https%3A%2F%2Fevil.example%2F",
			want: "https://notduckduckgo.com/l/?uddg=https%3A%2F%2Fevil.example%2F",
		},
		{
			name: "non-redirect path unchanged",
			in:   "/search?uddg=https%3A%2F%2Fexample.com%2F",
			want: "/search?uddg=https%3A%2F%2Fexample.com%2F",
		},
		{
			name: "missing uddg unchanged",
			in:   "//duckduckgo.com/l/?ad_domain=example.com",
			want: "//duckduckgo.com/l/?ad_domain=example.com",
		},
		{
			name: "unsafe scheme rejected",
			in:   "//duckduckgo.com/l/?uddg=javascript%3Aalert(1)",
			want: "//duckduckgo.com/l/?uddg=javascript%3Aalert(1)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := unwrapDDG(tc.in); got != tc.want {
				t.Errorf("unwrapDDG(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHTMLCSSUnwrapsDDGAndUnescapesEntities(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html><body>
<div class="result">
  <a class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fone%3Fx%3D1%26y%3D2&amp;rut=1">Tom &amp; Jerry&#39;s &quot;Show&quot;</a>
  <p class="result__snippet">It&#39;s &amp;amp; &#34;fun&#34;.</p>
</div>
</body></html>`))
	}))
	defer srv.Close()

	cfg := drivers.Config{
		Name:        "duckduckgo",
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
			"url_attribute": "href",
		},
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	results, err := d.Search(context.Background(), "tom")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if got, want := results[0].URL, "https://example.com/one?x=1&y=2"; got != want {
		t.Errorf("url = %q, want %q", got, want)
	}
	if got, want := results[0].Title, `Tom & Jerry's "Show"`; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got, want := results[0].Snippet, `It's & "fun".`; got != want {
		t.Errorf("snippet = %q, want %q", got, want)
	}
}
