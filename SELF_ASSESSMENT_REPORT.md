# SELF_ASSESSMENT_REPORT.md — PA#2

Team: 1 member. Total claimed: **88 / 100**.

| # | Criterion | Claimed | Evidence |
| --- | --- | --- | --- |
| 1 | Rules file | 13 / 15 | `AGENTS.md` has the four sections and a `Never` list about this product. Rules traced to real incidents: LF endings (CRLF warning from git on Windows, `AI-LOG.md` entry 2), "auth and role checks before parsing input" (found in review of the subagent's controller, commit `c214d44` follow-up), "run all four checks before every push" (PR #1 stayed red after a partial local check). Lost points: the file grew from only three real incidents, some `Never` lines are still preventive. |
| 2 | Permissions and secrets | 9 / 10 | Three tiers in `AGENTS.md`; `.env.example` has names only; `.env` ignored and never tracked; history scanned, only a CI-only throwaway DB password in `ci.yml` for a service container; `README.md` states the spending cap. Lost point: the CI throwaway password is visible in the workflow file. |
| 3 | One command for every check | 9 / 10 | Four `go -C backend ...` commands, identical in `README.md` and `ci.yml`. Lost point: a fresh clone also needs a local PostgreSQL and `.env` for the contract tests. |
| 4 | CI that blocks a merge | 18 / 20 | Ruleset `protect-main` (PR required, check `gates`, empty bypass list); direct push rejected; PR #1 red then green; PR #2 red and unmerged. Lost points: the ruleset does not use "require branch up to date" and has no CODEOWNERS on `tests/` and `.github/`. |
| 5 | Contract of one endpoint | 22 / 25 | `docs/contract/publish-lab.md`: role and class-ownership matrix, request rules, state preconditions, idempotent replay, RFC 9457 error catalogue with `type` and status, versioning. Lost points: no paging (not applicable to this endpoint) and a few edge cases the implementer flagged as ambiguous (leading zeros in `labId`, order of `400` versus `403`, non-object JSON body) were decided in code, not yet written into the contract. |
| 6 | Contract tests that bite | 12 / 15 | 7 test functions, HTTP against real PostgreSQL, database re-read after every refusal, clock injected to prove `publishedAt` is immutable; deliberate break in PR #2 turned `gates` red. Lost points: no test for a malformed `X-Request-ID`, no concurrent double-publish test. |
| 7 | `AI-LOG.md` | 5 / 5 | Six entries with real `Changed` and `Rejected` lines, including the subagent touching `frontend/.gitkeep` outside its scope and my own partial-check mistake in PR #1. |
| | **Total** | **88** | |

## What we did not manage

- Concurrent double-publish test (two simultaneous requests on one lab).
- Writing the six ambiguities found by the implementer back into `publish-lab.md`.
- CODEOWNERS for `backend/tests/`, `docs/contract/` and `.github/`.
- Frontend (starts in PA#3).
