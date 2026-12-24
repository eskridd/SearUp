# Configuration

## Where settings live

Settings are managed in three places.

- `config/engines.yaml` is the main file. It defines every engine, category, bang shortcut, weight, timeout, and per-engine settings.
- Environment variables override the YAML at runtime. `SEARUP_PORT`, `SEARUP_TIMEOUT`, `SEARUP_SECRET_KEY`, `SEARUP_TRUSTED_PROXIES`.
- CLI flags when starting the binary. `-config`, `-addr`, `-trusted-proxies`, `-healthcheck`, `-version`.

There is no database and no admin panel. Edit the YAML, restart, done.

## Engine catalog

Each entry in `config/engines.yaml` describes one engine.

```yaml
- name: "duckduckgo"
  driver: "html_css"
  category: "general"
  bang: "!ddg"
  base_url: "https://html.duckduckgo.com/html/"
  query_param: "q"
  timeout: "5s"
  result_limit: 10
  weight: 1.0
  enabled: true
  settings:
    search_url: "https://html.duckduckgo.com/html/?q={query}"
    selectors:
      container: ".result"
      title: ".result__a"
      url: ".result__a"
      snippet: ".result__snippet"
    url_attribute: "href"
```

Fields:

- `name` unique engine name.
- `driver` one of `json_api`, `html_css`, `rss_atom`, `mediawiki`, `opensearch`.
- `category` one of general, images, videos, news, music, files, it, science, social_media, maps, dictionaries, books.
- `bang` shortcut like `!ddg`. Leave empty for none.
- `base_url` informational base URL.
- `query_param` query string parameter name. Defaults to `q`.
- `timeout` per-engine timeout. Defaults to `5s`.
- `result_limit` max results per engine. Defaults to 10.
- `weight` ranking weight. Higher ranks above lower on general queries.
- `enabled` whether the engine is active.
- `disabled` marks rate-limited or API-key engines. Forces `enabled: false`.
- `api_key_env` environment variable name holding an API key.
- `settings` driver-specific configuration.

## Adding a custom engine

No Go code is needed for most cases. Pick a driver, add an entry, restart.

### json_api

For any JSON endpoint.

```yaml
- name: "myengine"
  driver: "json_api"
  category: "general"
  bang: "!me"
  base_url: "https://example.com/"
  query_param: "q"
  timeout: "5s"
  result_limit: 10
  weight: 0.5
  enabled: true
  settings:
    endpoint: "https://example.com/search?q={query}&limit={limit}"
    results_path: ".results"
    field_mapping:
      title: ".title"
      url: ".url"
      snippet: ".description"
      thumbnail: ".thumb"
```

Placeholders `{query}` and `{limit}` are replaced at runtime.

### html_css

For scraping an HTML page.

```yaml
- name: "myengine"
  driver: "html_css"
  category: "general"
  bang: "!me"
  base_url: "https://example.com/"
  query_param: "q"
  timeout: "5s"
  result_limit: 10
  weight: 0.5
  enabled: true
  settings:
    search_url: "https://example.com/search?q={query}"
    selectors:
      container: ".result"
      title: "h3 a"
      url: "h3 a"
      snippet: ".snippet"
      thumbnail: "img"
    url_attribute: "href"
```

### rss_atom

For RSS or Atom feeds.

```yaml
- name: "myfeed"
  driver: "rss_atom"
  category: "news"
  bang: "!feed"
  base_url: "https://example.com/"
  query_param: "q"
  timeout: "5s"
  result_limit: 10
  weight: 0.5
  enabled: true
  settings:
    feed_url: "https://example.com/feed?q={query}"
```

### mediawiki

For MediaWiki search.

```yaml
- name: "mywiki"
  driver: "mediawiki"
  category: "general"
  bang: "!wiki"
  base_url: "https://example.org/"
  query_param: "search"
  timeout: "5s"
  result_limit: 10
  weight: 0.5
  enabled: true
  settings:
    api_url: "https://example.org/w/api.php"
    search_limit: 10
```

### opensearch

For OpenSearch description documents.

```yaml
- name: "myopensearch"
  driver: "opensearch"
  category: "general"
  bang: "!os"
  base_url: "https://example.com/"
  query_param: "q"
  timeout: "5s"
  result_limit: 10
  weight: 0.5
  enabled: true
  settings:
    description_url: "https://example.com/opensearch.xml"
```

## Adding a new driver

If none of the five generic drivers fit, add a Go file under `internal/engine/drivers/` and register it in `cmd/searup/main.go`. Follow the existing driver pattern: implement `engine.Engine` with `Name()` and `Search(ctx, query)`.

## Engine status page

Open `/engines` in the browser. It shows name, bang, category, driver, status, average latency, and success/error counts. Add `?format=json` for machine-readable output.

## Environment variables

- `SEARUP_PORT` overrides the listen port.
- `SEARUP_TIMEOUT` overrides the overall query timeout.
- `SEARUP_SECRET_KEY` sets the secret key.
- `SEARUP_TRUSTED_PROXIES` comma-separated trusted proxy IPs or CIDRs. When set, `X-Forwarded-For` and `X-Real-IP` are honored only from those proxies.

## CLI flags

- `-config` path to engine config YAML. Default `config/engines.yaml`.
- `-addr` address to listen on. Default empty, uses port.
- `-trusted-proxies` comma-separated trusted proxy IPs or CIDRs.
- `-healthcheck` check the listening port and exit.
- `-version` print version and exit.
