# Self-Hosted Backend

Hub uses a minimal self-hosted Convex runtime for local backend development.

## Start the backend

From the repository root:

```bash
docker compose -f docker-compose.backend.yml up -d
```

The backend listens on `http://127.0.0.1:3210` and the dashboard on `http://127.0.0.1:6791`.

If you override `INSTANCE_SECRET`, it must be a hex string.

## Generate the admin key

After the backend becomes healthy, generate an admin key:

```bash
docker compose -f docker-compose.backend.yml exec backend /convex/generate_admin_key.sh
```

## Configure local env

Copy `packages/backend/.env.example` to `packages/backend/.env.local` and replace `CONVEX_SELF_HOSTED_ADMIN_KEY` with the generated key.

Use the generated value exactly as printed by the container. The prefix is deployment-specific, for example `hub-local|...`.

Expected values:

```bash
CONVEX_SELF_HOSTED_URL=http://127.0.0.1:3210
CONVEX_SELF_HOSTED_ADMIN_KEY=hub-local|<generated-key>
CONVEX_URL=http://127.0.0.1:3210
```

## Deploy the cold-start backend

Install dependencies, then deploy the schema and generated types to the local backend:

```bash
corepack pnpm install --filter @hub/backend...
corepack pnpm --dir packages/backend run dev:once
```

The Convex CLI may append `CONVEX_SITE_URL` to `packages/backend/.env.local` during the first successful run.

## Reset local state

If the backend fails during startup with an error like `missing _tables.by_id global`, reset the local Docker volume and start again:

```bash
docker compose -f docker-compose.backend.yml down -v
docker compose -f docker-compose.backend.yml up -d
```

## Useful commands

```bash
corepack pnpm --dir packages/backend codegen
corepack pnpm --dir packages/backend deploy
docker compose -f docker-compose.backend.yml logs -f
docker compose -f docker-compose.backend.yml down
```
