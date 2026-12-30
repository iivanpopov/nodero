# Nodero

Nodero is a Windows device fleet and classroom management system with AppLocker policies. It serves as a clean alternative to Veyon. Define rules, variables, and schedules in the web dashboard. Rust agents sync device status and apply policies on Windows hosts.

## Structure

| Path        | Description                                                               |
| ----------- | ------------------------------------------------------------------------- |
| `server/`   | Go HTTP API with PostgreSQL (`huma`, `pgx`, `sqlc`, `goose`)              |
| `web/`      | SvelteKit dashboard for Cloudflare Workers                                |
| `packages/` | Shared Svelte UI components (`ui`) and headless primitives (`vessel`)     |
| `master/`   | Rust Windows agent that syncs with the API and coordinates `slave` agents |
| `slave/`    | Rust Windows agent that applies AppLocker XML policies                    |
| `crates/`   | Shared Rust crates (`proto`, `shared`)                                    |
| `proto/`    | Protobuf message definitions                                              |

## Environment

Copy `.env.example` to `.env` before you run the project. The `ENV` variable accepts `dev` or `release`.

## Tasks

Run tasks with `mise`:

```sh
mise run server-run              # Start the Go API in development
mise run web-run                 # Start the SvelteKit dev server
mise run server-migrate status   # Show database migration status
mise run server-deploy           # Build, migrate, and deploy the Go API
mise run web-deploy              # Build and deploy the web app to Cloudflare
mise run windows-release v0.1.0  # Build Windows binaries and publish a GitHub release
```
