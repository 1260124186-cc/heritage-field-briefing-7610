package evidence

import (
	"strings"

	"heritage-field-briefing/internal/briefing"
)

type Brief struct {
	Lines   []string `json:"lines"`
	Quality Quality  `json:"quality"`
}

func BuildBrief(items []briefing.Evidence) Brief {
	quality := Assess(items)
	lines := make([]string, 0, len(items)+2)
	for _, item := range SortedByReliability(items) {
		lines = append(lines, item.Source+": "+item.Summary)
	}
	if len(lines) == 0 {
		lines = append(lines, "No evidence has been registered.")
	}
	lines = append(lines, "Quality: "+quality.Band)
	return Brief{Lines: lines, Quality: quality}
}

func JoinBrief(value Brief) string { return strings.Join(value.Lines, " ") }

func NeedsFieldReview(value Brief) bool {
	return value.Quality.Score < 70 || value.Quality.Independent < 2
}

func FirstWarning(value Brief) string {
	if len(value.Quality.Warnings) == 0 {
		return ""
	}
	return value.Quality.Warnings[0]
}

func SourcesLine(items []briefing.Evidence) string { return strings.Join(Sources(items), ", ") }
