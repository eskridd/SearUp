package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eskridd/SearUp/internal/config"
	"github.com/eskridd/SearUp/internal/engine"
	"github.com/eskridd/SearUp/internal/models"
)

type stubEngine struct {
	name     string
	results  []models.SearchResult
	err      error
	delay    time.Duration
	lastSeen chan string
}

func (s *stubEngine) Name() string { return s.name }

func (s *stubEngine) Search(ctx context.Context, query string) ([]models.SearchResult, error) {
	if s.lastSeen != nil {
		select {
		case s.lastSeen <- query:
		default:
		}
	}
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if s.err != nil {
		return nil, s.err
	}
	return s.results, nil
}

func newTestServer(t *testing.T, engines ...engine.Engine) http.Handler {
	engine.ResetCache()
	t.Helper()
	cfgEngines := make([]config.EngineConfig, 0, len(engines))
	for _, e := range engines {
		cfgEngines = append(cfgEngines, config.EngineConfig{Name: e.Name(), Enabled: true, Category: "general"})
	}
	cfg := config.Config{
		Port:         "8080",
		QueryTimeout: 3 * time.Second,
		Engines:      cfgEngines,
	}
	srv, err := New(cfg, engines, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv.Routes()
}

func TestEnginesPageRenders(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub", results: []models.SearchResult{{Title: "x", URL: "https://example.com"}}})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/engines", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "stub") {
		t.Fatalf("missing engine name")
	}
}

func TestHomeRenders(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub", results: []models.SearchResult{{Title: "x", URL: "https://example.com"}}})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "SearUp") {
		t.Fatalf("home page missing expected content")
	}
}

func TestSearchReturnsResults(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub", results: []models.SearchResult{
		{Title: "Result One", URL: "https://example.com/one", Snippet: "snippet", Engine: "stub"},
	}})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=hello", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{"Result One", "https://example.com/one", "snippet", "stub"} {
		if !strings.Contains(body, want) {
			t.Errorf("results page missing %q", want)
		}
	}
}

func TestSearchEmptyQueryRedirects(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=%20%20", nil))

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Errorf("location = %q, want /", loc)
	}
}

func TestSearchAllFailuresReturnsBadGateway(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "a", err: io.ErrUnexpectedEOF})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=hello", nil))

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "No engine returned results") {
		t.Fatalf("body missing failure explanation")
	}
}

func TestSearchPartialFailureStillShowsResults(t *testing.T) {
	handler := newTestServer(t,
		&stubEngine{name: "ok", results: []models.SearchResult{{Title: "Fine", URL: "https://example.com/fine"}}},
		&stubEngine{name: "down", err: io.ErrUnexpectedEOF},
	)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=hello", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Fine") {
		t.Fatalf("expected successful results in body")
	}
	if !strings.Contains(body, "Engines that did not answer") {
		t.Fatalf("expected failure details in body")
	}
}

func TestSearchTooLongQuery(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub"})
	long := strings.Repeat("a", 501)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q="+long, nil))

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
}

func TestNotFoundReturns404Page(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Page not found.") {
		t.Fatalf("body missing 404 message")
	}
}

func TestHealthzJSON(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if payload["status"] != "ok" {
		t.Errorf("status field = %q", payload["status"])
	}
}

func TestStaticAndFavicon(t *testing.T) {
	handler := newTestServer(t, &stubEngine{name: "stub"})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("style.css status = %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/css") {
		t.Errorf("style.css content-type = %q", rec.Header().Get("Content-Type"))
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("favicon status = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/../server.go", nil))
	if rec.Code == http.StatusOK {
		t.Errorf("path traversal served a file")
	}
}

func TestEngineReceivesQuery(t *testing.T) {
	got := make(chan string, 1)
	handler := newTestServer(t, &stubEngine{name: "stub", lastSeen: got, results: []models.SearchResult{{Title: "t", URL: "https://e.com"}}})
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/search?q=hello+world", nil))

	select {
	case q := <-got:
		if q != "hello world" {
			t.Errorf("engine received %q", q)
		}
	case <-time.After(time.Second):
		t.Fatalf("engine was not called")
	}
}
