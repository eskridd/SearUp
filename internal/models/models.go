package models

import "time"

type SearchResult struct {
	Title     string   `json:"title"`
	URL       string   `json:"url"`
	Snippet   string   `json:"snippet"`
	Engine    string   `json:"engine"`
	Engines   []string `json:"engines,omitempty"`
	Score     float64  `json:"score,omitempty"`
	Thumbnail string   `json:"thumbnail,omitempty"`
}

type SearchResponse struct {
	Query      string         `json:"query"`
	Results    []SearchResult `json:"results"`
	Failures   []string       `json:"failures,omitempty"`
	Elapsed    time.Duration  `json:"elapsed"`
	HasResults bool           `json:"has_results"`
}
