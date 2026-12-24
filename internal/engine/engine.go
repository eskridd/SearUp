package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/eskridd/SearUp/internal/models"
)

var ErrNoResults = errors.New("engine returned no results")

var (
	registryMu sync.RWMutex
	registry   = map[string]Engine{}
)

func Register(e Engine) {
	if e == nil {
		panic("engine: nil engine registered")
	}
	name := strings.TrimSpace(e.Name())
	if name == "" {
		panic("engine: engine has empty name")
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, exists := registry[name]; exists {
		panic(fmt.Sprintf("engine: duplicate registration for %q", name))
	}
	registry[name] = e
}

func Registered() []Engine {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]Engine, 0, len(registry))
	for _, e := range registry {
		out = append(out, e)
	}
	return out
}

const userAgent = "SearUp/1.0 (+self-hosted metasearch)"

type Engine interface {
	Name() string

	Search(ctx context.Context, query string) ([]models.SearchResult, error)
}

type Result struct {
	Engine  string
	Results []models.SearchResult
	Error   error
}

type Options struct {
	Budget time.Duration
}

func Run(ctx context.Context, engines []Engine, query string, opts Options) []Result {
	if opts.Budget <= 0 {
		opts.Budget = 15 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, opts.Budget)
	defer cancel()

	results := make([]Result, len(engines))
	var wg sync.WaitGroup

	for i, eng := range engines {
		wg.Add(1)
		go func(index int, engine Engine) {
			defer wg.Done()
			engineResults, err := engine.Search(runCtx, query)
			results[index] = Result{Engine: engine.Name(), Results: engineResults, Error: err}
		}(i, eng)
	}

	wg.Wait()
	return results
}

type Response struct {
	Query      string
	Results    []models.SearchResult
	Failures   []string
	Elapsed    time.Duration
	HasResults bool
}

func RunAll(ctx context.Context, engines []Engine, query string, opts Options) Response {
	started := time.Now()
	raw := Run(ctx, engines, query, opts)

	response := Response{Query: query, Elapsed: time.Since(started)}
	seen := make(map[string]struct{}, len(raw))
	for _, r := range raw {
		if r.Error != nil {
			response.Failures = append(response.Failures, r.Engine)
			continue
		}
		for _, result := range r.Results {
			key := dedupeKey(result.URL)
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			response.Results = append(response.Results, result)
		}
	}
	response.HasResults = len(response.Results) > 0

	sort.SliceStable(response.Results, func(i, j int) bool {
		if response.Results[i].Score != response.Results[j].Score {
			return response.Results[i].Score > response.Results[j].Score
		}
		return response.Results[i].Title < response.Results[j].Title
	})

	return response
}

func dedupeKey(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.ToLower(strings.TrimSpace(rawURL))
	}
	parsed.Fragment = ""
	parsed.Path = cleanPath(parsed.Path)
	parsed.Host = strings.ToLower(parsed.Host)
	if parsed.Port() == "443" && parsed.Scheme == "https" {
		parsed.Host = strings.TrimSuffix(parsed.Host, ":443")
	}
	if parsed.Port() == "80" && parsed.Scheme == "http" {
		parsed.Host = strings.TrimSuffix(parsed.Host, ":80")
	}
	if parsed.RawQuery != "" {
		parsed.RawQuery = sortQuery(parsed.RawQuery)
	}
	return strings.ToLower(parsed.Scheme) + "://" + parsed.Host + parsed.Path + "?" + parsed.RawQuery
}

func cleanPath(path string) string {
	if path == "" {
		return "/"
	}
	return strings.TrimRight(path, "/")
}

func sortQuery(query string) string {
	values, err := url.ParseQuery(query)
	if err != nil {
		return query
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		sort.Strings(values[key])
		for _, value := range values[key] {
			parts = append(parts, key+"="+value)
		}
	}
	return strings.Join(parts, "&")
}

func GetText(ctx context.Context, endpoint string, timeout time.Duration) (string, error) {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("invalid URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("refusing non-HTTP URL")
	}

	client := &http.Client{Timeout: timeout, CheckRedirect: limitRedirects(5)}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("invalid request URL")
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := client.Do(req)
	if err != nil {
		return "", ClassifyTransport(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", HTTPStatusError(resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", ReadError(err)
	}
	if len(body) == 0 {
		return "", errors.New("empty response body")
	}
	return string(body), nil
}

func ClassifyTransport(err error) error {
	switch {
	case err == nil:
		return nil
	case isTimeout(err):
		return errors.New("request timed out")
	case errors.Is(err, context.Canceled):
		return errors.New("request cancelled")
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("deadline exceeded")
	default:
		return errors.New("network error")
	}
}

func isTimeout(err error) bool {
	var timeout interface{ Timeout() bool }
	if errors.As(err, &timeout) {
		return timeout.Timeout()
	}
	return false
}

func HTTPStatusError(status int) error {
	return fmt.Errorf("HTTP %d from search endpoint", status)
}

func ReadError(err error) error {
	return errors.New("could not read response body")
}

func limitRedirects(max int) func(*http.Request, []*http.Request) error {
	return func(_ *http.Request, via []*http.Request) error {
		if len(via) >= max {
			return http.ErrUseLastResponse
		}
		return nil
	}
}

type StatusCoder interface {
	StatusCode() int
}

type circuitBreaker struct {
	mu          sync.Mutex
	failures    map[string]int
	blocked     map[string]time.Time
	maxFailures int
	cooldown    time.Duration
}

func newCircuitBreaker(maxFailures int, cooldown time.Duration) *circuitBreaker {
	return &circuitBreaker{
		failures:    make(map[string]int),
		blocked:     make(map[string]time.Time),
		maxFailures: maxFailures,
		cooldown:    cooldown,
	}
}

func (cb *circuitBreaker) isBlocked(name string) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	until, ok := cb.blocked[name]
	if !ok {
		return false
	}
	if time.Now().After(until) {
		delete(cb.blocked, name)
		delete(cb.failures, name)
		return false
	}
	return true
}

func (cb *circuitBreaker) recordResult(name string, err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if err == nil {
		delete(cb.failures, name)
		delete(cb.blocked, name)
		return
	}
	status := 0
	if sc, ok := err.(StatusCoder); ok {
		status = sc.StatusCode()
	}
	if status != http.StatusTooManyRequests && status != http.StatusForbidden && status < 500 {
		return
	}
	cb.failures[name]++
	if cb.failures[name] >= cb.maxFailures {
		cb.blocked[name] = time.Now().Add(cb.cooldown)
	}
}

var breaker = newCircuitBreaker(3, 5*time.Minute)

func RunWithBreaker(ctx context.Context, engines []Engine, query string, opts Options) []Result {
	if opts.Budget <= 0 {
		opts.Budget = 15 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, opts.Budget)
	defer cancel()

	results := make([]Result, len(engines))
	var wg sync.WaitGroup

	for i, eng := range engines {
		wg.Add(1)
		go func(index int, engine Engine) {
			defer wg.Done()
			if breaker.isBlocked(engine.Name()) {
				results[index] = Result{Engine: engine.Name(), Error: errors.New("engine temporarily blocked")}
				return
			}
			engineResults, err := engine.Search(runCtx, query)
			breaker.recordResult(engine.Name(), err)
			results[index] = Result{Engine: engine.Name(), Results: engineResults, Error: err}
		}(i, eng)
	}

	wg.Wait()
	return results
}
