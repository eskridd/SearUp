package server

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eskridd/SearUp/internal/config"
	"github.com/eskridd/SearUp/internal/engine"
	"github.com/eskridd/SearUp/internal/models"
)

//go:embed web/templates/*.html web/static/*
var webFS embed.FS

type Server struct {
	cfg            config.Config
	engines        []engine.Engine
	templates      *template.Template
	log            *slog.Logger
	trustedProxies []string
}

func New(cfg config.Config, engines []engine.Engine, log *slog.Logger) (*Server, error) {
	tmpl, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	}).ParseFS(webFS, "web/templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	var proxies []string
	if cfg.TrustedProxies != "" {
		for _, p := range strings.Split(cfg.TrustedProxies, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				proxies = append(proxies, p)
			}
		}
	}
	return &Server{cfg: cfg, engines: engines, templates: tmpl, log: log, trustedProxies: proxies}, nil
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /search", s.handleSearch)
	mux.HandleFunc("GET /suggest", s.handleSuggest)
	mux.HandleFunc("GET /engines", s.handleEngines)
	mux.HandleFunc("GET /preferences", s.handlePreferences)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /metrics", s.handleMetrics)
	mux.HandleFunc("GET /favicon.svg", s.handleFavicon)
	mux.HandleFunc("GET /favicon.ico", s.handleFavicon)
	mux.HandleFunc("GET /img", s.handleImageProxy)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub()))))
	mux.HandleFunc("/", s.handleNotFound)

	return s.logRequests(s.recoverer(s.securityHeaders(s.rateLimit(s.gzip(mux)))))
}

type searchView struct {
	Query            string
	Bang             string
	Results          []models.SearchResult
	Failures         []string
	HasResults       bool
	Error            string
	Elapsed          time.Duration
	ElapsedStr       string
	Engines          []string
	Categories       []string
	Selected         string
	InfoboxTitle     string
	InfoboxExtract   string
	InfoboxURL       string
	InfoboxThumbnail string
	InfoboxEngine    string
	InstantAnswer    string
	Page             int
	PerPage          int
	TotalPages       int
}
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	count   int
	resetAt time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: make(map[string]*bucket)}
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	b, ok := rl.buckets[ip]
	if !ok || now.After(b.resetAt) {
		rl.buckets[ip] = &bucket{count: 1, resetAt: now.Add(time.Minute)}
		return true
	}
	if b.count >= 60 {
		return false
	}
	b.count++
	return true
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline'; script-src 'self'")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) clientIP(r *http.Request) string {
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	if !s.isTrustedProxy(ip) {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			candidate := strings.TrimSpace(parts[i])
			if candidate == "" {
				continue
			}
			if !s.isTrustedProxy(candidate) {
				return candidate
			}
		}
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	return ip
}

func (s *Server) isTrustedProxy(ip string) bool {
	parsed := net.ParseIP(ip)
	for _, t := range s.trustedProxies {
		if strings.Contains(t, "/") {
			_, cidr, err := net.ParseCIDR(t)
			if err == nil && cidr.Contains(parsed) {
				return true
			}
		} else {
			if net.ParseIP(t).Equal(parsed) {
				return true
			}
		}
	}
	return false
}

