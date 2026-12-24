# Performance tuning

## Shared HTTP transport

All engines share a single `http.Transport` with:

- MaxIdleConns: 100
- MaxIdleConnsPerHost: 32
- IdleConnTimeout: 90s
- HTTP/2 enabled (ForceAttemptHTTP2)

This reuses connections across requests and engines, reducing latency on repeated queries.

## Timeouts

| Setting | Default | Description |
| --- | --- | --- |
| Per-engine timeout | 5s | Max time a single engine has to respond |
| Overall query timeout | 8s | Hard deadline for the entire search |
| Soft deadline | 1.5s | After this, grace period begins |
| Grace period | 300ms | After 3 engines return, wait this long for stragglers |

Override the overall timeout via `SEARUP_TIMEOUT` or the `query_timeout` field in engines.yaml.

## Caching

In-memory TTL cache: 5 minutes, 500 entries max. Keyed on query + categories + bangs. Disable by setting cache size to 0 (requires code change).

## Smart routing

Only engines matching the requested categories are queried. A default search (no category) uses general-category engines only, avoiding unnecessary fan-out.

## Ranking

Results are sorted by engine weight (descending), then score (descending), then title (ascending). Adjust `weight` in engines.yaml to prioritize engines.

## Snippet truncation

Snippets are truncated to 220 characters on a word boundary with an ellipsis. This keeps result cards compact.

## Concurrency

One goroutine per engine. With 16 engines, up to 16 concurrent requests. The shared transport limits connections per host to avoid overwhelming upstream servers.

## Monitoring

The `/engines` page shows per-engine average latency, success count, and error count. Use this to identify slow or failing engines.
EOF