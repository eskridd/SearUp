package html_css

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/eskridd/SearUp/internal/engine/drivers"
	"github.com/eskridd/SearUp/internal/models"
)

type Driver struct {
	cfg          drivers.Config
	client       *http.Client
	searchURL    string
	container    string
	titleSel     string
	urlSel       string
	snippetSel   string
	thumbnailSel string
	urlAttr      string
}

func New(cfg drivers.Config) (*Driver, error) {
	settings := cfg.Settings
	searchURL, _ := settings["search_url"].(string)
	if searchURL == "" {
		searchURL, _ = settings["endpoint"].(string)
	}
	if searchURL == "" {
		return nil, fmt.Errorf("html_css driver %q missing search_url or endpoint", cfg.Name)
	}

	sel, _ := settings["selectors"].(map[string]interface{})
	get := func(key, def string) string {
		if v, ok := sel[key]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
		return def
	}

	urlAttr := get("url_attribute", "href")
	timeout := 15 * time.Second
	if cfg.Timeout != "" {
		if d, err := time.ParseDuration(cfg.Timeout); err == nil && d > 0 {
			timeout = d
		}
	}

	return &Driver{
		cfg:          cfg,
		client:       &http.Client{Transport: drivers.SharedClient.Transport, Timeout: timeout},
		searchURL:    searchURL,
		container:    get("container", ""),
		titleSel:     get("title", ""),
		urlSel:       get("url", ""),
		snippetSel:   get("snippet", ""),
		thumbnailSel: get("thumbnail", ""),
		urlAttr:      urlAttr,
	}, nil
}

func (d *Driver) Name() string { return d.cfg.Name }

func (d *Driver) Search(ctx context.Context, query string) ([]models.SearchResult, error) {
	reqURL := drivers.ExpandURL(d.searchURL, query, d.cfg.ResultLimit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", drivers.UserAgent())
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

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

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	results := make([]models.SearchResult, 0, d.cfg.ResultLimit)
	limit := d.cfg.ResultLimit
	if limit <= 0 {
		limit = 10
	}

	if d.container != "" {
		doc.Find(d.container).Each(func(i int, s *goquery.Selection) {
			if i >= limit {
				return
			}
			r := d.parseResult(s)
			if r.Title != "" {
				results = append(results, r)
			}
		})
	} else {
		doc.Find(d.titleSel).Each(func(i int, s *goquery.Selection) {
			if i >= limit {
				return
			}
			title := strings.TrimSpace(s.Text())
			urlVal, _ := s.Attr(d.urlAttr)
			if title == "" {
				return
			}
			snippet := ""
			if d.snippetSel != "" {
				snippet = strings.TrimSpace(s.Find(d.snippetSel).Text())
			}
			results = append(results, models.SearchResult{
				Title:   html.UnescapeString(title),
				URL:     unwrapDDG(urlVal),
				Snippet: html.UnescapeString(snippet),
				Engine:  d.cfg.Name,
			})
		})
	}

	if len(results) == 0 {
		return nil, drivers.ErrNoResults
	}
	return results, nil
}

func (d *Driver) parseResult(s *goquery.Selection) models.SearchResult {
	title := ""
	if d.titleSel != "" {
		title = strings.TrimSpace(s.Find(d.titleSel).Text())
	}
	if title == "" {
		title = strings.TrimSpace(s.Text())
	}

	urlVal, _ := s.Find(d.urlSel).Attr(d.urlAttr)
	if urlVal == "" && d.urlSel != "" {
		urlVal, _ = s.Attr(d.urlAttr)
	}
	urlVal = unwrapDDG(urlVal)

	snippet := ""
	if d.snippetSel != "" {
		snippet = strings.TrimSpace(s.Find(d.snippetSel).Text())
	}

	thumbnail := ""
	if d.thumbnailSel != "" {
		thumbnail, _ = s.Find(d.thumbnailSel).Attr("src")
	}

	return models.SearchResult{
		Title:     html.UnescapeString(title),
		URL:       urlVal,
		Snippet:   html.UnescapeString(snippet),
		Engine:    d.cfg.Name,
		Thumbnail: thumbnail,
	}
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

func unwrapDDG(raw string) string {
	if raw == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	host := strings.ToLower(u.Hostname())
	isDDG := (host == "" || host == "duckduckgo.com" || strings.HasSuffix(host, ".duckduckgo.com")) &&
		strings.HasPrefix(u.Path, "/l/")
	if !isDDG {
		return raw
	}
	q := u.Query().Get("uddg")
	if q == "" {
		return raw
	}
	target, err := url.Parse(q)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") {
		return raw
	}
	return q
}