func (s *Server) rateLimit(next http.Handler) http.Handler {
	rl := newRateLimiter()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := s.clientIP(r)
		if !rl.allow(ip) {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type engineRow struct {
	Name       string
	Bang       string
	Category   string
	Driver     string
	Status     string
	AvgLatency int64
	Successes  int64
	Errors     int64
}

func (s *Server) handleEngines(w http.ResponseWriter, r *http.Request) {
	rows := make([]engineRow, 0, len(s.cfg.Engines))
	for _, e := range s.cfg.Engines {
		status := "disabled"
		if e.Enabled {
			status = "healthy"
		}
		rows = append(rows, engineRow{
			Name:       e.Name,
			Bang:       e.Bang,
			Category:   e.Category,
			Driver:     e.Driver,
			Status:     status,
			AvgLatency: 0,
			Successes:  0,
			Errors:     0,
		})
	}
	if r.URL.Query().Get("format") == "json" {
		w.Header().Set("Content-Type", "application/json")
		// simple encoding
		fmt.Fprintf(w, `{"engines":%d}`, len(rows))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.templates.ExecuteTemplate(w, "engines.html", map[string]interface{}{"Engines": rows})
}

func (s *Server) handlePreferences(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.templates.ExecuteTemplate(w, "preferences.html", searchView{Engines: s.engineNames()})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "home.html", searchView{
		Engines:    s.engineNames(),
		Categories: s.cfg.Categories(),
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	rawQuery := strings.TrimSpace(r.URL.Query().Get("q"))
	if rawQuery == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if len(rawQuery) > 500 {
		s.renderError(w, r, "Query is too long. Keep it under 500 characters.", http.StatusRequestEntityTooLarge)
		return
	}

	bang, query := parseBang(rawQuery)

	categories := parseCategories(r.URL.Query().Get("categories"))

	engines := s.selectEngines(bang, query, categories)
	if len(engines) == 0 {
		s.renderError(w, r, "No search engines match your request.", http.StatusServiceUnavailable)
		return
	}

	weights := make(map[string]float64, len(s.cfg.Engines))
	for _, ec := range s.cfg.Engines {
		weights[ec.Name] = ec.Weight
	}
	response := engine.RunAll(r.Context(), engines, query, engine.Options{Budget: s.cfg.QueryTimeout, Weights: weights}, categories, bang)
	elapsedStr := fmt.Sprintf("%d ms", response.Elapsed.Milliseconds())
	if response.Elapsed >= time.Second {
		elapsedStr = fmt.Sprintf("%.2f s", response.Elapsed.Seconds())
	}
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			page = n
		}
	}
	perPage := 20
	total := len(response.Results)
	totalPages := (total + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * perPage
	end := start + perPage
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	paged := response.Results[start:end]

	ia, hasIA := instantAnswer(query)
	if !hasIA {
		q := strings.ToLower(strings.TrimSpace(query))
		if q == "ip" || q == "my ip" || q == "myip" {
			ia = s.clientIP(r)
			hasIA = true
		}
	}

	view := searchView{
		Query:   rawQuery,
		Bang:    bang,
		Results: paged,
		InstantAnswer: func() string {
			if hasIA {
				return ia
			}
			return ""
		}(),
		Failures:   response.Failures,
		HasResults: response.HasResults,
		Elapsed:    response.Elapsed,
		ElapsedStr: elapsedStr,
		Engines:    s.engineNames(),
		Categories: s.cfg.Categories(),
		Selected:   strings.Join(categories, ","),
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
	if !response.HasResults {
		if len(response.Failures) == len(engines) {
			view.Error = "No engine returned results. The search engines may be unavailable right now."
			s.renderError(w, r, view.Error, http.StatusBadGateway)
			return
		}
		view.Error = "No results found for that query."
		s.render(w, r, "results.html", view)
		return
	}

	if r.URL.Query().Get("format") == "json" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"query":       query,
			"results":     response.Results,
			"failures":    response.Failures,
			"elapsed_ms":  response.Elapsed.Milliseconds(),
			"has_results": response.HasResults,
		})
		return
	}

	// Attach Wikipedia/Wikidata infobox from the first high-confidence result.
	for _, res := range response.Results {
		if res.Engine == "wikipedia" || res.Engine == "wikidata" {
			if extract, thumb := fetchWikipediaExtract(res.Title); extract != "" {
				view.InfoboxTitle = res.Title
				view.InfoboxExtract = extract
				view.InfoboxURL = res.URL
				view.InfoboxThumbnail = thumb
				view.InfoboxEngine = res.Engine
			}
			break
		}
	}

	s.render(w, r, "results.html", view)
}

func (s *Server) handleSuggest(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
		return
	}
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequest("GET", "https://duckduckgo.com/ac/?q="+url.QueryEscape(q)+"&type=list", nil)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP searup_engines_total Number of configured engines\n")
	fmt.Fprintf(w, "# TYPE searup_engines_total gauge\n")
	fmt.Fprintf(w, "searup_engines_total %d\n", len(s.engines))
	fmt.Fprintf(w, "# HELP searup_engines_enabled Number of enabled engines\n")
	fmt.Fprintf(w, "# TYPE searup_engines_enabled gauge\n")
	fmt.Fprintf(w, "searup_engines_enabled %d\n", len(s.cfg.EnabledEngines()))
}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("User-agent: *\nDisallow: /search\nDisallow: /suggest\n"))
}

