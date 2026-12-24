package json_api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/eskridd/SearUp/internal/engine/drivers"
	"github.com/eskridd/SearUp/internal/models"
)

type Driver struct {
	cfg         drivers.Config
	urlTemplate string
	client      *http.Client
	apiKey      string
	endpoint    string
	results     string
	mapping     map[string]string
	headers     map[string]string
}

func New(cfg drivers.Config) (*Driver, error) {
	settings := cfg.Settings
	endpoint, _ := settings["endpoint"].(string)
	if endpoint == "" {
		endpoint, _ = settings["search_url"].(string)
	}
	if endpoint == "" {
		return nil, fmt.Errorf("json_api driver %q missing endpoint or search_url", cfg.Name)
	}
	resultsPath, _ := settings["results_path"].(string)
	urlTemplate, _ := settings["url_template"].(string)
	if resultsPath == "" {
		resultsPath = ".results"
	}

	mapping := map[string]string{
		"title":     ".title",
		"url":       ".url",
		"snippet":   ".snippet",
		"thumbnail": ".thumbnail",
	}
	if fm, ok := settings["field_mapping"].(map[string]interface{}); ok {
		for k, v := range fm {
			if s, ok := v.(string); ok {
				mapping[k] = s
			}
		}
	}

	headers := map[string]string{}
	if h, ok := settings["headers"].(map[string]interface{}); ok {
		for k, v := range h {
			if s, ok := v.(string); ok {
				headers[k] = s
			}
		}
	}

	var apiKey string
	if cfg.APIKeyEnv != "" {
		apiKey = os.Getenv(cfg.APIKeyEnv)
	}

	timeout := 15 * time.Second
	if cfg.Timeout != "" {
		if d, err := time.ParseDuration(cfg.Timeout); err == nil && d > 0 {
			timeout = d
		}
	}

	return &Driver{
		cfg:         cfg,
		client:      &http.Client{Transport: drivers.SharedClient.Transport, Timeout: timeout},
		apiKey:      apiKey,
		endpoint:    endpoint,
		results:     resultsPath,
		urlTemplate: urlTemplate,
		mapping:     mapping,
		headers:     headers,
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
	req.Header.Set("Accept", "application/json")
	for k, v := range d.headers {
		req.Header.Set(k, v)
	}
	if d.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+d.apiKey)
	}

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

	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}

	items := drivers.ArrayFromMap(raw, d.results)
	if len(items) == 0 {
		return nil, drivers.ErrNoResults
	}

	limit := d.cfg.ResultLimit
	if limit <= 0 {
		limit = 10
	}
	if len(items) > limit {
		items = items[:limit]
	}

	results := drivers.ModelsFromItems(items, d.cfg.Name, d.mapping)
	if d.urlTemplate != "" {
		for i := range results {
			u := results[i].URL
			if u != "" && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
				results[i].URL = fmt.Sprintf(d.urlTemplate, u)
			}
		}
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
