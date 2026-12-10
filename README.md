# Crontab Analyzer

[![CI](https://github.com/devsandanayake/CrontabAnalyzer/actions/workflows/ci.yml/badge.svg)](https://github.com/devsandanayake/CrontabAnalyzer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/devsandanayake/CrontabAnalyzer)](https://github.com/devsandanayake/CrontabAnalyzer/releases)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

**Website:** <https://devsandanayake.github.io/CrontabAnalyzer/>

Paste a crontab and see:

- **When every job runs**: plain-English schedules and the next runs, in any time zone.
- **Which jobs collide**: pairs of jobs that start in the same minute, and the busiest minutes.
- **Where the load piles up**: a weekday × hour heatmap.
- **What could go wrong**: lint checks for classic cron mistakes (see below).
- **AI review (optional)**: Claude explains what each command does, rates its risk, and suggests fixes. Passwords and tokens are masked before anything is sent.

Tools like crontab.guru explain one expression at a time. This tool looks at the **whole crontab**.

## Architecture

```
frontend/   Next.js 16 (TypeScript, Tailwind). The UI; proxies /api/* to the backend.
backend/    Go 1.27. The HTTP API and all analysis logic.
  cmd/server/          entrypoint
  internal/crontab/    parser, schedules, overlaps, heatmap, lint, secret masking (no HTTP, no AI)
  internal/ai/         Claude integration (structured output, redaction)
  internal/api/        HTTP handlers, validation, CORS, AI rate limiting
```

`internal/crontab` has no HTTP or AI dependencies, so a CLI or a server agent can reuse it later.

## Run it with Docker

Every release publishes two images to GitHub Packages, for linux/amd64 and linux/arm64:

- `ghcr.io/devsandanayake/crontabanalyzer-backend`
- `ghcr.io/devsandanayake/crontabanalyzer-frontend`

```bash
curl -fsSLO https://raw.githubusercontent.com/devsandanayake/CrontabAnalyzer/master/docker-compose.ghcr.yml
docker compose -f docker-compose.ghcr.yml up        # latest release
VERSION=0.1.0 docker compose -f docker-compose.ghcr.yml up   # a specific release
```

Then open <http://localhost:3000>. Put `ANTHROPIC_API_KEY` in a `.env` file next to the compose file to turn on AI review.

## Run it locally

Requirements: Go 1.27+, Node 24+, pnpm.

```bash
# backend on :8080
cd backend && go run ./cmd/server

# frontend on :3000 (in another terminal)
cd frontend && pnpm install && pnpm dev
```

Or both at once: `make dev`. With Docker: `cp .env.example .env && docker compose up --build`.

### Turn on AI review

AI is optional; everything else works without it. Give the backend an API key from the Claude Console:

```bash
ANTHROPIC_API_KEY=sk-ant-... go run ./cmd/server
```

| Variable | Default | Meaning |
|---|---|---|
| `ANTHROPIC_API_KEY` | (unset) | Turns AI review on |
| `AI_MODEL` | `claude-opus-5-5` | Model used for AI review |
| `AI_RATE_PER_MINUTE` / `AI_RATE_BURST` | `6` / `3` | AI requests allowed per client IP |
| `PORT` | `8080` | Backend port |
| `CORS_ORIGINS` | `http://localhost:3000` | Comma-separated origins allowed to call the API directly |
| `TRUST_PROXY` | `false` | Set `true` only when a reverse proxy you run appends the client IP to `X-Forwarded-For` |
| `BACKEND_URL` (frontend, build time) | `http://localhost:8080` | Where the frontend proxies `/api/*` |

## API

```bash
curl -X POST localhost:8080/api/v1/analyze -H 'Content-Type: application/json' -d '{
  "crontab": "0 2 * * * /usr/local/bin/backup.sh",
  "format": "user",
  "serverTimezone": "UTC",
  "displayTimezone": "Asia/Colombo"
}'
```

| Endpoint | Description |
|---|---|
| `POST /api/v1/analyze` | Full report: jobs, next runs, overlaps, peaks, heatmap, issues, summary |
| `POST /api/v1/explain` | AI review (same body). `503` if AI is off, `429` if rate limited |
| `GET /api/v1/config` | Whether AI is on, limits, version |
| `GET /api/v1/health` | Health check |

`format` is `user` (output of `crontab -l`) or `system` (`/etc/crontab`, `/etc/cron.d/*`, with a user column). Limits: 256 KB, 2000 lines.

## What it checks

| Code | Severity | Finding |
|---|---|---|
| `invalid_line` | error | The line cannot be parsed |
| `never_runs` | error | The schedule never fires (e.g. 30 February) |
| `bad_cron_tz` | error | `CRON_TZ` is not a known time zone |
| `dom_dow_or` | warning | Day-of-month and day-of-week are both set, so cron runs when *either* matches |
| `unescaped_percent` | warning | `%` in the command becomes a newline (breaks `date +%F`) |
| `secret_in_command` | warning | A password or token is visible in the crontab |
| `destructive_command` | warning | `rm -rf` in the command |
| `duplicate_job` | warning | Same schedule and command twice |
| `output_not_redirected` | info | No redirect and no `MAILTO`: output is mailed or lost |
| `relative_command` | info | Command isn't an absolute path and `PATH` isn't set |
| `no_lock` | info | Runs every ≤5 minutes without `flock` |
| `short_months` | info | Day 29–31 is skipped in shorter months |
| `every_minute`, `reboot`, `cron_tz` | info | Notes |

Cron details handled: `@daily`-style shortcuts, `@reboot`, Sunday as `7`, month and weekday names, `CRON_TZ`, system crontabs with a user column.

## Development

```bash
make test    # go vet + go test, then eslint + next build
```

CI runs the same checks on every push and pull request.

### Releasing

Push a version tag. The [release workflow](.github/workflows/release.yml) runs CI, pushes multi-arch images to GitHub Packages, builds backend binaries for Linux, macOS and Windows, and creates the GitHub release:

```bash
git tag v0.2.0 && git push origin v0.2.0
```

A tag with a hyphen, such as `v0.2.0-rc.1`, becomes a pre-release and doesn't move the `latest` image tag.

The website in [`site/`](site/) is deployed to GitHub Pages when it changes on `master`.

## Roadmap

- CLI: `crontab -l | crontab-analyzer`
- Near-overlap detection (jobs within N minutes of each other)
- Shareable links, saved crontabs, teams (Postgres)
- Server agent (Go) that collects crontabs from many servers, plus alerts when jobs don't run
- SSO, RBAC and audit logs for enterprise deployments

## License

[Apache License 2.0](LICENSE).
