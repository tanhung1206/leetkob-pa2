# AI-LOG.md

One entry per task where an AI assistant did part of the work (`CSC13114` — LeeTKOB).

## 2026-12-01 — Harness setup: `AGENTS.md`, secret guards, and four Go check commands (PA#2)
Tool: Antigravity
Asked for: Set up `AGENTS.md` (stack, commands, conventions, never, three-tier permissions), `.env.example`, `.gitignore`, `README.md`, `docker-compose.yml`, and four Go quality check commands (`fmtcheck`, `go vet`, `staticcheck`, `go test`) in a clean `backend/` + `frontend/` monorepo.
Kept: Three-tier permissions, `.env.example` without values, `.gitignore` blocking `.env`/`marking.env`/`ACCESS.md`, fail-fast `internal/config` unit tests, `go -C backend ...` cross-platform commands, and `.gitattributes` (`eol=lf`).
Changed: Caught the assistant's earlier draft placing `go.mod` at the repository root (which would collide with `frontend/`) and over-engineering middleware packages; simplified `backend/internal/` to a clean `controller` / `service` / `repo` layout and switched `gofmt -l .` (which always exits 0) to `cmd/fmtcheck` with unit tests proving it exits non-zero on unformatted files.
Rejected: Generic boilerplate rules and premature references to eval files (`eval.mjs`, `labels.jsonl`) not yet present in `PA#2`.

## 2026-12-01 — Endpoint contract `docs/contract/publish-lab.md` (PA#2)
Tool: Antigravity
Asked for: Draft the full API contract for `POST /api/v1/labs/{labId}/publish` covering role and class-ownership rules (`FAQ-01`), state preconditions and idempotency (`FAQ-12`), RFC 9457 problem details, and versioning.
Kept: Role + ownership matrix (`401` missing auth, `403` non-TA role, `404` TA of another class to avoid cross-class information disclosure), atomic transaction lock, idempotent replay keeping original `publishedAt`, RFC 9457 `type` catalogue, and `/api/v1` sunset policy.
Changed: Explicitly separated `lab-not-closed` (`409` with `dueAt`) from `reviews-pending` (`409` with `pendingCount`) under distinct RFC 9457 `type` URIs so a client can tell the two `409` conflicts apart without parsing human text.
Rejected: Using `POST` body parameters or a separate `Idempotency-Key` header on `publish`, because publishing an entire lab is naturally state-idempotent (`FAQ-12`).

## 2026-12-01 — Contract tests & blind Subagent implementation of `publish-lab` (PA#2)
Tool: Antigravity (Parent Reviewer + Subagent Implementer)
Asked for: Write HTTP + PostgreSQL contract tests first from `docs/contract/publish-lab.md`, then delegate `controller` / `service` / `repo` implementation to a blind Subagent forbidden from reading `.env` or `backend/tests/`.
Kept: Subagent's `SELECT ... FOR UPDATE` transaction in `LabRepo`, RFC 9457 `ProblemDetails` serializer with `WWW-Authenticate: Bearer` on `401`, strict `[1-9][0-9]*` `labId` parser, and injectable clock (`nowFn`) in `publish_lab_test.go` proving `publishedAt` stays immutable across a +10 minute clock jump.
Changed: Fixed two issues caught during review: (1) our test helper originally looked up `../../.env` instead of `../../../.env` because `go test` sets cwd to `backend/tests/contract/`; (2) the Subagent parsed `labId` and read up to 1 MiB of request body before checking `claims.Role == "ta"`, which let `student` callers trigger `400` instead of `403` — moved role check ahead of input parsing and added that rule to `AGENTS.md`, plus added `db.AutoMigrate` to `cmd/api/main.go`.
Rejected: Subagent's unintended edit to `frontend/.gitkeep` outside its permitted `backend/` scope (reverted via `git checkout`).

## 2026-12-01 — GitHub Actions CI quality gate workflow (PA#2)
Tool: Antigravity
Asked for: Write `.github/workflows/ci.yml` running the exact four documented commands against a real `postgres:16-alpine` service container on `pull_request`, `main`, and `pa*` tags.
Kept: Least-privilege `permissions: { contents: read }`, `postgres:16-alpine` healthcheck, `go-version-file: backend/go.mod` so CI uses the exact Go version declared in `go.mod`, and `-count=1` so test counts are always executed and printed in CI logs.
Changed: Verified zero `|| true`, zero `continue-on-error`, and zero `paths` filters so the required `gates` check runs unconditionally on every PR and never reports skipped-as-green.
Rejected: Running CI only on `push` to `main` (which only runs after merge and cannot block a broken PR).

## 2026-12-01 — PR1 gate demonstration: red twice before green (PA#2)
Tool: Antigravity
Asked for: Push a deliberately unformatted file on a branch to prove the required `gates` check blocks a merge, then fix it.
Kept: Branch ruleset `protect-main` (PR required, required check `gates`, empty bypass list); a direct push to `main` was rejected with `GH013`.
Changed: The assistant's first fix only re-ran `fmtcheck` locally, so CI stayed red on the next step (`staticcheck` U1000: unused `placeholder` func). Removed the dead function and ran all four commands locally before pushing. Lesson added to `AGENTS.md`: run all four checks before every push, not just the one that failed.
Rejected: Silencing the linter with `//lint:ignore` or `continue-on-error` — the unused function was simply deleted.

## 2026-12-01 — PR2 deliberate contract break and submission files (PA#2)
Tool: Antigravity
Asked for: Break one contract promise on a branch (drop the class-ownership check in `lab_service.go`), prove the Contract Tests catch it while format, vet and lint stay green, and prepare `PA2.md` plus `SELF_ASSESSMENT_REPORT.md`.
Kept: Verified locally before pushing that only `TA_of_another_class...Returns404` failed (`expected HTTP 404, got 200`), then confirmed the same red step in CI (PR #2), and left PR #2 unmerged.
Changed: Scored ourselves 88/100 instead of the 95+ the assistant first suggested, because the six ambiguities the subagent reported in `publish-lab.md` were resolved in code but never written back into the contract.
Rejected: Claiming CI links that did not exist yet; the `pa2` tag run link is a filtered Actions list because the tagged commit cannot contain its own run URL.