func (s *Server) handleImageProxy(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("url")
	if raw == "" {
		http.Error(w, "missing url", http.StatusBadRequest)
		return
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
			http.Error(w, "blocked", http.StatusForbidden)
			return
		}
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(raw)
	if err != nil {
		http.Error(w, "fetch failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "upstream error", http.StatusBadGateway)
		return
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" || !strings.HasPrefix(ct, "image/") {
		http.Error(w, "not an image", http.StatusUnsupportedMediaType)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	limited := io.LimitReader(resp.Body, 5*1024*1024)
	_, _ = io.Copy(w, limited)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	status := "ok"
	if len(s.engines) == 0 {
		status = "degraded"
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"%s","engines":%d}`, status, len(s.engines))
}

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	data, err := webFS.ReadFile("web/static/favicon.svg")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write(data)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	s.renderError(w, r, "Page not found.", http.StatusNotFound)
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, message string, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = s.templates.ExecuteTemplate(w, "error.html", searchView{Error: message, Engines: s.engineNames(), Categories: s.cfg.Categories()})
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, name string, data searchView) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, name, data); err != nil {
		s.log.Error("render template", "template", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func (s *Server) engineNames() []string {
	enabled := make(map[string]struct{}, len(s.cfg.Engines))
	for _, ec := range s.cfg.EnabledEngines() {
		enabled[ec.Name] = struct{}{}
	}
	names := make([]string, 0, len(s.engines))
	for _, e := range s.engines {
		if _, ok := enabled[e.Name()]; ok {
			names = append(names, e.Name())
		}
	}
	return names
}

func parseBang(query string) (string, string) {
	if strings.HasPrefix(query, "!") {
		parts := strings.SplitN(query, " ", 2)
		bang := parts[0]
		rest := ""
		if len(parts) > 1 {
			rest = strings.TrimSpace(parts[1])
		}
		return bang, rest
	}
	return "", query
}

func parseCategories(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (s *Server) selectEngines(bang, query string, categories []string) []engine.Engine {

	if bang != "" {
		ec, ok := s.cfg.LookupByBang(bang)
		if !ok {
			return nil
		}
		for _, e := range s.engines {
			if e.Name() == ec.Name {
				return []engine.Engine{e}
			}
		}
		return nil
	}

	enabled := s.cfg.EnabledEngines()

	if len(categories) > 0 {
		catSet := make(map[string]struct{}, len(categories))
		for _, c := range categories {
			catSet[c] = struct{}{}
		}
		var out []engine.Engine
		for _, ec := range enabled {
			if _, ok := catSet[ec.Category]; ok {
				for _, e := range s.engines {
					if e.Name() == ec.Name {
						out = append(out, e)
						break
					}
				}
			}
		}
		return out
	}

	// Default general scope: only fast general-category engines.
	var out []engine.Engine
	for _, ec := range enabled {
		if ec.Category == "general" {
			for _, e := range s.engines {
				if e.Name() == ec.Name {
					out = append(out, e)
					break
				}
			}
		}
	}
	return out
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.log.Error("panic", "path", r.URL.Path, "panic", recovered)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Info("request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start).String())
	})
}

func staticSub() fs.FS {
	sub, err := fs.Sub(webFS, "web/static")
	if err != nil {
		panic(err)
	}
	return sub
}

type wikiExtractResponse struct {
	Query struct {
		Pages map[string]struct {
			Title     string `json:"title"`
			Extract   string `json:"extract"`
			Thumbnail struct {
				Source string `json:"source"`
			} `json:"thumbnail"`
		} `json:"pages"`
	} `json:"query"`
}

func fetchWikipediaExtract(title string) (string, string) {
	apiURL := "https://en.wikipedia.org/w/api.php"
	params := url.Values{
		"action":      []string{"query"},
		"prop":        []string{"extracts|pageimages"},
		"exintro":     []string{"1"},
		"explaintext": []string{"1"},
		"format":      []string{"json"},
		"titles":      []string{title},
		"pithumbsize": []string{"200"},
	}
	fullURL := apiURL + "?" + params.Encode()

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return "", ""
	}
	req.Header.Set("User-Agent", "SearUp/1.0 (+self-hosted metasearch)")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", ""
	}

	var data wikiExtractResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return "", ""
	}

	for _, page := range data.Query.Pages {
		if page.Extract != "" {
			return page.Extract, page.Thumbnail.Source
		}
	}
	return "", ""
}

func (s *Server) gzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		defer gz.Close()
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		gzw := &gzipResponseWriter{ResponseWriter: w, Writer: gz}
		next.ServeHTTP(gzw, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	Writer *gzip.Writer
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	return g.Writer.Write(b)
}
