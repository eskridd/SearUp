package rss_atom

import (
	"context"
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
	cfg     drivers.Config
	client  *http.Client
	feedURL string
	itemSel string
}

func New(cfg drivers.Config) (*Driver, error) {
	settings := cfg.Settings
	feedURL, _ := settings["feed_url"].(string)
	if feedURL == "" {
		feedURL, _ = settings["endpoint"].(string)
	}
	if feedURL == "" {
		return nil, fmt.Errorf("rss_atom driver %q missing feed_url or endpoint", cfg.Name)
	}

	itemSel, _ := settings["item_selector"].(string)

	timeout := 15 * time.Second
	if cfg.Timeout != "" {
		if d, err := time.ParseDuration(cfg.Timeout); err == nil && d > 0 {
			timeout = d
		}
	}

	return &Driver{
		cfg:     cfg,
		client:  &http.Client{Transport: drivers.SharedClient.Transport, Timeout: timeout},
		feedURL: feedURL,
		itemSel: itemSel,
	}, nil
}

func (d *Driver) Name() string { return d.cfg.Name }

func (d *Driver) Search(ctx context.Context, query string) ([]models.SearchResult, error) {
	reqURL := drivers.ExpandURL(d.feedURL, query, d.cfg.ResultLimit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", drivers.UserAgent())
	req.Header.Set("Accept", "application/rss+xml,application/atom+xml,application/xml")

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

	results, err := parseFeed(body, d.cfg.Name, d.cfg.ResultLimit)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, drivers.ErrNoResults
	}
	return results, nil
}

type rssFeed struct {
	XMLName xml.Name `xml:"rss"`
	Channel struct {
		Title string    `xml:"title"`
		Item  []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
}

type atomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Entry   []atomEntry `xml:"entry"`
}

type atomEntry struct {
	Title string `xml:"title"`
	Link  struct {
		Href string `xml:"href,attr"`
	} `xml:"link"`
	Summary string `xml:"summary"`
}

func parseFeed(body []byte, name string, limit int) ([]models.SearchResult, error) {
	var rss rssFeed
	if err := xml.Unmarshal(body, &rss); err == nil && len(rss.Channel.Item) > 0 {
		return fromRSS(rss, name, limit), nil
	}
	var atom atomFeed
	if err := xml.Unmarshal(body, &atom); err == nil && len(atom.Entry) > 0 {
		return fromAtom(atom, name, limit), nil
	}
	return nil, fmt.Errorf("unrecognized feed format")
}

func fromRSS(f rssFeed, name string, limit int) []models.SearchResult {
	results := make([]models.SearchResult, 0, len(f.Channel.Item))
	for _, item := range f.Channel.Item {
		if limit > 0 && len(results) >= limit {
			break
		}
		results = append(results, models.SearchResult{
			Title:   strings.TrimSpace(drivers.StripHTML(item.Title)),
			URL:     strings.TrimSpace(item.Link),
			Snippet: strings.TrimSpace(drivers.StripHTML(item.Description)),
			Engine:  name,
		})
	}
	return results
}

func fromAtom(f atomFeed, name string, limit int) []models.SearchResult {
	results := make([]models.SearchResult, 0, len(f.Entry))
	for _, entry := range f.Entry {
		if limit > 0 && len(results) >= limit {
			break
		}
		results = append(results, models.SearchResult{
			Title:   strings.TrimSpace(drivers.StripHTML(entry.Title)),
			URL:     strings.TrimSpace(entry.Link.Href),
			Snippet: strings.TrimSpace(drivers.StripHTML(entry.Summary)),
			Engine:  name,
		})
	}
	return results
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
