package evidence

import "heritage-field-briefing/internal/briefing"

type Quality struct {
	Score       int      `json:"score"`
	Band        string   `json:"band"`
	Independent int      `json:"independent_sources"`
	Warnings    []string `json:"warnings"`
}

func Assess(items []briefing.Evidence) Quality {
	quality := Quality{Warnings: make([]string, 0, 3)}
	if len(items) == 0 {
		quality.Warnings = append(quality.Warnings, "no evidence has been recorded")
		return quality
	}
	quality.Score = briefing.AverageReliability(items)
	quality.Independent = IndependentSources(items)
	quality.Band = BandFor(quality.Score)
	if quality.Independent < 2 {
		quality.Warnings = append(quality.Warnings, "evidence comes from fewer than two source kinds")
	}
	if briefing.MinimumReliability(items) < 40 {
		quality.Warnings = append(quality.Warnings, "one evidence item has very low reliability")
	}
	if quality.Score < 70 {
		quality.Warnings = append(quality.Warnings, "average reliability is below publication threshold")
	}
	return quality
}

func BandFor(score int) string {
	switch {
	case score >= 90:
		return "strong"
	case score >= 70:
		return "credible"
	case score >= 50:
		return "tentative"
	default:
		return "weak"
	}
}

func IndependentSources(items []briefing.Evidence) int {
	seen := map[SourceKind]bool{}
	for _, item := range items {
		seen[KindFor(item)] = true
	}
	return len(seen)
}

func HasStrongPair(items []briefing.Evidence) bool {
	for i := range items {
		for j := i + 1; j < len(items); j++ {
			if items[i].Reliability >= 70 && items[j].Reliability >= 70 && IsIndependent(items[i], items[j]) {
				return true
			}
		}
	}
	return false
}

func Summary(items []briefing.Evidence) string {
	return BandFor(briefing.AverageReliability(items)) + " evidence profile"
}
