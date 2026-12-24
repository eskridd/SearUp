# Troubleshooting

## No results returned

- Check that at least one engine is enabled in config/engines.yaml.
- Verify network connectivity from the server to upstream engines.
- Check the /engines page for error counts.
- Some engines may be blocked by anti-bot measures. Try disabling them.

## Engine timeouts

- Per-engine timeout defaults to 5s. Increase via the timeout field.
- Overall timeout defaults to 8s. Increase via SEARUP_TIMEOUT.
- Slow engines are skipped after the soft deadline (1.5s) plus 300ms grace.

## Rate limiting (HTTP 429)

- The per-IP rate limiter protects /search. Wait and retry.
- If behind a proxy, set SEARUP_TRUSTED_PROXIES so the real client IP is used.

## Trusted proxy not working

- Ensure the proxy IP is in SEARUP_TRUSTED_PROXIES.
- Use CIDR notation for ranges: 10.0.0.0/8.
- Restart after changing.

## Build failures

- Requires Go 1.23+. Check go version.
- Run go mod tidy if dependencies are missing.
- CGO_ENABLED=0 is required for static binaries.

## Docker issues

- Ensure port 8080 is not in use.
- Check logs: docker logs <container>.
- For ARM64, use the multi-arch image.

## Mirror sync failures

- Codeberg: verify CODEBERG_USER and CODEBERG_TOKEN secrets.
- Tangled: verify TANGLED_SSH_KEY secret and that the public key is added as a deploy key.
- Mirrors are read-only. Do not push directly to them.

## Nix build

- The binary may be in the nix store. Use nix-build --no-out-link or find /nix/store -name searup.
- Ensure installPhase copies the binary to $out/bin/.
EOF