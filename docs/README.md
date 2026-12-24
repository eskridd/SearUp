# SearUp Documentation

SearUp is a self-hosted metasearch engine written in Go. It queries multiple upstream search engines in parallel, cleans and deduplicates results, and serves an HTML interface protected by a strict Content Security Policy.

## Contents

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

1. The HTTP server receives `GET /search?q=...` with an optional `categories` parameter.
2. `parseBang` extracts any leading `!bang` shortcut and `selectEngines` picks matching enabled engines.
3. `engine.RunAll` checks the in-memory TTL cache, then runs selected engines concurrently with per-engine timeouts and soft and hard deadlines.
4. Drivers clean results by unwrapping DuckDuckGo `uddg` redirects, expanding `url_template` values, stripping HTML tags, and unescaping HTML entities.
5. `RunAll` deduplicates by normalized URL, truncates snippets safely on a word boundary near 220 runes, sorts by engine weight, and stores the response in memory.
6. When a general search contains a Wikipedia or Wikidata result, the server fetches a Wikipedia intro extract and thumbnail for the sidebar infobox.
7. Templates render with strict security headers and external static assets (`/static/style.css` and `/static/theme.js`).

### Packages

| Package | Responsibility |
| --- | --- |
| `cmd/searup` | Entrypoint, driver registration, engine construction, CLI flags, graceful shutdown |
| `internal/config` | YAML config loader, validation, environment overrides, category and bang lookup |
| `internal/engine` | `Engine` interface, `RunAll` concurrency and deadlines, TTL cache, URL dedup, ranking, snippet truncation |
| `internal/engine/drivers` | Shared HTTP transport (`MaxIdleConnsPerHost` 32, `MaxConnsPerHost` 32), driver factory registry, `StripHTML`, `FieldFromMap` |
| `internal/engine/drivers/*` | Five generic drivers (`json_api`, `html_css`, `rss_atom`, `mediawiki`, `opensearch`) |
| `internal/models` | `SearchResult` data model |
| `internal/server` | HTTP routes, embedded templates and static assets, rate limiter, security headers, trusted proxies, Wikipedia infobox fetch |

### Drivers

| Driver | Use case | Key settings |
| --- | --- | --- |
| `json_api` | Any JSON search endpoint | `endpoint`, `results_path`, `field_mapping`, `url_template`, `headers` |
| `html_css` | HTML scraping with CSS selectors | `search_url`, `selectors`, `url_attribute` |
| `rss_atom` | RSS and Atom XML feeds | `feed_url` |
| `mediawiki` | MediaWiki search API | `api_url`, `search_limit` |
| `opensearch` | OpenSearch JSON and XML endpoints | `endpoint`, `format` |

### Concurrency, caching, and resilience

- The default overall query timeout is `8s` (`SEARUP_TIMEOUT`). `RunAll` uses a `1.5s` soft wait (with a `300ms` grace period after 3 engines respond) and a `4s` hard deadline.
- An in-memory TTL cache stores up to 500 entries for 5 minutes, keyed by query, categories, and bang.
- A circuit breaker in `RunWithBreaker` tracks repeated `429`, `403`, and `5xx` failures with 3 strikes and a 5-minute cooldown.

## Quick start

### From source (Go 1.27 or newer)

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

Open `http://localhost:8080` in a browser.

## Self-hosting notes

- No database is required because all state stays in memory.
- There is no admin panel. Edit `config/engines.yaml` and restart.
- `GET /healthz` returns `{"status":"ok"}`.
- Minimal vanilla JavaScript in `/static/theme.js` handles theme switching and DOM-safe snippet highlighting under `script-src 'self'`.

## Links

- GitHub https://github.com/eskridd/SearUp
- Codeberg mirror https://codeberg.org/vfz/SearUp
- Tangled mirror https://tangled.org/rage.tngl.sh/searup
- Docs site https://eskridd.github.io/SearUp/
- License MIT
