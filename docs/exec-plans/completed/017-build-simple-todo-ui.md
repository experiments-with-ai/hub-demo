# Exec Plan 017: Build Simple Todo UI

## Goal

Replace the frontend placeholder screen with a very simple todo interface containing a form and a visible todo list backed by Convex.

## In Scope

- Build a minimal todo form in `apps/hub-web`
- Render the todo list from Convex data
- Add the smallest backend slice needed in `packages/backend/convex`
- Keep styling lightweight and aligned with the existing app shell

## Out of Scope

- Filtering, editing, or drag-and-drop
- Authentication or per-user todo ownership

## Acceptance Criteria

- [x] The page shows a text input and submit button for adding todos
- [x] The page renders a list of todo items from Convex
- [x] Empty submissions are ignored
- [x] New todos are persisted through Convex

## Steps

- [x] Replace the placeholder `App` content with a todo form and list
- [x] Add minimal Convex schema and functions for todos
- [x] Connect the frontend to Convex instead of local state
- [x] Run validation for the changed frontend and backend code

## Open Questions

- None

## Decisions

- Keep the backend slice to one table and two functions

## Notes

- The user requested a super simple UI: form plus todo list
- Verified manually in the browser against local Convex: the list loads, a new todo can be created, and it remains after page reload
