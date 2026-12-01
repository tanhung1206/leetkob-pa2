# LeeTKOB

Post-submission C++ lab constraint checker and grading review system (`CSC13114` — Advanced Web Application Development).

## Repository Layout
- `backend/` — Go 1.26 API (`Gin`, `GORM`, `controller` / `service` / `repo`)
- `frontend/` — React + JavaScript SPA (`PA#3+`)
- `docs/contract/publish-lab.md` — Endpoint contract for `POST /api/v1/labs/{labId}/publish`

## Prerequisites
- Go `1.26+`
- Docker & Docker Compose (PostgreSQL 16 for contract tests)

## Quickstart (Fresh Clone)

1. Start PostgreSQL 16:
   ```sh
   docker compose up -d
   ```

2. Create `.env` from `.env.example` (never commit `.env`):
   ```sh
   cp .env.example .env
   ```
   Example local values:
   - `PORT=8080`
   - `APP_ENV=development`
   - `DATABASE_URL=postgres://leetkob:leetkob_local_dev@localhost:5432/leetkob_test?sslmode=disable`
   - `TEST_DATABASE_URL=postgres://leetkob:leetkob_local_dev@localhost:5432/leetkob_test?sslmode=disable`
   - `JWT_SECRET=local-dev-only`

3. Download Go dependencies:
   ```sh
   go -C backend mod download
   ```

## Quality Checks (Identical Locally and in CI)

Run each check from the repository root with a single command:

- **Format check:**
  ```sh
  go -C backend run ./cmd/fmtcheck
  ```
- **Type & vet check:**
  ```sh
  go -C backend vet ./...
  ```
- **Lint:**
  ```sh
  go -C backend tool staticcheck ./...
  ```
- **Tests:**
  ```sh
  go -C backend test -v -count=1 ./...
  ```

## Model Provider & Spending Cap
- **Planned model (PA#3+):** Gemini Flash-Lite (`gemini-2.5-flash-lite`), estimated at `~$0.20 USD` per 80-submission lab (`~160` semantic constraint checks).
- **Spending cap:** The provider API key (`MODEL_API_KEY`) is configured with a hard **$10 USD** spending cap and is never committed to git or exposed inside the C++ judge sandbox. Unit and contract tests never call a live LLM endpoint.
