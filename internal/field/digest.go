package field

import (
	"sort"
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/evidence"
)

type Digest struct {
	BriefingID string    `json:"briefing_id"`
	Title      string    `json:"title"`
	Sections   []string  `json:"sections"`
	CreatedAt  time.Time `json:"created_at"`
}

func BuildDigest(snapshot briefing.Snapshot, at time.Time) Digest {
	quality := evidence.Assess(snapshot.Evidence)
	timeline := Timeline(snapshot)
	sections := []string{SnapshotLine(snapshot), EvidenceLine(snapshot.Evidence, quality), WindowLine(snapshot.Briefing), TimelineLine(timeline)}
	return Digest{BriefingID: snapshot.Briefing.ID, Title: "Field digest for " + snapshot.Briefing.Site, Sections: sections, CreatedAt: at.UTC()}
}

func SnapshotLine(snapshot briefing.Snapshot) string {
	return "State: " + briefing.StateLabel(snapshot.Briefing.State) + "; readiness: " + boolLabel(snapshot.Readiness.Publishable)
}

func EvidenceLine(items []briefing.Evidence, quality evidence.Quality) string {
	return "Evidence: " + quality.Band + "; sources: " + strings.Join(evidence.Sources(items), ", ")
}

func WindowLine(item briefing.Briefing) string { return "Window: " + briefing.WindowFor(item).Label() }

func TimelineLine(items []Event) string { return "Timeline entries: " + integer(len(items)) }

func Plain(value Digest) string { return value.Title + "\n" + strings.Join(value.Sections, "\n") }

func Contains(value Digest, text string) bool {
	return strings.Contains(strings.ToLower(Plain(value)), strings.ToLower(text))
}

func SortSections(value Digest) Digest {
	next := value
	next.Sections = append([]string(nil), value.Sections...)
	sort.Strings(next.Sections)
	return next
}

func SectionCount(value Digest) int { return len(value.Sections) }

func boolLabel(value bool) string {
	if value {
		return "ready"
	}
	return "not ready"
}

func integer(value int) string {
	return strings.TrimSpace(strings.Join([]string{strings.Repeat("", 0), time.Duration(value).String()}, ""))
}
