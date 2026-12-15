# Laravel Go Inventory

A multi-warehouse inventory management app built with Laravel for Go (`go.laravel.com` v0.3.0, pinned) and an Inertia + React + TypeScript + Tailwind frontend. See `README.md` for features and setup.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, the PostgreSQL driver, migrations, seeders, commands, listeners, jobs, and services. `trustVercel` trusts Vercel's proxy and deployment hosts when `VERCEL=1`.
- `routes/web.go` — Web routes. Manager-only routes use `access.ManageInventory{}` and user management uses `access.ManageUsers{}`.
- `access/` — Authorization middleware built on the abilities in `models/user.go`.
- `actions/` — Business operations shared by handlers and jobs: stock movements and transfers (`stock.go`), the purchase-order lifecycle (`purchasing.go`), CSV import (`imports.go`), low-stock alerts (`lowstock.go`), and `Log` for the activity log.
- `handlers/` — One package per resource. Status changes are sub-resources (`orderedpurchaseorders`, `receivedpurchaseorders`, `cancelledpurchaseorders`), and imports and exports have their own packages.
- `models/` — Models, roles and abilities (`user.go`), delete and lock rules as model hooks (`guards.go`), and the `Audited` interface (`audit.go`).
- `listeners/` — Writes the activity log for every `Audited` model from model events.
- `jobs/`, `commands/` — Jobs (`ImportProducts`, `CheckLowStock`) and console commands. There is no schedule yet, so `CheckLowStock` only runs when dispatched.
- `notifications/` & `resources/views/mails/` — The low-stock email.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React pages. Shared UI lives in `resources/js/components/`, layouts in `resources/js/layouts/`, and formatting helpers in `resources/js/lib/format.ts`.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.
- `Dockerfile.vercel` — The container image Vercel builds. It runs `migrate --force` and then serves on `$PORT`.

## Domain Rules

- Change stock only through `actions.RecordMovement` or `actions.Transfer`. They lock the stock level row, refuse to go below zero (`actions.ErrInsufficientStock`), and store a movement with the balance after it.
- Actions read the acting user with `models.CurrentUser(ctx)`, which returns nil when nobody is signed in. Jobs and seeders that act for a user attach one with `auth.WithUser`.
- Catalog models implement `models.Audited`, so their creates, updates, and deletes are logged automatically. Don't call `actions.Log` for them in handlers. Log other operations (purchase orders, users, imports) explicitly with `actions.Log`, and use `event.Muted` for bulk writes that log one summary instead.
- Rules that must hold for every write belong in model hooks. Deletes that would orphan history return `*models.InUseError`, which handlers show as a flash message. Purchase orders return `models.ErrPurchaseOrderLocked` once they can no longer change.
- Roles are `admin`, `manager`, and `staff`. Check them with the abilities in `models/user.go`, not by comparing role strings in handlers.
- The app runs without a queue worker or scheduler (`QUEUE_CONNECTION=sync`), so a dispatched job runs inside the request. Keep jobs fast enough for one request, and keep any file a job reads in the same request that stores it.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`). Tests need the PostgreSQL server in `DATABASE_URL`.
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
