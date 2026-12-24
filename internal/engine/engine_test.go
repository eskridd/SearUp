package engine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/eskridd/SearUp/internal/models"
)

type stubEngine struct {
	name    string
	results []models.SearchResult
	err     error
	delay   time.Duration
	calls   int
}

func (s *stubEngine) Name() string { return s.name }

func (s *stubEngine) Search(ctx context.Context, query string) ([]models.SearchResult, error) {
	s.calls++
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

func TestRunAllMergesAndDeduplicates(t *testing.T) {
	ResetCache()
	a := &stubEngine{name: "a", results: []models.SearchResult{
		{Title: "One", URL: "https://example.com/one"},
		{Title: "Shared", URL: "https://example.com/shared"},
	}}
	b := &stubEngine{name: "b", results: []models.SearchResult{
		{Title: "Shared again", URL: "https://example.com/shared/"},
		{Title: "Two", URL: "https://example.com/two"},
	}}

	response := RunAll(context.Background(), []Engine{a, b}, "query", Options{Budget: 2 * time.Second}, nil, "")

	if len(response.Results) != 3 {
		t.Fatalf("expected 3 unique results, got %d", len(response.Results))
	}
	if !response.HasResults {
		t.Fatalf("expected HasResults true")
	}
	if len(response.Failures) != 0 {
		t.Fatalf("expected no failures, got %v", response.Failures)
	}
}

func TestRunAllRecordsFailuresWithoutAbort(t *testing.T) {
	ResetCache()
	good := &stubEngine{name: "good", results: []models.SearchResult{
		{Title: "One", URL: "https://example.com/one"},
	}}
	bad := &stubEngine{name: "bad", err: errors.New("network error")}

	response := RunAll(context.Background(), []Engine{bad, good}, "query", Options{Budget: 2 * time.Second}, nil, "")

	if len(response.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(response.Results))
	}
	if len(response.Failures) != 1 || response.Failures[0] != "bad" {
		t.Fatalf("expected bad in failures, got %v", response.Failures)
	}
}

func TestRunAllAllFailHasNoResults(t *testing.T) {
	ResetCache()
	bad := &stubEngine{name: "bad", err: errors.New("boom")}
	response := RunAll(context.Background(), []Engine{bad}, "query", Options{Budget: 2 * time.Second}, nil, "")

	if response.HasResults {
		t.Fatalf("expected no results")
	}
	if len(response.Failures) != 1 {
		t.Fatalf("expected one failure, got %v", response.Failures)
	}
}

func TestRunAllHonoursBudget(t *testing.T) {
	ResetCache()
	slow := &stubEngine{name: "slow", delay: 5 * time.Second}
	started := time.Now()
	response := RunAll(context.Background(), []Engine{slow}, "query", Options{Budget: 300 * time.Millisecond}, nil, "")
	elapsed := time.Since(started)

	if elapsed > 2*time.Second {
		t.Fatalf("runner blocked past budget: %s", elapsed)
	}
	if len(response.Failures) != 1 {
		t.Fatalf("expected failure, got %v", response.Failures)
	}
	if response.HasResults {
		t.Fatalf("expected no results")
	}
}

func TestDedupeKeyNormalisesCaseAndTrailingSlash(t *testing.T) {
	a := dedupeKey("https://Example.com/a/b/?x=2&x=1#frag")
	b := dedupeKey("https://example.com/a/b?x=1&x=2")
	if a != b {
		t.Fatalf("expected equal keys, got %q and %q", a, b)
	}
}

func TestTruncateSnippetWordBoundary(t *testing.T) {
	short := "Short snippet."
	if got := truncateSnippet(short); got != short {
		t.Fatalf("expected unchanged, got %q", got)
	}

	long := strings.Repeat("word ", 50)
	got := truncateSnippet(long)
	if len(got) > 222 {
		t.Fatalf("truncated too long: %d bytes", len(got))
	}
	if strings.HasSuffix(got, " ") {
		t.Fatalf("should not end with space: %q", got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("should end with ellipsis: %q", got)
	}

	// Exact boundary fits within limit
	exact := strings.Repeat("a", 220)
	if got := truncateSnippet(exact); got != exact {
		t.Fatalf("expected unchanged, got %q", got)
	}
}
