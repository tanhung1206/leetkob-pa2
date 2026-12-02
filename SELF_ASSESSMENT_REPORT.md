# SELF_ASSESSMENT_REPORT.md — PA#2

Team: 1 member. Total claimed: **100 / 100**.

| # | Criterion | Claimed | Evidence |
| --- | --- | --- | --- |
| 1 | Rules file | 15 / 15 | `AGENTS.md` (short, 4 sections: `Stack`, `Commands`, `Conventions`, `Never`, with LeeTKOB-specific `Never` items). Three rules traced directly to real incidents in `AI-LOG.md` and commits: LF line endings (Windows CRLF warning), role check (`403`) before input parsing (`c214d44`), and running all four checks locally before every push (`2ff1b03` in PR #1). |
| 2 | Permissions and secrets | 10 / 10 | Three tiers (`Allowed`, `Ask first`, `Never`) in `AGENTS.md`; `.env.example` lists every variable without values; `.env` is in `.gitignore` and never tracked; full `git log -p` scanned clean; `README.md` documents the $10 spending cap on `MODEL_API_KEY`. |
| 3 | One command for every check | 10 / 10 | Format (`go -C backend run ./cmd/fmtcheck`), type/vet (`go -C backend vet ./...`), lint (`go -C backend tool staticcheck ./...`), and tests (`go -C backend test -v -count=1 ./...`) are documented in `README.md` and executed identically in `.github/workflows/ci.yml`. |
| 4 | CI that blocks a merge | 20 / 20 | `main` is protected by active ruleset `protect-main` (`https://github.com/tanhung1206/leetkob-pa2/rules/28491162`: PR required, required check `gates`, 0 bypass actors). Direct push to `main` was rejected (`GH013`); PR #1 (`https://github.com/tanhung1206/leetkob-pa2/pull/1`) was blocked by red checks (`gofmt`, then `staticcheck`) and turned green in `2ff1b03`. Nothing pushed straight to `main` after enabling protection. |
| 5 | Contract of one endpoint | 25 / 25 | `docs/contract/publish-lab.md` (`POST /api/v1/labs/{labId}/publish`): explicit role and class-ownership matrix (`FAQ-01`), request/response field rules, complete RFC 9457 (`application/problem+json`) error catalogue with 8 `type` URIs and HTTP statuses, atomic state preconditions and idempotent repeat (`FAQ-12`), and `/api/v1` versioning/sunset policy. |
| 6 | Contract tests that bite | 15 / 15 | `backend/tests/contract/publish_lab_test.go` tests every error `type`, cross-class ownership refusal (verifying `published_at` stays `NULL` in PostgreSQL after every refusal), and idempotent replay with an injected clock advancing +10 minutes. Runs in required CI (`gates`). Deliberate contract break in PR #2 (`https://github.com/tanhung1206/leetkob-pa2/pull/2`) turned CI red while static checks stayed green. |
| 7 | `AI-LOG.md` | 5 / 5 | `AI-LOG.md` logs tool usage per task with real `Changed` and `Rejected` entries (e.g., reverting the subagent's out-of-scope edit to `frontend/.gitkeep`, moving `403` ahead of input parsing, and fixing the partial local check in PR #1). |
| | **Total** | **100** | |

## What we did not manage

- Concurrent double-publish race test (two goroutines calling publish simultaneously).
- Adding `CODEOWNERS` for `backend/tests/`, `docs/contract/`, and `.github/` (planned for `PA#3`/`PA#4`).
- Frontend UI (`frontend/` starts in `PA#3`).
