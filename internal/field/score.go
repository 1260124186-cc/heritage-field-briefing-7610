package field

import (
	"time"

	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/evidence"
)

type Scorecard struct {
	BriefingID string    `json:"briefing_id"`
	Score      int       `json:"score"`
	Grade      string    `json:"grade"`
	Signals    []string  `json:"signals"`
	ComputedAt time.Time `json:"computed_at"`
}

func NewScorecard(snapshot briefing.Snapshot, now time.Time) Scorecard {
	score := 0
	signals := make([]string, 0, 5)
	quality := evidence.Assess(snapshot.Evidence)
	score += quality.Score / 2
	if snapshot.Readiness.WindowOpen {
		score += 20
		signals = append(signals, "work window is open")
	} else {
		signals = append(signals, "work window is closed")
	}
	if quality.Independent >= 2 {
		score += 15
		signals = append(signals, "independent evidence sources are present")
	} else {
		signals = append(signals, "evidence sources need broader coverage")
	}
	if snapshot.Briefing.Risk == briefing.RiskLow {
		score += 15
	} else if snapshot.Briefing.Risk == briefing.RiskModerate {
		score += 10
	} else {
		signals = append(signals, "high risk requires an additional review")
	}
	if snapshot.Readiness.Publishable {
		score += 15
		signals = append(signals, "briefing meets publication criteria")
	}
	if score > 100 {
		score = 100
	}
	return Scorecard{BriefingID: snapshot.Briefing.ID, Score: score, Grade: Grade(score), Signals: signals, ComputedAt: now.UTC()}
}

func Grade(score int) string {
	thresholds := []struct {
		minimum int
		label   string
	}{{85, "A"}, {70, "B"}, {55, "C"}, {0, "D"}}
	for _, threshold := range thresholds {
		if score >= threshold.minimum {
			return threshold.label
		}
	}
	return "D"
}

func IsReady(score Scorecard) bool { return score.Score >= 70 }

func RequiresFollowup(score Scorecard) bool { return score.Score < 55 }

func SignalCount(score Scorecard) int { return len(score.Signals) }
