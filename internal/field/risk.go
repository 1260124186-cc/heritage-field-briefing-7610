package field

import (
	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/evidence"
)

type RiskReview struct {
	Level briefing.Risk `json:"level"`
	Flags []string      `json:"flags"`
	Clear bool          `json:"clear"`
}

func Review(item briefing.Briefing, entries []briefing.Evidence) RiskReview {
	flags := make([]string, 0, 3)
	quality := evidence.Assess(entries)
	if item.Risk == briefing.RiskHigh {
		flags = append(flags, "site condition needs safety confirmation")
	}
	if quality.Score < 70 {
		flags = append(flags, "evidence quality is below the review threshold")
	}
	if quality.Independent < 2 {
		flags = append(flags, "independent supporting sources are missing")
	}
	return RiskReview{Level: item.Risk, Flags: flags, Clear: len(flags) == 0}
}

func Escalates(review RiskReview) bool {
	return review.Level == briefing.RiskHigh || len(review.Flags) >= 2
}

func CanProceed(review RiskReview) bool { return review.Clear && review.Level != briefing.RiskHigh }

func RiskSummary(review RiskReview) string {
	if review.Clear {
		return "no additional risk review is required"
	}
	return review.Flags[0]
}

func FlagCount(review RiskReview) int { return len(review.Flags) }
