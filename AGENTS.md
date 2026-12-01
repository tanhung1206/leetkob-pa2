# AGENTS.md — LeeTKOB Project Rules

## Stack
- Monorepo layout: `backend/` (Go 1.26, Gin, GORM, PostgreSQL 16) and `frontend/` (React + JavaScript, PA#3+).
- Architecture inside `backend/internal/`: three layers (`controller` -> `service` -> `repo`) plus `model`, `middleware`, and `config`.
- Tooling: Docker Compose, GitHub Actions. Ask before adding any new dependency.

## Commands
Run from the repository root (identical locally and in CI):
- Format check: `go -C backend run ./cmd/fmtcheck`
- Type & vet check: `go -C backend vet ./...`
- Lint: `go -C backend tool staticcheck ./...`
- Tests: `go -C backend test -v -count=1 ./...`

## Conventions
- Load and validate required environment variables once at startup (`backend/internal/config`); fail fast if any variable is missing.
- Every API error must follow RFC 9457 (`Content-Type: application/problem+json`) with `type`, `title`, `status`, and `detail`. Never leak raw SQL or internal Go errors in `500` responses.
- Keep HTTP binding in `controller`, business rules in `service`, and GORM queries/transactions in `repo`.
- Enforce authentication (`401`) and role checks (`403`) before parsing path parameters or reading request bodies so unauthorized callers cannot probe input validation or buffer bodies.
- Keep LF line endings across all files (`.gitattributes`) so `gofmt` on Windows matches Linux CI.
- Before every push, run all four check commands locally, not only the one that failed last time.

## Never
- Never commit `.env` or hardcode secrets, passwords, or API keys in code or git history.
- Never pass `MODEL_API_KEY`, mount host directories, or expose `/var/run/docker.sock` inside the C++ judge sandbox.
- Never call a real LLM API in unit or contract tests.
- Never edit `docs/contract/` or `backend/tests/` to make a failing check pass without explicit approval.

## Permissions
- **Allowed:** Read repository files; edit Go source files under `backend/cmd/` and `backend/internal/`; run the four check commands.
- **Ask first:** Add dependencies (`go get`); change database schema (`backend/internal/model/`); edit `docs/contract/` or `.github/workflows/`.
- **Never:** Read or commit `.env`; push directly to `main`; weaken tests or add `|| true` / `continue-on-error` to CI steps.
