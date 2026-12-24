# API Reference

SearUp exposes a small set of HTTP endpoints serving HTML or JSON.

## Endpoints

### `GET /`

Homepage with the search bar, enabled-engine picker, and category chips.

### `GET /search`

Run a metasearch query.

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `q` | string | Yes | Search query (max 500 bytes). Prefix with `!bang` (e.g. `!w golang`) to query a single engine. Empty queries redirect (`303`) to `/`. |
| `categories` | string | No | Comma-separated categories (e.g. `images`, `it`, `science`, `dictionaries`, `books`, `music`, `social_media`). When omitted, searches `general` engines. |
| `format` | string | No | Set to `json` for JSON results instead of HTML. |

Examples:

```sh
curl "http://localhost:8080/search?q=golang+concurrency"
curl "http://localhost:8080/search?q=golang&categories=it"
curl "http://localhost:8080/search?q=golang&format=json"
```

JSON response shape (`format=json`):

```json
{
  "query": "golang",
  "results": [
    {
      "Title": "The Go Programming Language",
      "URL": "https://go.dev/",
      "Snippet": "Go is an open source programming language...",
      "Engine": "duckduckgo",
      "Score": 0,
      "Thumbnail": ""
    }
  ],
  "failures": [],
  "elapsed_ms": 420,
  "has_results": true
}
```

### `GET /engines`

HTML directory of all configured engines (name, bang, category, driver, enabled/disabled status).

- Pass `?format=json` to receive a summary count:
  ```json
  {"engines": 20}
  ```

### `GET /healthz`

Returns `200 OK` with:

```json
{"status":"ok"}
```

### `GET /static/*` and `GET /favicon.svg`

Embedded static assets (`style.css`, `theme.js`, `logo.svg`, `favicon.svg`).
