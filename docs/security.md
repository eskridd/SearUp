# Security

## Security headers

Every response includes:

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Referrer-Policy: no-referrer`
- `Content-Security-Policy: default-src 'self'`

## Rate limiting

A per-IP rate limiter protects the search endpoint. Exceeding the limit returns HTTP 429.

## Trusted proxies

By default, SearUp uses the direct connection IP. If you run behind a reverse proxy, set `SEARUP_TRUSTED_PROXIES` to a comma-separated list of proxy IPs or CIDRs. Only requests from those proxies honor `X-Forwarded-For` and `X-Real-IP`.

    SEARUP_TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8 ./searup

Or via CLI flag:

    ./searup -trusted-proxies "127.0.0.1,10.0.0.0/8"

## Secrets

- `SEARUP_SECRET_KEY` sets an optional secret key for session signing. Leave empty if unused.
- API keys for engines are read from environment variables named in `api_key_env`. They are never logged.

## Best practices for self-hosting

- Run behind a reverse proxy (nginx, Caddy, Traefik) with TLS.
- Set `SEARUP_TRUSTED_PROXIES` to your proxy's IP.
- Keep the binary updated via GitHub Releases or Dependabot.
- Review `config/engines.yaml` before enabling disabled engines, as some may require API keys or have rate limits.
EOF