# SearUp Documentation

SearUp is a fast, self-hosted metasearch engine written in Go. It fans out queries to many search engines concurrently, deduplicates and ranks results, and renders a minimal, JavaScript-free HTML interface.

## Table of contents

- [Architecture](#architecture)
- [Quick start](#quick-start)
- [Configuration](configuration.md)
- [Mirroring](mirroring.md)
- [Security](security.md)
- [Performance tuning](performance.md)
- [API reference](api.md)
- [Troubleshooting](troubleshooting.md)
- [Nix packaging](nix.md)

## Architecture

### Request flow

Browser to HTTP server to bang/category parser to engine selector to RunAll (concurrent) to dedupe + rank + cache to Wikipedia infobox fetch to HTML template render.

### Components

| Package | Responsibility |
| --- | --- |
| cmd/searup | Entrypoint, driver registration, engine factory, CLI flags |
| internal/config | YAML loader, env overrides, trusted proxy parsing |
| internal/engine | Engine interface, registry, RunAll with soft/hard deadlines, TTL cache, circuit breaker, ranking, snippet truncation |
| internal/engine/drivers | Shared HTTP transport, config struct, factory registry |
| internal/engine/drivers/* | Five generic drivers: json_api, html_css, rss_atom, mediawiki, opensearch |
| internal/models | SearchResult, SearchResponse structs |
| internal/server | HTTP handlers, templates, static assets, rate limiter, security headers, trusted proxy IP handling |

### Engine drivers

| Driver | Use case | Config keys |
| --- | --- | --- |
| json_api | Any JSON endpoint | endpoint, results_path, field_mapping |
| html_css | Scraping HTML pages | search_url, selectors, url_attribute |
| rss_atom | RSS/Atom feeds | feed_url |
| mediawiki | MediaWiki search API | api_url, search_limit |
| opensearch | OpenSearch description documents | description_url |

### Concurrency model

RunAll launches one goroutine per selected engine. Each engine has its own timeout (default 5s). The overall search has a hard deadline of 4s and a soft deadline of 1.5s. After 3 engines return, a 300ms grace period begins. Results are collected via a channel and deduplicated by normalized URL.

### Caching

An in-memory TTL cache (5 minutes, 500 entries) keyed on query + categories + bangs. Cache hits skip engine fan-out entirely.

### Circuit breaker

Per-engine failure tracking. Engines that fail repeatedly are temporarily skipped to avoid wasting resources.

## Quick start

### From source

    git clone https://github.com/eskridd/SearUp.git
    cd SearUp
    go build -o searup ./cmd/searup
    ./searup

### Docker

    docker run -p 8080:8080 ghcr.io/eskridd/searup:latest

### Docker Compose

    services:
      searup:
        image: ghcr.io/eskridd/searup:latest
        ports:
          - "8080:8080"
        environment:
          - SEARUP_PORT=8080
        restart: unless-stopped

Open http://localhost:8080 in your browser.

## Self-hosting

- No database required. All state is in-memory.
- No admin panel. Edit config/engines.yaml and restart.
- Stateless: safe to run behind a reverse proxy.
- Health check: GET /healthz returns {"status":"ok"}.

## Engine coverage

16+ engines across 12 categories: general, images, videos, news, music, files, it, science, social_media, maps, dictionaries, books. Some engines are disabled by default due to rate limiting or API key requirements.

## Bang shortcuts

Prefix a query with !bang to search a single engine. Examples: !ddg golang, !w python, !hn rust. See the full list on the /engines status page.

## Category filtering

Append ?categories=it,science to the search URL, or use the category tabs on the results page. Default searches (no category) use general-category engines only.

## Links

- GitHub: https://github.com/eskridd/SearUp
- Codeberg mirror: https://codeberg.org/vfz/SearUp
- Tangled mirror: https://tangled.org/rage.tngl.sh/searup
- Docs site: https://eskridd.github.io/SearUp/
- License: MIT
EOF
Write-Host "done"