package briefing

import "errors"

var (
	ErrNotFound           = errors.New("briefing not found")
	ErrInvalidSite        = errors.New("site is required")
	ErrInvalidTopic       = errors.New("topic is required")
	ErrInvalidWindow      = errors.New("work window is invalid")
	ErrInvalidRisk        = errors.New("risk is invalid")
	ErrInvalidSource      = errors.New("evidence source is required")
	ErrInvalidSummary     = errors.New("evidence summary is required")
	ErrInvalidReliability = errors.New("evidence reliability is invalid")
	ErrStateLocked        = errors.New("briefing state no longer accepts this change")
	ErrNotPublishable     = errors.New("briefing is not ready to publish")
	ErrAlreadyPublished   = errors.New("briefing has already been published")
)

type StateError struct {
	From State
	To   State
}

func (e StateError) Error() string {
	return "invalid briefing state transition from " + string(e.From) + " to " + string(e.To)
}

type ValidationError struct {
	Field string
	Cause error
}

func (e ValidationError) Error() string {
	return e.Field + ": " + e.Cause.Error()
}

func (e ValidationError) Unwrap() error {
	return e.Cause
}
