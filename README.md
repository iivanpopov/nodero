# Nodero

Nodero manages Windows computers in classrooms and offices. It is an alternative to Veyon. You set rules, variables, and schedules in one web dashboard. The agents sync device status and apply AppLocker policies on Windows machines.

## Structure

The repository organizes the code into these directories:

- `server/` holds the Go API and database migrations.
- `web/` holds the SvelteKit dashboard, built with the ROFD (Route-Oriented Fractal Design) architecture.
- `master/` and `slave/` hold the Windows agents written in Rust.
- `packages/` holds shared UI components (`ui`) and headless primitives (`vessel`).
- `crates/` and `proto/` hold shared Rust code and protobuf message definitions.
