package drivers

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eskridd/SearUp/internal/engine"
	"github.com/eskridd/SearUp/internal/models"
)

type Factory func(cfg Config) (engine.Engine, error)

var (
	registryMu sync.RWMutex
	factories  = map[string]Factory{}
)

func Register(name string, factory Factory) {
	registryMu.Lock()
	defer registryMu.Unlock()
	factories[name] = factory
}

func Create(name string, cfg Config) (engine.Engine, error) {
	registryMu.RLock()
	factory, ok := factories[name]
	registryMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown driver %q", name)
	}
	return factory(cfg)
}

type Config struct {
	Name        string
	Driver      string
	Category    string
	Bang        string
	BaseURL     string
	QueryParam  string
	ResultLimit int
	Timeout     string
	Weight      float64
	Enabled     bool
	APIKeyEnv   string
	Settings    map[string]interface{}
}

var ErrNoResults = errors.New("no results")

const userAgent = "SearUp/1.0 (+self-hosted metasearch)"

var sharedTransport = &http.Transport{
	MaxIdleConns:          100,
	MaxIdleConnsPerHost:   32,
	MaxConnsPerHost:       32,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ResponseHeaderTimeout: 10 * time.Second,
	ForceAttemptHTTP2:     true,
}

var SharedClient = &http.Client{
	Transport: sharedTransport,
}

func UserAgent() string { return userAgent }

func ExpandURL(template, query string, limit int) string {
	result := strings.ReplaceAll(template, "{query}", url.QueryEscape(query))
	result = strings.ReplaceAll(result, "{limit}", strconv.Itoa(limit))
	return result
}

var htmlTagRe = regexp.MustCompile(`</?[a-zA-Z!][^>]*>`)

// StripHTML removes HTML tags and unescapes HTML entities.
func StripHTML(s string) string {
	return html.UnescapeString(htmlTagRe.ReplaceAllString(s, ""))
}

func rawFieldFromMap(data map[string]interface{}, path string) string {
	if data == nil || path == "" {
		return ""
	}
	parts := strings.Split(strings.TrimPrefix(path, "."), ".")
	var current interface{} = data
	for _, part := range parts {
		m, ok := current.(map[string]interface{})
		if !ok {
			return ""
		}
		current = m[part]
	}
	switch v := current.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", v)
	}
}

func FieldFromMap(data map[string]interface{}, path string) string {
	return html.UnescapeString(rawFieldFromMap(data, path))
}

func ArrayFromMap(data map[string]interface{}, path string) []interface{} {
	if data == nil || path == "" {
		return nil
	}
	parts := strings.Split(strings.TrimPrefix(path, "."), ".")
	var current interface{} = data
	for _, part := range parts {
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}
		current = m[part]
	}
	arr, ok := current.([]interface{})
	if !ok {
		return nil
	}
	return arr
}

func ModelsFromItems(items []interface{}, name string, mapping map[string]string) []models.SearchResult {
	results := make([]models.SearchResult, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		title := strings.TrimSpace(StripHTML(rawFieldFromMap(m, mapping["title"])))
		if title == "" {
			continue
		}
		results = append(results, models.SearchResult{
			Title:   title,
			URL:     FieldFromMap(m, mapping["url"]),
			Snippet: strings.TrimSpace(StripHTML(rawFieldFromMap(m, mapping["snippet"]))),
			Engine:  name,
			Thumbnail: func() string {
				t := FieldFromMap(m, mapping["thumbnail"])
				if t != "" {
					return t
				}
				u := FieldFromMap(m, mapping["url"])
				lower := strings.ToLower(u)
				if strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") || strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".gif") || strings.HasSuffix(lower, ".webp") {
					return u
				}
				return ""
			}(),
		})
	}
	return results
}
