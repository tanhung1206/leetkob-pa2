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
