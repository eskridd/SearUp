package mediawiki

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/eskridd/SearUp/internal/engine/drivers"
	"github.com/eskridd/SearUp/internal/models"
)

type Driver struct {
	cfg    drivers.Config
	client *http.Client
	apiURL string
	limit  int
}

func New(cfg drivers.Config) (*Driver, error) {
	settings := cfg.Settings
	apiURL, _ := settings["api_url"].(string)
	if apiURL == "" {
		return nil, fmt.Errorf("mediawiki driver %q missing api_url", cfg.Name)
	}

	limit := 10
	if v, ok := settings["search_limit"]; ok {
		switch n := v.(type) {
		case float64:
			limit = int(n)
		case int:
			limit = n
		}
	}
	if limit <= 0 {
		limit = 10
	}

	timeout := 15 * time.Second
	if cfg.Timeout != "" {
		if d, err := time.ParseDuration(cfg.Timeout); err == nil && d > 0 {
			timeout = d
		}
	}

	return &Driver{
		cfg:    cfg,
		client: &http.Client{Transport: drivers.SharedClient.Transport, Timeout: timeout},
		apiURL: apiURL,
		limit:  limit,
	}, nil
}

func (d *Driver) Name() string { return d.cfg.Name }

func (d *Driver) Search(ctx context.Context, query string) ([]models.SearchResult, error) {
	params := url.Values{
		"action":   []string{"query"},
		"list":     []string{"search"},
		"srsearch": []string{query},
		"format":   []string{"json"},
		"srlimit":  []string{fmt.Sprintf("%d", d.limit)},
	}
	fullURL := d.apiURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", drivers.UserAgent())
	req.Header.Set("Accept", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, classifyError(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusForbidden ||
		resp.StatusCode >= 500 {
		return nil, &HTTPError{Status: resp.StatusCode}
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &HTTPError{Status: resp.StatusCode}
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}

	var raw struct {
		Query struct {
			Search []struct {
				Title   string `json:"title"`
				PageID  int    `json:"pageid"`
				Snippet string `json:"snippet"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}

	if len(raw.Query.Search) == 0 {
		return nil, drivers.ErrNoResults
	}

	results := make([]models.SearchResult, 0, len(raw.Query.Search))
	for _, item := range raw.Query.Search {
		title := html.UnescapeString(stripTags(item.Title))
		snippet := html.UnescapeString(stripTags(item.Snippet))
		if title == "" {
			continue
		}
		results = append(results, models.SearchResult{
			Title:   strings.TrimSpace(title),
			URL:     pageURL(d.cfg.BaseURL, item.PageID),
			Snippet: strings.TrimSpace(snippet),
			Engine:  d.cfg.Name,
		})
	}
	return results, nil
}

func pageURL(base string, pageID int) string {
	u, _ := url.Parse(base)
	if u.Path == "" || u.Path == "/" {
		u.Path = "wiki/index.php"
	}
	u.RawQuery = url.Values{"curid": []string{fmt.Sprintf("%d", pageID)}}.Encode()
	return u.String()
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

func stripTags(s string) string {
	return tagRe.ReplaceAllString(s, "")
}

type HTTPError struct {
	Status int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d from search endpoint", e.Status)
}

func classifyError(err error) error {
	if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline") {
		return errors.New("request timed out")
	}
	return errors.New("network error")
}
