# Documentation

- [Configuration](configuration.md) - settings, engine catalog, custom engines, env vars, CLI flags.
- [Mirroring](mirroring.md) - Codeberg and Tangled mirror setup.

## Architecture overview

Go backend with generic engine drivers (json_api, html_css, rss_atom, mediawiki, opensearch), a YAML engine catalog, and a zero-JS HTML UI.

## Self-hosting guide

Run `go run ./cmd/searup` or `docker run -p 8080:8080 ghcr.io/eskridd/searup:latest`. See [Configuration](configuration.md) for environment variables and flags.

## Engine coverage and limitations

16 engines across general, images, videos, news, music, files, it, science, social_media, maps, dictionaries, and books. Some engines are disabled by default due to rate limiting or API key requirements.