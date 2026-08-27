package briefing

import "time"

func ComputeReadiness(item Briefing, evidence []Evidence, now time.Time) Readiness {
	reasons := make([]string, 0, 3)
	average := AverageReliability(evidence)
	windowOpen := WindowFor(item).Contains(now)
	if len(evidence) < 2 {
		reasons = append(reasons, "at least two evidence entries are required")
	}
	if average < 70 {
		reasons = append(reasons, "average reliability must be at least 70")
	}
	if !windowOpen {
		reasons = append(reasons, "the work window is not open")
	}
	return Readiness{BriefingID: item.ID, EvidenceCount: len(evidence), AverageReliability: average, WindowOpen: windowOpen, Publishable: len(reasons) == 0, Reasons: reasons, ComputedAt: now.UTC()}
}

func AverageReliability(items []Evidence) int {
	if len(items) == 0 {
		return 0
	}
	total := 0
	for _, item := range items {
		total += item.Reliability
	}
	return total / len(items)
}

func MinimumReliability(items []Evidence) int {
	if len(items) == 0 {
		return 0
	}
	minimum := items[0].Reliability
	for _, item := range items[1:] {
		if item.Reliability < minimum {
			minimum = item.Reliability
		}
	}
	return minimum
}

func ReliableCount(items []Evidence, threshold int) int {
	count := 0
	for _, item := range items {
		if item.Reliability >= threshold {
			count++
		}
	}
	return count
}

func HasEvidenceSource(items []Evidence, source string) bool {
	for _, item := range items {
		if item.Source == source {
			return true
		}
	}
	return false
}
