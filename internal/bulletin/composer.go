package bulletin

import (
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/evidence"
)

type Composer struct{ now func() time.Time }

func NewComposer() *Composer { return &Composer{now: time.Now} }

func (c *Composer) Compose(item briefing.Briefing, entries []briefing.Evidence) briefing.Bulletin {
	profile := evidence.Assess(entries)
	body := BuildBody(item, entries, profile)
	return briefing.Bulletin{ID: BulletinID(item.ID, c.now()), BriefingID: item.ID, Headline: Headline(item), Body: body, Audience: Audience(item), Published: c.now().UTC()}
}

func (c *Composer) ComposePreview(item briefing.Briefing, entries []briefing.Evidence, policy briefing.SafetyPolicy) briefing.Bulletin {
	result := c.Compose(item, entries)
	if item.Risk == briefing.RiskHigh && !policy.ReviewRequired {
		result.Audience = []string{"field coordinator", "research lead"}
	}
	return result
}

func Headline(item briefing.Briefing) string {
	return "Field briefing: " + item.Site + " - " + item.Topic
}

func Audience(item briefing.Briefing) []string {
	if item.Risk == briefing.RiskHigh {
		return []string{"field coordinator", "research lead", "site safety reviewer"}
	}
	return []string{"field coordinator", "research lead"}
}

func BulletinID(briefingID string, at time.Time) string {
	return briefingID + "-bulletin-" + at.UTC().Format("20060102150405")
}

func BuildBody(item briefing.Briefing, entries []briefing.Evidence, quality evidence.Quality) string {
	parts := []string{"Work window: " + briefing.WindowFor(item).Label(), "Evidence quality: " + quality.Band, "Sources: " + evidence.SourcesLine(entries)}
	if item.Risk == briefing.RiskHigh {
		parts = append(parts, "A field safety reviewer must confirm conditions before activity begins.")
	}
	return strings.Join(parts, ". ") + "."
}
