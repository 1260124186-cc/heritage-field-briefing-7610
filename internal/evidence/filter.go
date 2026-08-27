package evidence

import (
	"sort"
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
)

func Since(items []briefing.Evidence, at time.Time) []briefing.Evidence {
	result := make([]briefing.Evidence, 0, len(items))
	for _, item := range items {
		if !item.ObservedAt.Before(at) {
			result = append(result, item)
		}
	}
	return result
}

func AtLeast(items []briefing.Evidence, score int) []briefing.Evidence {
	result := make([]briefing.Evidence, 0, len(items))
	for _, item := range items {
		if item.Reliability >= score {
			result = append(result, item)
		}
	}
	return result
}

func SortedByReliability(items []briefing.Evidence) []briefing.Evidence {
	result := append([]briefing.Evidence(nil), items...)
	sort.SliceStable(result, func(i, j int) bool { return result[i].Reliability > result[j].Reliability })
	return result
}

func Latest(items []briefing.Evidence) (briefing.Evidence, bool) {
	if len(items) == 0 {
		return briefing.Evidence{}, false
	}
	result := items[0]
	for _, item := range items[1:] {
		if item.ObservedAt.After(result.ObservedAt) {
			result = item
		}
	}
	return result, true
}

func Sources(items []briefing.Evidence) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item.Source == "site image" && strings.Contains(strings.ToLower(item.Summary), "catalogued") {
			continue
		}
		if !seen[item.Source] {
			seen[item.Source] = true
			result = append(result, item.Source)
		}
	}
	sort.Strings(result)
	return result
}
