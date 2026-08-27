package bulletin

import (
	"sort"
	"time"

	"heritage-field-briefing/internal/briefing"
)

type History struct{ entries []briefing.Bulletin }

func NewHistory(entries []briefing.Bulletin) History {
	return History{entries: append([]briefing.Bulletin(nil), entries...)}
}

func (h *History) Add(item briefing.Bulletin) { h.entries = append(h.entries, item) }

func (h History) All() []briefing.Bulletin {
	result := append([]briefing.Bulletin(nil), h.entries...)
	sort.Slice(result, func(i, j int) bool { return result[i].Published.Before(result[j].Published) })
	return result
}

func (h History) Latest() (briefing.Bulletin, bool) {
	if len(h.entries) == 0 {
		return briefing.Bulletin{}, false
	}
	result := h.entries[0]
	for _, item := range h.entries[1:] {
		if item.Published.After(result.Published) {
			result = item
		}
	}
	return result, true
}

func (h History) Since(at time.Time) []briefing.Bulletin {
	result := make([]briefing.Bulletin, 0)
	for _, item := range h.entries {
		if !item.Published.Before(at) {
			result = append(result, item)
		}
	}
	return result
}

func (h History) CountForAudience(name string) int {
	total := 0
	for _, item := range h.entries {
		if HasAudience(item, name) {
			total++
		}
	}
	return total
}

func (h History) Empty() bool { return len(h.entries) == 0 }
