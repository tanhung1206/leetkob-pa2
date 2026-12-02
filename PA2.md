# PA#2 — Harness and quality gate (LeeTKOB)

Repository (public): https://github.com/tanhung1206/leetkob-pa2
Submitted commit: tag `pa2` on `main`.

## Evidence links

| What the rubric asks for | Link |
| --- | --- |
| Repository | https://github.com/tanhung1206/leetkob-pa2 |
| Protected-branch settings (ruleset `protect-main`: PR required, required check `gates`, no bypass actors, no force push, no deletion) | https://github.com/tanhung1206/leetkob-pa2/rules/28491162 |
| Direct push to `main` rejected (`GH013`: "Changes must be made through a pull request", "Required status check `gates` is expected") | Reproduce with `git push origin main` from a commit not in a PR; transcript recorded in `AI-LOG.md` |
| PR that a red check stopped (PR #1, first runs red: `gofmt` failure, then `staticcheck U1000`) | https://github.com/tanhung1206/leetkob-pa2/pull/1 |
| Commit that turned it green | `2ff1b03` (`fix(service): remove unused placeholder flagged by staticcheck`), merged in PR #1 |
| Deliberate contract break (PR #2, never merged): class ownership check removed, Contract Test `TA_of_another_class...Returns404` fails with `expected HTTP 404, got 200`, while format, vet and lint stay green | https://github.com/tanhung1206/leetkob-pa2/pull/2 |
| CI run for the `pa2` tag | https://github.com/tanhung1206/leetkob-pa2/actions?query=branch%3Apa2 |

## Where each rubric item lives

- Rules file: `AGENTS.md` (stack, commands, conventions, never, three permission tiers).
- Secrets: `.env.example` (names only), `.gitignore` (`.env`), `README.md` (spending cap of the model key).
- Four checks: commands in `README.md`, identical in `.github/workflows/ci.yml`.
- Contract: `docs/contract/publish-lab.md`.
- Contract tests: `backend/tests/contract/publish_lab_test.go` (HTTP, real PostgreSQL, database re-read after every refusal).
- AI usage: `AI-LOG.md`.

## Note on the team

One-person team. GitHub does not let an author approve their own pull request, so the ruleset requires a pull request and the `gates` check but sets required approvals to 0. Nothing was pushed straight to `main` after the ruleset was enabled.
