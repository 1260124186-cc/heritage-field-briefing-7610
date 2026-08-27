# Production Code Map

The high-risk preview request enters through `internal/api/handlers.go`.
Preview routing and policy hand-off are in `internal/field/service.go`.
Publication preview assembly is in `internal/bulletin/service.go` and `composer.go`.
Core briefing state and evidence behavior remain in `internal/briefing`.
