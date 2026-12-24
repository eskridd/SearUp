# API reference

SearUp exposes a minimal HTTP API. All responses are HTML or JSON.

## Endpoints

### GET /

Homepage. Renders the search form and category chips.

### GET /search

Perform a search.

Query parameters:

| Param | Type | Description |
| --- | --- | --- |
| q | string | Search query (required) |
| categories | string | Comma-separated categories (general, images, videos, news, music, files, it, science, social_media, maps, dictionaries, books) |
| bang | string | Bang shortcut (e.g. !ddg). Usually embedded in q. |

Response: HTML results page.

Example:

    curl "http://localhost:8080/search?q=golang+concurrency"

    curl "http://localhost:8080/search?q=golang&categories=it"

### GET /engines

Engine status page. Shows name, bang, category, driver, status, average latency, success/error counts.

Query parameters:

| Param | Type | Description |
| --- | --- | --- |
| format | string | Set to "json" for machine-readable output |

Example:

    curl "http://localhost:8080/engines?format=json"

### GET /healthz

Health check. Returns {"status":"ok"}.

### GET /static/*

Static assets (CSS, SVG). Served from embedded filesystem.

### GET /favicon.svg

Favicon.

## JSON response format (engines endpoint)

    {
      "engines": [
        {
          "name": "duckduckgo",
          "bang": "!ddg",
          "category": "general",
          "driver": "html_css",
          "enabled": true,
          "avg_latency_ms": 420,
          "success_count": 100,
          "error_count": 2
        }
      ]
    }
EOF