package field

import (
	"sort"
	"time"

	"heritage-field-briefing/internal/briefing"
)

type Calendar struct{ windows []briefing.Window }

func NewCalendar(items []briefing.Briefing) Calendar {
	result := Calendar{windows: make([]briefing.Window, 0, len(items))}
	for _, item := range items {
		result.windows = append(result.windows, briefing.WindowFor(item))
	}
	return result
}

func (c Calendar) Conflicts(candidate briefing.Window) []briefing.Window {
	result := make([]briefing.Window, 0)
	for _, window := range c.windows {
		if window.Overlaps(candidate) {
			result = append(result, window)
		}
	}
	return result
}

func (c Calendar) NextAfter(at time.Time) (briefing.Window, bool) {
	result := append([]briefing.Window(nil), c.windows...)
	sort.Slice(result, func(i, j int) bool { return result[i].Start.Before(result[j].Start) })
	for _, window := range result {
		if window.Start.After(at) {
			return window, true
		}
	}
	return briefing.Window{}, false
}

func (c Calendar) TotalDuration() time.Duration {
	total := time.Duration(0)
	for _, window := range c.windows {
		total += window.Duration()
	}
	return total
}

func (c Calendar) OpenCount(at time.Time) int {
	total := 0
	for _, window := range c.windows {
		if window.Contains(at) {
			total++
		}
	}
	return total
}

func (c Calendar) Windows() []briefing.Window { return append([]briefing.Window(nil), c.windows...) }
