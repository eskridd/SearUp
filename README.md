<p align="center">
  <img src="assets/magnifying_glass.svg" alt="SearUp" width="64" />
</p>

<p align="center">
  <strong>Privacy-respecting, self-hosted metasearch engine</strong>
</p>

<p align="center">
  <a href="https://github.com/eskridd/SearUp/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/eskridd/SearUp/actions/workflows/ci.yml/badge.svg" /></a>
  <a href="https://github.com/eskridd/SearUp/releases"><img alt="Release" src="https://img.shields.io/github/v/release/eskridd/SearUp" /></a>
  <a href="https://github.com/eskridd/SearUp/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue" /></a>
</p>

> **No AI.** Pure web results. Zero tracking. Zero ads. No AI features, LLM summaries, or AI-generated code.

SearUp sends your query to multiple search engines at once, deduplicates and ranks the results, and renders them in a minimal web interface. It runs on your own hardware, keeps no search history, and needs no account.

## Quick start

```sh
docker run -p 8080:8080 ghcr.io/eskridd/searup:latest
```

Or build from source (Go 1.27+):

```sh
git clone https://github.com/eskridd/SearUp.git
cd SearUp
CGO_ENABLED=0 go build -o searup ./cmd/searup
./searup
```

Open `http://localhost:8080`.

## Features

- Concurrent fan-out to 17+ engines with soft (1.5s) and hard (4s) deadlines
- Five generic drivers: `json_api`, `html_css`, `rss_atom`, `mediawiki`, `opensearch`
- Bang shortcuts: `!ddg`, `!w`, `!hn`, `!arch`, `!gentoo`, `!nixos`, and more
- In-memory TTL cache (5 min, 500 entries)
- Wikipedia/Wikidata infobox sidebar on results
- Responsive image grid for image searches
- Dark and light themes
- Single static binary, scratch Docker image
- Strict CSP, rate limiting, trusted proxy support

## Configuration

Engines are defined in [`config/engines.yaml`](config/engines.yaml). Override at runtime:

| Variable | Default | Description |
| --- | --- | --- |
| `SEARUP_PORT` | 8080 | Listen port |
| `SEARUP_TIMEOUT` | 8s | Overall query timeout |
| `SEARUP_SECRET_KEY` | | Optional secret key |
| `SEARUP_TRUSTED_PROXIES` | | Trusted proxy IPs or CIDRs |

CLI flags: `-config`, `-addr`, `-trusted-proxies`, `-healthcheck`, `-version`.

## Documentation

- [Docs site](https://eskridd.github.io/SearUp/)
- [Configuration reference](docs/configuration.md)
- [HTTP API](docs/api.md)
- [Security](docs/security.md)
- [Performance](docs/performance.md)
- [Troubleshooting](docs/troubleshooting.md)

## Mirrors

Codeberg and Tangled are read-only mirrors. Issues and PRs go to GitHub only.

- GitHub: https://github.com/eskridd/SearUp
- Codeberg: https://codeberg.org/vfz/SearUp
- Tangled: https://tangled.org/rage.tngl.sh/SearUp

## License

MIT