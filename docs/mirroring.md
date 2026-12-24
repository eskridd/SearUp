# Mirroring

Codeberg (https://codeberg.org/vfz/SearUp) and Tangled (https://tangled.org/rage.tngl.sh/searup) are read-only mirrors. All issues, pull requests and discussions go to GitHub (https://github.com/eskridd/SearUp) only.

Manual sync:
git push --mirror https://codeberg.org/vfz/SearUp.git
git push --mirror rage.tngl.sh@tangled.org:did:plc:2peijnstvscg2apwouk766pm

Searup keeps GitHub as the primary host. Codeberg and Tangled are read-only mirrors that receive every branch and tag push from GitHub.

## Primary host

- GitHub: `https://github.com/eskridd/SearUp`
- Issues, pull requests and discussions are enabled here only.

## Read-only mirrors

- Codeberg: `https://codeberg.org/vfz/SearUp`
- Tangled: `https://tangled.org/rage.tngl.sh`

Issues and pull requests must be disabled on both mirrors so they stay strictly read-only. Use GitHub for all tracking.

## Automated mirroring

The workflow `.github/workflows/mirror.yml` runs on every push to any branch or tag. It checks out full history, then pushes all branches and tags to Codeberg and Tangled.

GitHub secrets required:

| Secret | Purpose |
| --- | --- |
| `CODEBERG_USER` | Codeberg username used for HTTPS authentication |
| `CODEBERG_TOKEN` | Codeberg token or password used for HTTPS authentication |
| `TANGLED_SSH_KEY` | Private SSH key for the Tangled deploy key |

The Tangled remote in the workflow uses `git@tangled.org:rage.tngl.sh`. Verify the exact SSH clone URL shown on the Tangled repository page before relying on it.

The workflow pushes only `refs/heads/*` and `refs/tags/*`. GitHub internal `refs/pull/*` refs are not pushed.

## Manual fallback

If GitHub Actions is unavailable, add the mirrors as push remotes locally. This does not replace the workflow and needs valid credentials on your machine.

```sh
git remote add codeberg https://codeberg.org/vfz/SearUp.git
git remote add tangled git@tangled.org:rage.tngl.sh

git push --prune codeberg "refs/heads/*:refs/heads/*" "refs/tags/*:refs/tags/*"
git push --prune tangled "refs/heads/*:refs/heads/*" "refs/tags/*:refs/tags/*"
```

If a remote already exists, set the URL instead of adding it again.

```sh
git remote set-url --add --push origin https://github.com/eskridd/SearUp.git
git remote set-url --add --push codeberg https://codeberg.org/vfz/SearUp.git
git remote set-url --add --push tangled git@tangled.org:rage.tngl.sh
```