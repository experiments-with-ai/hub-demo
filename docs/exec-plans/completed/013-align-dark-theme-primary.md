# Exec Plan 013: Align Dark Theme Primary

## Goal

Update the dark theme primary token to match the light theme brand hue while
preserving accessible contrast for primary surfaces and text.

## In Scope

- Adjust the dark theme `--primary` token in the web app theme file.
- Fix the malformed light theme `--primary` token in the same block.
- Verify the theme change with the repo-required checks.

## Out of Scope

- Broader palette redesign beyond the primary token.
- Component-level visual redesigns.

## Acceptance Criteria

- [x] Dark theme primary uses the updated brand hue.
- [x] Primary foreground remains high contrast against the dark theme primary.
- [x] Required repo checks complete successfully.

## Steps

- [x] Update `apps/hub-web/src/index.css` primary theme tokens.
- [x] Run `make fmt`, `make lint`, `make test`, and `make build`.
- [x] Move the finished plan to `docs/exec-plans/completed/`.

## Open Questions

- None.

## Decisions

- Keep the existing dark-theme primary lightness and chroma behavior close to the
  current token, and align the hue to the updated light-theme primary.

## Notes

- Contrast against `--primary-foreground` is checked before finalizing the dark
  token.
- `make lint` and `make test` failed at the time this plan was first completed
  because the repo contained an existing harness-linter issue in
  `apps/hub-web/README.md` unrelated to this color-token change; the repo
  checks now pass after subsequent harness cleanup.
