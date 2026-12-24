# SearUp Documentation

SearUp is a self-hosted metasearch engine written in Go. It fans out queries to multiple search engines concurrently, cleans and deduplicates results, and serves a fast HTML interface protected by a strict Content Security Policy.

## Table of contents

- [Architecture](#architecture)
- [Quick start](#quick-start)
- [Configuration](configuration.md)
- [API reference](api.md)
- [Security](security.md)
- [Performance tuning](performance.md)
- [Troubleshooting](troubleshooting.md)
- [Mirroring](mirroring.md)
- [Nix packaging](nix.md)

## Architecture

### Request flow

1. HTTP server receives `GET /search?q=...` (with optional `categories`).
2. `parseBang` extracts any leading `!bang` shortcut; `selectEngines` picks the matching enabled engine(s).
3. `engine.RunAll` checks the in-memory TTL cache, then fans out concurrently to selected engines with per-engine timeouts and soft/hard deadlines.
4. Drivers clean results (unwrap DuckDuckGo `uddg` redirects, expand `url_template` IDs, strip HTML tags, unescape HTML entities).
5. `RunAll` deduplicates by normalized URL, truncates snippets safely on a word boundary (~220 runes with `…`), sorts by configured engine weight, and caches the response.
6. For general searches with a Wikipedia/Wikidata result, the server fetches a Wikipedia intro extract and thumbnail for the sidebar infobox.
7. The HTML template renders with strict security headers and external static assets (`/static/style.css`, `/static/theme.js`).

### Packages

| Package | Responsibility |
| --- | --- |
| `cmd/searup` | Entrypoint, driver registration, engine construction, CLI flags, graceful shutdown |
| `internal/config` | YAML config loader, validation, env overrides, category/bang lookup |
| `internal/engine` | `Engine` interface, `RunAll` concurrency/deadlines, TTL cache, URL dedup, ranking, snippet truncation |
| `internal/engine/drivers` | Shared HTTP transport (`MaxIdleConnsPerHost: 32`, `MaxConnsPerHost: 32`), driver factory registry, `StripHTML`, `FieldFromMap` |
| `internal/engine/drivers/*` | Five generic drivers: `json_api`, `html_css`, `rss_atom`, `mediawiki`, `opensearch` |
| `internal/models` | `SearchResult` data model |
| `internal/server` | HTTP routes, embedded templates/static assets, rate limiter, security headers, trusted proxies, Wikipedia infobox fetch |

### Drivers

| Driver | Use case | Key settings |
| --- | --- | --- |
| `json_api` | Any JSON search endpoint | `endpoint`, `results_path`, `field_mapping`, `url_template`, `headers` |
| `html_css` | HTML scraping with CSS selectors | `search_url`, `selectors`, `url_attribute` |
| `rss_atom` | RSS and Atom XML feeds | `feed_url` |
| `mediawiki` | MediaWiki search API | `api_url`, `search_limit` |
| `opensearch` | OpenSearch JSON/XML endpoints | `endpoint`, `format` |

### Concurrency, caching, and resilience

- **Deadlines:** Default overall query timeout is `8s` (`SEARUP_TIMEOUT`). `RunAll` uses a `1.5s` soft wait (with a `300ms` grace period once 3 engines return results) and a `4s` hard deadline.
- **Caching:** In-memory TTL cache (5-minute TTL, 500-entry max) keyed by query, categories, and bang.
- **Circuit breaker:** Tracks repeated `429`/`403`/`5xx` failures (3 strikes, 5-minute cooldown) in `RunWithBreaker`.

## Quick start

### From source (Go 1.27+)

```sh
git clone https://github.com/eskridd/SearUp.git
cd SearUp
CGO_ENABLED=0 go build -o searup ./cmd/searup
./searup
```

### Docker

```sh
docker run -p 8080:8080 ghcr.io/eskridd/searup:latest
```

### Docker Compose

```yaml
services:
  searup:
    image: ghcr.io/eskridd/searup:latest
    ports:
      - "8080:8080"
    environment:
      - SEARUP_PORT=8080
    restart: unless-stopped
```

Open `http://localhost:8080` in your browser.

## Self-hosting notes

- No database required; all state is in memory.
- No admin panel; edit `config/engines.yaml` and restart.
- Health check endpoint: `GET /healthz` returns `{"status":"ok"}`.
- Minimal vanilla JS (`/static/theme.js`) handles theme switching and safe DOM snippet highlighting under `script-src 'self'`.

## Links

- GitHub: https://github.com/eskridd/SearUp
- Codeberg mirror: https://codeberg.org/vfz/SearUp
- Tangled mirror: https://tangled.org/rage.tngl.sh/SearUp
- Docs site: https://eskridd.github.io/SearUp/
- License: MIT
