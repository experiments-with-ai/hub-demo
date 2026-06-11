# Hub

Hub is the repository for the `.hub` member check-in system.

## Key docs

- [Architecture](ARCHITECTURE.md) — top-level project architecture
- [Docs](docs/AGENTS.md) — documentation index

## Tooling

- Use `gh` for GitHub interactions: PRs, reviews, comments, and CI/check status.
- Repo-specific harness policy checks use custom tooling via `make lint-harness`.
- Frontend architecture checks use `steiger` via `make lint-frontend-arch` once `apps/hub-web` exists.
- Browser automation and UI validation use Chrome DevTools MCP; setup lives in `docs/references/chrome-devtools-mcp.md`.

## Repo Safety

- Do not merge PRs or push directly to `main`/`dev`.

## Workflow

These rules are MUST, not suggestions. Follow every step strictly. If any step cannot be completed, STOP and ask the user — do not silently skip, reorder, or work around.

- Pick a plan mode before starting: **lightweight** (mental, unwritten) for local obvious tasks — single domain, no new deps, no architectural/schema/API/migration change, no new cross-cutting pattern; otherwise **execution plan** — copy `docs/exec-plans/template.md` into `docs/exec-plans/active/NNN-<slug>.md`.
- When in doubt, go execution. Reuse the current execution plan for small follow-ups instead of spawning new plan.
- Keep active plans in `docs/exec-plans/active/` and move finished plans to `docs/exec-plans/completed/` when the work lands.
- use TDD workflow

### Task pipeline

1. **Prep.** Decide plan mode; if execution, create `docs/exec-plans/active/NNN-<slug>.md`. Branch off `main`. Never edit on `main`/`dev` — if the current branch is `main`/`dev`, create a feature branch before the first edit.
2. **Implement.** Do the work. Commit in logical chunks. Never commit to `main`/`dev`.
3. **Local checks.** Run `make fmt`, `make lint`, `make test`, `make build`. All of them are mandatory; selective skipping is forbidden. Loop fix → rerun until green. 
4. **UI validation.** WHEN any frontend related changes made MUST run UI validation on desktop and mobile. WHEN you make any changes MUST return to step 3 in this workflow.
5. **Pre-commit review.** Spawn an isolated reviewer agent via `claude -p "follow instructions from this file docs/review/code-review-prompt.md"`. On `CHANGES_REQUESTED`, fix → rerun local checks → re-spawn a fresh reviewer until `APPROVED`. If the reviewer keeps requesting changes on the same point across three cycles and you disagree, STOP and ask the user — do not override silently. Commit only after `APPROVED`.
6. **Close the plan** *(execution only)*. Tick off Steps, finalize Decisions, move plan to `completed/`. Commit inside the same PR.
7. **Push + PR.** Push the branch and open a PR via `gh pr create`. PR is always required — direct commits or pushes to `main`/`dev` are forbidden.
8. **CI.** Watch with `gh pr checks --watch`. If red, fix → commit → push → wait again, until green. Do not report "done" until CI is green.

## Commands

```bash
make build         # compile
make test          # run all tests
make test-harness-coverage  # enforce 100% unit-test coverage for harnesslint
make test-backend-coverage  # enforce 100% unit-test coverage for backend
make lint          # golangci-lint + harnesslint + web biome/typecheck/steiger + backend biome/typecheck
make lint-harness  # repo harness policy lint
make lint-frontend-arch  # steiger for frontend architecture validation
make fix-harness   # safe autofix for harness policy docs
make fmt           # gofmt
make tidy          # go mod tidy
make ci            # fmt + lint + test + build
```

## Quality checks

Run at the end of every task, in this order. All four are mandatory; selective skipping is forbidden. `make test` includes the harnesslint and backend 100% unit-test coverage gates.

```bash
make fmt
make lint
make test
make build
```

- If any tool or MCP required by workflow is missing, install it before continuing — do not narrate "skipping".
- "Done" may only be reported after every command above ends green in the same turn, with output visible in the chat.
- `packages/harness-linter` must maintain 100% unit-test coverage; use `make test-harness-coverage` for the focused gate.
- `packages/backend` must maintain 100% unit-test coverage for unit-testable backend code; use `make test-backend-coverage` for the focused gate.

**Never hand-check what a checker can verify.** If a linter, type checker, test, or any other automated check is missing its tooling, install it and run the real check.

## Notes

- `AGENTS.md` is the canonical agent entrypoint for this repo; `CLAUDE.md` imports it via `@AGENTS.md`.
- Prefer directory-local `AGENTS.md` files when a part of the repo needs local guidance.
- `thoughts/` is local scratch space only. Ignore it unless explicitly asked; it is not a source of truth for the repo.
