<p align="center">
  <img src="assets/magnifying_glass.svg" alt="SearUp magnifying glass" width="96" />
</p>

<p align="center">
  <strong>Privacy-respecting, self-hosted metasearch engine</strong>
</p>

<p align="center">
  <a href="https://github.com/eskridd/SearUp/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/eskridd/SearUp/actions/workflows/ci.yml/badge.svg" /></a>
  <a href="https://github.com/eskridd/SearUp/releases"><img alt="Release" src="https://img.shields.io/github/v/release/eskridd/SearUp" /></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue" /></a>
</p>

SearUp queries multiple search engines concurrently, strips tracking redirects and HTML entities, deduplicates and ranks results, and renders them in a fast, self-hosted web interface with strict security headers. It requires no database, no accounts, and keeps no search history.

## Features

- **Concurrent fan-out:** Queries enabled engines in parallel with soft/hard deadlines (`1.5s` soft, `4s` hard) and per-engine timeouts.
- **17 enabled engines** across general web, images, science, IT, dictionaries, books, music, and social media (plus 3 opt-in disabled engines: GitHub, Google, Brave).
- **Five generic drivers:** `json_api`, `html_css`, `rss_atom`, `mediawiki`, `opensearch`.
- **Clean results:** DuckDuckGo redirect unwrapping (`uddg`), Wikidata Q-ID URL expansion, HTML tag stripping & entity unescaping, URL normalization/deduplication, and rune-safe snippet truncation (~220 chars).
- **Wikipedia infoboxes:** Extracts summaries and thumbnails from Wikipedia when available.
- **Bang shortcuts:** Prefix queries with `!ddg`, `!w`, `!wd`, `!hn`, `!so`, `!arxiv`, `!arch`, `!gentoo`, `!nixos`, etc.
- **Strict CSP & minimal UI:** `script-src 'self'` (no inline scripts), light/dark/auto theme toggle via `/static/theme.js`, responsive image grid, and `/engines` status directory.
- **In-memory TTL cache:** 5-minute TTL, up to 500 cached queries.
- **Single static Go binary** and minimal Docker image.

## Install

- **Pre-built binary:** Download from [GitHub Releases](https://github.com/eskridd/SearUp/releases).
- **Docker:**
  ```sh
  docker run -p 8080:8080 ghcr.io/eskridd/searup:latest
  ```
- **From source** (Go 1.27+ required):
  ```sh
  git clone https://github.com/eskridd/SearUp.git
  cd SearUp
  CGO_ENABLED=0 go build -o searup ./cmd/searup
  ./searup
  ```
- **Docker Compose:**
  ```sh
  docker compose up
  ```

Open `http://localhost:8080` to search, or `http://localhost:8080/engines` to inspect configured engines.

## Configuration

Engine definitions live in [`config/engines.yaml`](config/engines.yaml). Override runtime settings with CLI flags or environment variables:

| Environment Variable | Description |
| --- | --- |
| `SEARUP_PORT` | Listen port (default `8080`) |
| `SEARUP_TIMEOUT` | Overall query timeout (default `8s`) |
| `SEARUP_SECRET_KEY` | Optional secret key |
| `SEARUP_TRUSTED_PROXIES` | Comma-separated proxy IPs/CIDRs allowed to set `X-Forwarded-For` / `X-Real-IP` |

CLI flags: `-config`, `-addr`, `-trusted-proxies`, `-healthcheck`, `-version`.

## Documentation

- [Documentation site](https://eskridd.github.io/SearUp/)
- [Overview & Architecture](docs/README.md)
- [Configuration reference](docs/configuration.md)
- [HTTP API reference](docs/api.md)
- [Security](docs/security.md)

## Mirrors

Read-only mirrors. All issues, pull requests, and discussions go to GitHub only.

- Primary: https://github.com/eskridd/SearUp
- Codeberg: https://codeberg.org/vfz/SearUp
- Tangled: https://tangled.org/rage.tngl.sh/SearUp

## License

Licensed under the [MIT License](LICENSE). Copyright (c) 2026 eskrid.
