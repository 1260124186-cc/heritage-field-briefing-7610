package briefing

import (
	"strings"
	"time"
)

func ValidateCreate(input CreateInput) error {
	if strings.TrimSpace(input.Site) == "" {
		return ValidationError{Field: "site", Cause: ErrInvalidSite}
	}
	if strings.TrimSpace(input.Topic) == "" {
		return ValidationError{Field: "topic", Cause: ErrInvalidTopic}
	}
	if err := ValidateWindow(input.StartsAt, input.EndsAt); err != nil {
		return err
	}
	if err := ValidateRisk(input.Risk); err != nil {
		return err
	}
	return nil
}

func ValidateWindow(start time.Time, end time.Time) error {
	if start.IsZero() || end.IsZero() || !end.After(start) {
		return ValidationError{Field: "window", Cause: ErrInvalidWindow}
	}
	if end.Sub(start) > 72*time.Hour {
		return ValidationError{Field: "window", Cause: ErrInvalidWindow}
	}
	return nil
}

func ValidateRisk(risk Risk) error {
	switch risk {
	case "", RiskLow, RiskModerate, RiskHigh:
		return nil
	default:
		return ValidationError{Field: "risk", Cause: ErrInvalidRisk}
	}
}

func ValidateEvidence(input EvidenceInput) error {
	if strings.TrimSpace(input.Source) == "" {
		return ValidationError{Field: "source", Cause: ErrInvalidSource}
	}
	if strings.TrimSpace(input.Summary) == "" {
		return ValidationError{Field: "summary", Cause: ErrInvalidSummary}
	}
	if input.Reliability < 0 || input.Reliability > 100 {
		return ValidationError{Field: "reliability", Cause: ErrInvalidReliability}
	}
	return nil
}

func NormalizeCreate(input CreateInput) CreateInput {
	input.Site = strings.TrimSpace(input.Site)
	input.Topic = strings.TrimSpace(input.Topic)
	if input.Risk == "" {
		input.Risk = RiskModerate
	}
	input.StartsAt = input.StartsAt.UTC()
	input.EndsAt = input.EndsAt.UTC()
	return input
}

func NormalizeEvidence(input EvidenceInput, now time.Time) EvidenceInput {
	input.Source = strings.TrimSpace(input.Source)
	input.Summary = strings.TrimSpace(input.Summary)
	if input.ObservedAt.IsZero() {
		input.ObservedAt = now.UTC()
	} else {
		input.ObservedAt = input.ObservedAt.UTC()
	}
	return input
}
