# Production Code Map

Use `internal/api/handlers.go` for public request handling.
Use `internal/field/service.go` for application-level operations.
Use `internal/briefing/service.go`, `store.go`, and `readiness.go` for core briefing state.
Use `internal/evidence/catalog.go` and `quality.go` for evidence behavior.
Use `internal/bulletin/service.go`, `composer.go`, and `policy.go` for publication behavior.
All files listed here are production source files; this workspace intentionally contains no test assets.

