# Hub Web Workspace

This directory contains the Hub frontend application.

Stack baseline:

- React
- TypeScript
- Vite
- Tailwind CSS
- shadcn/ui primitives adapted for Hub

Local expectations:

- Keep the frontend aligned with `../../docs/FRONTEND.md` and `../../docs/DESIGN.md`.
- Prefer Feature-Sliced Design layers under `src/` for new code.
- Reuse `shared` primitives before adding new parallel utility or UI folders.

Common commands once dependencies are installed:

- `corepack pnpm --dir apps/hub-web dev`
- `corepack pnpm --dir apps/hub-web lint`
- `corepack pnpm --dir apps/hub-web typecheck`
- `corepack pnpm --dir apps/hub-web lint:steiger`
- `corepack pnpm --dir apps/hub-web build`
