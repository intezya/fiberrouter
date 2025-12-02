# Repository Guidelines

## Project Structure & Module Organization
- Root Go package implements the router core: `core.go`, `config.go`, `route_builder.go`, `group.go`, `group_route_builder.go`, and `types.go` define routing, configuration, and grouping primitives.
- `middleware/factory.go` holds the middleware factory skeleton for access-level checks; implement `getAccessLevelFromUser` with project-specific user access extraction.
- `examples/main.go` is the runnable reference app showing auth middleware, rate limits, grouped routes, and custom builders; start here when wiring a new service.
- Dependencies and Go version live in `go.mod`; keep additions minimal and prefer the standard library plus Fiber v2.

## Build, Test, and Development Commands
- `go fmt ./...` then `go vet ./...` before commits to enforce formatting and catch obvious issues.
- `go test ./...` runs the suite; add table-driven tests alongside new logic.
- `go build ./...` validates the module compiles; set `GOOS`/`GOARCH` when checking other targets.
- `go run ./examples` starts the sample server on :3000 for manual verification.

## Coding Style & Naming Conventions
- Go 1.24, idiomatic style; keep functions small and favor explicit return values over globals.
- Exported identifiers are `PascalCase`; internals use `lowerCamelCase`; files follow feature-based names similar to existing ones.
- Document exported types/functions with full-sentence comments; keep new comments in English for consistency.
- Format with `go fmt` (tabs by default); avoid unused code and keep imports ordered.

## Testing Guidelines
- Place `*_test.go` files next to the code they cover; prefer table-driven tests and subtests.
- Stub Fiber contexts to exercise middleware chains (auth, access levels, rate limits) and failure paths.
- Include coverage for new branches and error handling before opening a PR.

## Commit & Pull Request Guidelines
- No public Git history here; write concise, imperative commit subjects (e.g., `Add rate-limit config wiring`).
- PRs should describe behavior changes, affected routes/config keys, and note any new dependencies.
- Link issues when available; include test output or manual verification steps when relevant.
