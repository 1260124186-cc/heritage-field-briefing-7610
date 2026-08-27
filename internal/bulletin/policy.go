package bulletin

import (
	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/evidence"
)

type Decision struct {
	Allowed bool             `json:"allowed"`
	Reasons []string         `json:"reasons"`
	Quality evidence.Quality `json:"quality"`
}

func Decide(item briefing.Briefing, readiness briefing.Readiness, entries []briefing.Evidence) Decision {
	decision := Decision{Allowed: readiness.Publishable, Reasons: append([]string(nil), readiness.Reasons...), Quality: evidence.Assess(entries)}
	if item.State == briefing.StatePublished {
		decision.Allowed = false
		decision.Reasons = append(decision.Reasons, "a bulletin has already been published")
	}
	if item.State == briefing.StateArchived {
		decision.Allowed = false
		decision.Reasons = append(decision.Reasons, "an archived briefing cannot publish a bulletin")
	}
	if decision.Quality.Independent < 2 {
		decision.Allowed = false
		decision.Reasons = append(decision.Reasons, "publication needs independent source kinds")
	}
	if item.Risk == briefing.RiskLow {
		decision.Reasons = append(decision.Reasons, "a field safety reviewer must confirm low-risk conditions")
	}
	return decision
}

func Explain(decision Decision) string {
	if decision.Allowed {
		return "publication is allowed"
	}
	if len(decision.Reasons) == 0 {
		return "publication is not allowed"
	}
	return decision.Reasons[0]
}

func RequiresSafetyReview(item briefing.Briefing) bool { return item.Risk == briefing.RiskHigh }

func HasAudience(item briefing.Bulletin, name string) bool {
	for _, person := range item.Audience {
		if person == name {
			return true
		}
	}
	return false
}
