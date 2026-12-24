package opensearch

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/eskridd/SearUp/internal/engine/drivers"
	"github.com/eskridd/SearUp/internal/models"
)

type Driver struct {
	cfg      drivers.Config
	client   *http.Client
	endpoint string
	format   string
}

func New(cfg drivers.Config) (*Driver, error) {
	settings := cfg.Settings
	endpoint, _ := settings["endpoint"].(string)
	if endpoint == "" {
		endpoint, _ = settings["search_url"].(string)
	}
	if endpoint == "" {
		return nil, fmt.Errorf("opensearch driver %q missing endpoint or search_url", cfg.Name)
	}

	format, _ := settings["format"].(string)
	if format == "" {
		format = "json"
	}

	timeout := 15 * time.Second
	if cfg.Timeout != "" {
		if d, err := time.ParseDuration(cfg.Timeout); err == nil && d > 0 {
			timeout = d
		}
	}

	return &Driver{
		cfg:      cfg,
		client:   &http.Client{Transport: drivers.SharedClient.Transport, Timeout: timeout},
		endpoint: endpoint,
		format:   format,
	}, nil
}

func (d *Driver) Name() string { return d.cfg.Name }

func (d *Driver) Search(ctx context.Context, query string) ([]models.SearchResult, error) {
	reqURL := drivers.ExpandURL(d.endpoint, query, d.cfg.ResultLimit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", drivers.UserAgent())
	req.Header.Set("Accept", "application/json,application/xml")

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

	var results []models.SearchResult
	var parseErr error
	if d.format == "xml" {
		results, parseErr = parseXML(body, d.cfg.Name, d.cfg.ResultLimit)
	} else {
		results, parseErr = parseJSON(body, d.cfg.Name, d.cfg.ResultLimit)
	}
	if parseErr != nil {
		return nil, parseErr
	}
	if len(results) == 0 {
		return nil, drivers.ErrNoResults
	}
	return results, nil
}

func parseJSON(body []byte, name string, limit int) ([]models.SearchResult, error) {
	var arr []json.RawMessage
	if err := json.Unmarshal(body, &arr); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if len(arr) < 4 {
		return nil, fmt.Errorf("unexpected opensearch json shape")
	}

	var titles, descs, urls []string
	_ = json.Unmarshal(arr[1], &titles)
	_ = json.Unmarshal(arr[2], &descs)
	_ = json.Unmarshal(arr[3], &urls)

	n := len(titles)
	if limit > 0 && n > limit {
		n = limit
	}

	results := make([]models.SearchResult, 0, n)
	for i := 0; i < n; i++ {
		title := strings.TrimSpace(titles[i])
		if title == "" {
			continue
		}
		urlVal := ""
		if i < len(urls) {
			urlVal = strings.TrimSpace(urls[i])
		}
		snippet := ""
		if i < len(descs) {
			snippet = strings.TrimSpace(descs[i])
		}
		results = append(results, models.SearchResult{
			Title:   title,
			URL:     urlVal,
			Snippet: snippet,
			Engine:  name,
		})
	}
	return results, nil
}

func parseXML(body []byte, name string, limit int) ([]models.SearchResult, error) {
	return parseRSS(body, name, limit)
}

func parseRSS(body []byte, name string, limit int) ([]models.SearchResult, error) {
	type rssItem struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
	}
	type rssChannel struct {
		Item []rssItem `xml:"item"`
	}
	type rssFeed struct {
		Channel rssChannel `xml:"channel"`
	}

	var f rssFeed
	if err := xml.Unmarshal(body, &f); err != nil {
		return nil, fmt.Errorf("parse xml: %w", err)
	}

	results := make([]models.SearchResult, 0, len(f.Channel.Item))
	for _, item := range f.Channel.Item {
		if limit > 0 && len(results) >= limit {
			break
		}
		results = append(results, models.SearchResult{
			Title:   strings.TrimSpace(item.Title),
			URL:     strings.TrimSpace(item.Link),
			Snippet: strings.TrimSpace(item.Description),
			Engine:  name,
		})
	}
	return results, nil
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
