# Searup

Privacy-respecting, self-hosted metasearch engine

<p align="center">
  <img src="https://upload.wikimedia.org/wikipedia/commons/thumb/5/55/Magnifying_glass_01.svg/128px-Magnifying_glass_01.svg.png" alt="SearUp magnifying glass" width="96" />
</p>

> **NO AI </> 100% Human-Written Code**
> SearUp does not use, integrate, or ship any AI features, LLM summaries, or AI-generated code. Pure web results, zero tracking, zero ads, no AI.

<p align="center">
  <img alt="Status: Early Development" src="https://img.shields.io/badge/status-early%20development-orange" />
  <a href="https://github.com/eskridd/SearUp/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/eskridd/SearUp/actions/workflows/ci.yml/badge.svg" /></a>
  <a href="https://github.com/eskridd/SearUp/releases"><img alt="Release" src="https://img.shields.io/github/v/release/eskridd/SearUp" /></a>
</p>

Searup sends your query to multiple search engines and combines the results into one page. It runs on your own hardware, keeps no search history of its own, and does not require an account.

Licensed under the [MIT License](LICENSE). Copyright (c) 2026 eskrid.

## Mirrors

Read-only mirrors. All issues, pull requests, and discussions go to GitHub only.

- Codeberg: https://codeberg.org/vfz/SearUp
- Tangled: https://tangled.org/rage.tngl.sh/SearUp
- Primary: https://github.com/eskridd/SearUp

## Configuration

- `SEARUP_TRUSTED_PROXIES` - comma-separated trusted proxy IPs/CIDRs for X-Forwarded-For handling.
- `/engines` - runtime engine status page.

## Install

- Pre-built binary: download from [GitHub Releases](https://github.com/eskridd/SearUp/releases).
- Docker: `docker run -p 8080:8080 ghcr.io/eskridd/searup:latest`

## Quick start

### From source

Go 1.22 or newer is required.

```sh
go run ./cmd/searup
```

The server listens on `:8080` by default. Override with the `-addr` flag or the `SEARUP_PORT` environment variable:

```sh
SEARUP_PORT=9099 go run ./cmd/searup -addr 0.0.0.0:9099
```

### With Docker Compose

```sh
docker compose up
```

The engine configuration lives in `config/engines.yaml` and can be overridden with environment variables (`SEARUP_PORT`, `SEARUP_TIMEOUT`, `SEARUP_SECRET_KEY`). Open `http://localhost:8080` to search.

## Contributing

Issues and pull requests go on GitHub. Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open one.
