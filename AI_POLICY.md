# AI Usage Policy

SearUp is a **no-AI** metasearch engine: search results contain no LLM summaries, no AI-generated answers, and no AI features. This policy governs how AI tools may be used when contributing to the project.

We are not strictly anti-AI for tooling. Low-effort AI-generated contributions waste maintainer time, so contributors must follow these rules.

## Disclosure

All AI usage must be disclosed in pull requests, issues, comments, and discussions. Name the tool used (e.g., Claude Code, Cursor, Copilot, Gemini) and which parts it assisted with.

## Understand your changes

If you submit AI-assisted code or YAML engine configs, you must fully understand every change, the code paths involved, and their impact. You must be able to explain your changes during review and test them locally (`go vet ./...`, `go test ./...`).

## Review and edit before posting

Issues, comments, and discussions must be reviewed and edited by a human before submission. Cut verbosity and get to the point.

## Low-effort submissions will be rejected

Unreviewed, misunderstood, or filler-padded submissions ("AI slop") may be closed without comment. Repeat offenders may be blocked.

## Scope

This policy applies primarily to outside contributors to protect maintainer time. Maintainers are trusted to use good judgment and disclose significant AI assistance.

## Human attention requires human effort

SearUp is maintained on volunteer time. Please read https://tombedor.dev/human-attention-and-human-effort/ before submitting.