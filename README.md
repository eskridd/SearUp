<p align="center">
  <img src="assets/magnifying_glass.svg" alt="SearUp" width="64" />
</p>

<p align="center">
  <strong>Privacy-respecting, self-hosted metasearch engine</strong>
</p>

<p align="center">
  <a href="https://github.com/eskridd/SearUp/releases"><img alt="Release" src="https://img.shields.io/github/v/release/eskridd/SearUp?style=flat-square" /></a>
  <a href="https://github.com/eskridd/SearUp/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/eskridd/SearUp/ci.yml?branch=main&label=CI&style=flat-square" /></a>
  <a href="https://github.com/eskridd/SearUp/actions/workflows/docker.yml"><img alt="Docker" src="https://img.shields.io/github/actions/workflow/status/eskridd/SearUp/docker.yml?branch=main&label=Docker&style=flat-square" /></a>
  <a href="https://github.com/eskridd/SearUp/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/github/license/eskridd/SearUp?style=flat-square" /></a>
  <img alt="Go Version" src="https://img.shields.io/github/go-mod/go-version/eskridd/SearUp?style=flat-square" />
  <a href="https://github.com/eskridd/SearUp/pkgs/container/searup"><img alt="GHCR" src="https://img.shields.io/badge/ghcr.io-eskridd%2FSearUp-blue?logo=docker&logoColor=white&style=flat-square" /></a>
</p>

> No AI. Pure web results. Zero tracking. Zero ads.

**Status:** Stable. Not actively developed day-to-day; maintained as needed.

SearUp sends your query to multiple search engines at once, deduplicates and ranks the results, and renders them in a minimal web interface. Runs on your own hardware, keeps no search history, needs no account.

## Install

- **Docker Compose:** `docker compose up -d` (see `docker-compose.yml`)
- **Docker:** `docker run -p 8080:8080 ghcr.io/eskridd/searup:latest`
- **Nix/NixOS:** `nix run github:eskridd/SearUp` or use `nixosModules.default`
- **Arch:** build from `packaging/arch/PKGBUILD`
- **Debian/Ubuntu:** `nfpm` config in `packaging/deb/nfpm.yaml`
- **Fedora/RHEL:** use the nfpm rpm target
- **Alpine/Gentoo (OpenRC):** `packaging/openrc/searup.initd`
- **Gentoo (Portage):** `packaging/gentoo/searup-9999.ebuild`
- **Windows:** download `.exe` from GitHub Releases, or `go install github.com/eskridd/SearUp/cmd/searup@latest`
- **Build from source:** Go 1.23+, `CGO_ENABLED=0 go build -o searup ./cmd/searup`

Open `http://localhost:8080`.

### Supported packaging

| Platform | Method |
| --- | --- |
| Docker Compose | `docker compose up -d` |
| Nix / NixOS | flake (`nix run github:eskridd/SearUp`) |
| Arch Linux | `packaging/arch/PKGBUILD` |
| Gentoo / OpenRC | `packaging/gentoo/searup-9999.ebuild`, `packaging/openrc/searup.initd` |
| Debian / Ubuntu | `packaging/deb/nfpm.yaml` |
| Alpine | OpenRC init script |
| Linux (systemd) | `packaging/systemd/searup.service` |
| Windows (amd64) | GitHub Releases `.exe` |

<!-- Repology (enable once published to AUR/nixpkgs/etc.):
[![Packaging status](https://repology.org/badge/vertical-allrepos/searup.svg)](https://repology.org/project/searup/versions) -->

## Features

- Concurrent fan-out to 17+ engines with 1.5s soft / 4s hard deadlines
- Consensus ranking with merged engine badges
- Five generic drivers: `json_api`, `html_css`, `rss_atom`, `mediawiki`, `opensearch`
- Bang shortcuts: `!ddg`, `!w`, `!hn`, `!arch`, `!gentoo`, `!nixos`, and more
- In-memory TTL cache (5 min, 500 entries)
- Wikipedia/Wikidata infobox sidebar on results
- Responsive image grid for image searches
- Dark and light themes, autocomplete, pagination, instant-answer calculator
- Single static binary, Docker image
- Strict CSP (`script-src 'self'`), rate limiting, trusted proxy support
- OpenSearch descriptor, PWA manifest, `/metrics`, `/healthz`, `/robots.txt`

## Configuration

Engines are defined in `config/engines.yaml`. Override at runtime:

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

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [AI_POLICY.md](AI_POLICY.md).

## Mirrors

Codeberg and Tangled are read-only mirrors. Issues and PRs go to GitHub only.

- GitHub: https://github.com/eskridd/SearUp
- Codeberg: https://codeberg.org/vfz/SearUp
- Tangled: https://tangled.org/rage.tngl.sh/SearUp