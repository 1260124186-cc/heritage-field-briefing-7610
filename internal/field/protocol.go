package field

import (
	"sort"
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
)

type Step struct {
	ID          string    `json:"id"`
	Label       string    `json:"label"`
	Required    bool      `json:"required"`
	Completed   bool      `json:"completed"`
	CompletedAt time.Time `json:"completed_at"`
}

type Protocol struct {
	BriefingID string    `json:"briefing_id"`
	Name       string    `json:"name"`
	Steps      []Step    `json:"steps"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func NewProtocol(item briefing.Briefing) Protocol {
	steps := []Step{{ID: "confirm-window", Label: "Confirm the work window", Required: true}, {ID: "review-evidence", Label: "Review evidence sources", Required: true}, {ID: "brief-crew", Label: "Brief the field crew", Required: true}}
	if item.Risk == briefing.RiskHigh {
		steps = append(steps, Step{ID: "safety-review", Label: "Confirm safety review", Required: true})
	}
	return Protocol{BriefingID: item.ID, Name: item.Site + " field protocol", Steps: steps, UpdatedAt: item.UpdatedAt}
}

func (p Protocol) Complete(id string, at time.Time) Protocol {
	next := p
	next.Steps = append([]Step(nil), p.Steps...)
	for index := range next.Steps {
		if next.Steps[index].ID == id {
			next.Steps[index].Completed = true
			next.Steps[index].CompletedAt = at.UTC()
		}
	}
	next.UpdatedAt = at.UTC()
	return next
}

func (p Protocol) RequiredComplete() bool {
	for _, step := range p.Steps {
		if step.Required && !step.Completed {
			return false
		}
	}
	return true
}

func (p Protocol) Progress() int {
	if len(p.Steps) == 0 {
		return 100
	}
	completed := 0
	for _, step := range p.Steps {
		if step.Completed {
			completed++
		}
	}
	return completed * 100 / len(p.Steps)
}

func (p Protocol) Missing() []Step {
	result := make([]Step, 0)
	for _, step := range p.Steps {
		if step.Required && !step.Completed {
			result = append(result, step)
		}
	}
	return result
}

func (p Protocol) Find(id string) (Step, bool) {
	for _, step := range p.Steps {
		if step.ID == id {
			return step, true
		}
	}
	return Step{}, false
}

func (p Protocol) Labels() []string {
	result := make([]string, 0, len(p.Steps))
	for _, step := range p.Steps {
		result = append(result, step.Label)
	}
	sort.Strings(result)
	return result
}

func (p Protocol) Summary() string {
	status := "incomplete"
	if p.RequiredComplete() {
		status = "complete"
	}
	return p.Name + ": " + status + " (" + strings.Join(p.Labels(), "; ") + ")"
}

func ProtocolFor(item briefing.Briefing, at time.Time) Protocol {
	value := NewProtocol(item)
	value.UpdatedAt = at.UTC()
	return value
}

func MandatoryIDs(item briefing.Briefing) []string {
	value := NewProtocol(item)
	result := make([]string, 0, len(value.Steps))
	for _, step := range value.Steps {
		if step.Required {
			result = append(result, step.ID)
		}
	}
	return result
}

func IsMandatory(item Step) bool { return item.Required }

func CompletedCount(p Protocol) int {
	total := 0
	for _, step := range p.Steps {
		if step.Completed {
			total++
		}
	}
	return total
}
