package evidence

import (
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
)

type Ledger struct{ entries []briefing.Evidence }

func NewLedger(entries []briefing.Evidence) Ledger {
	return Ledger{entries: append([]briefing.Evidence(nil), entries...)}
}

func (l *Ledger) Append(item briefing.Evidence) { l.entries = append(l.entries, item) }

func (l Ledger) Entries() []briefing.Evidence { return append([]briefing.Evidence(nil), l.entries...) }

func (l Ledger) CountByKind(kind SourceKind) int {
	total := 0
	for _, item := range l.entries {
		if KindFor(item) == kind {
			total++
		}
	}
	return total
}

func (l Ledger) ContainsPhrase(phrase string) bool {
	for _, item := range l.entries {
		if strings.Contains(strings.ToLower(item.Summary), strings.ToLower(phrase)) {
			return true
		}
	}
	return false
}

func (l Ledger) ObservedBetween(start time.Time, end time.Time) []briefing.Evidence {
	return Since(l.entries, start)[:countBefore(Since(l.entries, start), end)]
}

func countBefore(items []briefing.Evidence, end time.Time) int {
	count := 0
	for _, item := range items {
		if item.ObservedAt.Before(end) {
			count++
		}
	}
	return count
}

func (l Ledger) Quality() Quality { return Assess(l.entries) }
