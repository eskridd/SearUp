# Security

## Security headers

Every HTTP response sends these headers.

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Content-Security-Policy: default-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline'; script-src 'self'`
- `Permissions-Policy: geolocation=(), microphone=(), camera=()`

### Script and image policy

- `script-src 'self'` blocks inline `<script>` blocks and inline event handlers such as `onclick`. Theme switching and snippet highlighting live in `/static/theme.js`.
- `img-src 'self' data: https:` allows external HTTPS image thumbnails (such as Openverse results and Wikipedia infobox thumbnails) while blocking insecure HTTP image loads. External `<img>` elements set `referrerpolicy="no-referrer"` so search query URLs do not leak to image hosts.
- Query matches are highlighted with `document.createTextNode` and `<mark>` elements rather than `innerHTML`.

## Rate limiting

A per-IP rate limiter allows 60 requests per minute per client IP. Going over that limit returns HTTP `429 Too Many Requests`.

## Trusted proxies

By default, SearUp uses the direct TCP remote address as the client IP. Behind a reverse proxy such as nginx, Caddy, or Traefik, set `SEARUP_TRUSTED_PROXIES` to a comma-separated list of proxy IPs or CIDRs.

```sh
SEARUP_TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8 ./searup
```

You can pass the same value as a CLI flag.

```sh
./searup -trusted-proxies "127.0.0.1,10.0.0.0/8"
```

`X-Forwarded-For` and `X-Real-IP` are honored only when the immediate peer matches a trusted proxy.

## Secrets and API keys

- `SEARUP_SECRET_KEY` holds an optional secret key from config or environment.
- Engine API keys are read from the environment variable named in each engine's `api_key_env` field and are never logged.

## Disclosure

Report vulnerabilities privately through GitHub Security Advisories. See `SECURITY.md` in the repository root.
