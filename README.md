<p align="center">
  <img src="https://raw.githubusercontent.com/eskridd/assets5b/main/grerfvx.gif" alt="Null's second Banner GIF" width="50%" />
</p>

<p align="center">
  <img src="assets/magnifying_glass.svg" alt="SearUp magnifying glass" width="96" />
</p>

<p align="center">
  <strong>Privacy-respecting, self-hosted metasearch engine</strong>
</p>

<p align="center">
  <a href="https://github.com/eskridd/SearUp/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/eskridd/SearUp/actions/workflows/ci.yml/badge.svg" /></a>
  <a href="https://github.com/eskridd/SearUp/releases"><img alt="Release" src="https://img.shields.io/github/v/release/eskridd/SearUp" /></a>
  <a href="LICENSE"><img alt="License MIT" src="https://img.shields.io/badge/license-MIT-blue" /></a>
</p>

SearUp queries multiple search engines at the same time, strips tracking redirects and HTML entities, removes duplicate URLs, and renders results in a self-hosted web interface protected by strict security headers. It needs no database, no accounts, and keeps no search history.

## What it does

- Runs concurrent fan-out queries across enabled engines with a 1.5s soft deadline, a 4s hard deadline, and per-engine timeouts.
- Ships 17 enabled engines across web, images, science, IT, dictionaries, books, music, and social media. Three more engines (GitHub, Google, Brave) stay disabled by default.
- Uses five generic drivers (`json_api`, `html_css`, `rss_atom`, `mediawiki`, `opensearch`).
- Unwraps DuckDuckGo `uddg` redirects, expands Wikidata Q-IDs into full wiki links, strips HTML tags, unescapes entities, normalizes URLs for deduplication, and truncates snippets safely near 220 runes on a word boundary.
- Fetches Wikipedia intro summaries and thumbnails for matching Wikipedia or Wikidata results.
- Supports bang shortcuts such as `!ddg`, `!w`, `!wd`, `!hn`, `!so`, `!arxiv`, `!arch`, `!gentoo`, and `!nixos`.
- Enforces `script-src 'self'` with no inline scripts, handles light, dark, and auto themes in `/static/theme.js`, and exposes an engine directory at `/engines`.
- Caches responses in memory for 5 minutes (up to 500 entries).
- Builds as a single static Go binary and a multi-architecture Docker image.

## Install

Download a prebuilt archive from [GitHub Releases](https://github.com/eskridd/SearUp/releases) and verify it against `checksums.txt`.

Run the published Docker image.

```sh
docker run -p 8080:8080 ghcr.io/eskridd/searup:latest
```

Build from source with Go 1.27 or newer.

```sh
git clone https://github.com/eskridd/SearUp.git
cd SearUp
CGO_ENABLED=0 go build -o searup ./cmd/searup
./searup
```

Start with Docker Compose.

```sh
docker compose up
```

Open `http://localhost:8080` to search or `http://localhost:8080/engines` to inspect configured engines.

## Configuration

Engine definitions live in [`config/engines.yaml`](config/engines.yaml). Override runtime settings with CLI flags or environment variables.

| Environment Variable | Description |
| --- | --- |
| `SEARUP_PORT` | Listen port (default `8080`) |
| `SEARUP_TIMEOUT` | Overall query timeout (default `8s`) |
| `SEARUP_SECRET_KEY` | Optional secret key |
| `SEARUP_TRUSTED_PROXIES` | Comma-separated proxy IPs or CIDRs allowed to supply `X-Forwarded-For` and `X-Real-IP` |

Available CLI flags are `-config`, `-addr`, `-trusted-proxies`, `-healthcheck`, and `-version`.

## Documentation

- [Documentation site](https://eskridd.github.io/SearUp/)
- [Overview and architecture](docs/README.md)
- [Configuration reference](docs/configuration.md)
- [HTTP API reference](docs/api.md)
- [Security](docs/security.md)

## Mirrors

Codeberg and Tangled are read-only mirrors. All issues, pull requests, and discussions belong on GitHub.

- Primary https://github.com/eskridd/SearUp
- Codeberg https://codeberg.org/vfz/SearUp
- Tangled https://tangled.org/rage.tngl.sh/SearUp

## License

Licensed under the [MIT License](LICENSE). Copyright (c) 2026 eskrid.
