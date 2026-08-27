package field

import (
	"sort"
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
)

type PlanState string

const (
	PlanDraft  PlanState = "draft"
	PlanActive PlanState = "active"
	PlanPaused PlanState = "paused"
	PlanClosed PlanState = "closed"
)

type Task struct {
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	Role       string        `json:"role"`
	Estimate   time.Duration `json:"estimate"`
	State      PlanState     `json:"state"`
	DependsOn  []string      `json:"depends_on"`
	StartedAt  time.Time     `json:"started_at"`
	FinishedAt time.Time     `json:"finished_at"`
}

type Plan struct {
	BriefingID string    `json:"briefing_id"`
	Tasks      []Task    `json:"tasks"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func NewPlan(item briefing.Briefing, at time.Time) Plan {
	return Plan{BriefingID: item.ID, CreatedAt: at.UTC(), UpdatedAt: at.UTC(), Tasks: []Task{
		{ID: "arrival", Title: "Confirm arrival at the site", Role: "field coordinator", Estimate: 20 * time.Minute, State: PlanDraft},
		{ID: "evidence-review", Title: "Review supporting evidence", Role: "research lead", Estimate: 30 * time.Minute, State: PlanDraft, DependsOn: []string{"arrival"}},
		{ID: "briefing", Title: "Brief the field crew", Role: "field coordinator", Estimate: 15 * time.Minute, State: PlanDraft, DependsOn: []string{"evidence-review"}},
	}}
}

func (p Plan) Add(item Task, at time.Time) Plan {
	next := p
	next.Tasks = append(append([]Task(nil), p.Tasks...), item)
	next.UpdatedAt = at.UTC()
	return next
}

func (p Plan) Find(id string) (Task, bool) {
	for index := range p.Tasks {
		item := p.Tasks[index]
		if item.ID == id {
			return item, true
		}
	}
	return Task{}, false
}

func (p Plan) Start(id string, at time.Time) Plan { return p.setState(id, PlanActive, at) }

func (p Plan) Pause(id string, at time.Time) Plan { return p.setState(id, PlanPaused, at) }

func (p Plan) Finish(id string, at time.Time) Plan { return p.setState(id, PlanClosed, at) }

func (p Plan) setState(id string, state PlanState, at time.Time) Plan {
	next := p
	next.Tasks = append([]Task(nil), p.Tasks...)
	for index := range next.Tasks {
		if next.Tasks[index].ID == id {
			next.Tasks[index].State = state
			if state == PlanActive {
				next.Tasks[index].StartedAt = at.UTC()
			}
			if state == PlanClosed {
				next.Tasks[index].FinishedAt = at.UTC()
			}
		}
	}
	next.UpdatedAt = at.UTC()
	return next
}

func (p Plan) Ready(id string) bool {
	task, ok := p.Find(id)
	if !ok {
		return false
	}
	for _, dependency := range task.DependsOn {
		candidate, exists := p.Find(dependency)
		if !exists || candidate.State != PlanClosed {
			return false
		}
	}
	return true
}

func (p Plan) ReadyTasks() []Task {
	result := make([]Task, 0)
	for _, item := range p.Tasks {
		if item.State == PlanDraft && p.Ready(item.ID) {
			result = append(result, item)
		}
	}
	return result
}

func (p Plan) OpenTasks() []Task {
	result := make([]Task, 0)
	for _, item := range p.Tasks {
		if item.State != PlanClosed {
			result = append(result, item)
		}
	}
	return result
}

func (p Plan) Completion() int {
	if len(p.Tasks) == 0 {
		return 100
	}
	closed := 0
	for _, item := range p.Tasks {
		if item.State == PlanClosed {
			closed++
		}
	}
	return closed * 100 / len(p.Tasks)
}

func (p Plan) EstimatedDuration() time.Duration {
	total := time.Duration(0)
	for _, item := range p.Tasks {
		total += item.Estimate
	}
	return total
}

func (p Plan) Roles() []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(p.Tasks))
	for _, item := range p.Tasks {
		if !seen[item.Role] {
			seen[item.Role] = true
			result = append(result, item.Role)
		}
	}
	sort.Strings(result)
	return result
}

func (p Plan) Outline() string {
	labels := make([]string, 0, len(p.Tasks))
	for _, item := range p.Tasks {
		labels = append(labels, item.Title)
	}
	return strings.Join(labels, "; ")
}

func IsClosed(item Task) bool { return item.State == PlanClosed }

func IsRunning(item Task) bool { return item.State == PlanActive }

func IsPaused(item Task) bool { return item.State == PlanPaused }

func StateName(value PlanState) string { return string(value) }

func TaskCount(value Plan) int { return len(value.Tasks) }

func DependencyCount(item Task) int { return len(item.DependsOn) }
