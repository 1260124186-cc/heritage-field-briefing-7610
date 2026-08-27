package briefing

import "time"

type State string

const (
	StateDraft     State = "draft"
	StateReady     State = "ready"
	StatePublished State = "published"
	StateArchived  State = "archived"
)

type Risk string

const (
	RiskLow      Risk = "low"
	RiskModerate Risk = "moderate"
	RiskHigh     Risk = "high"
)

type Briefing struct {
	ID        string    `json:"id"`
	Site      string    `json:"site"`
	Topic     string    `json:"topic"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	State     State     `json:"state"`
	Risk      Risk      `json:"risk"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Evidence struct {
	ID          string    `json:"id"`
	BriefingID  string    `json:"briefing_id"`
	Source      string    `json:"source"`
	Summary     string    `json:"summary"`
	Reliability int       `json:"reliability"`
	ObservedAt  time.Time `json:"observed_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type Readiness struct {
	BriefingID         string    `json:"briefing_id"`
	EvidenceCount      int       `json:"evidence_count"`
	AverageReliability int       `json:"average_reliability"`
	WindowOpen         bool      `json:"window_open"`
	Publishable        bool      `json:"publishable"`
	Reasons            []string  `json:"reasons"`
	ComputedAt         time.Time `json:"computed_at"`
}

type Bulletin struct {
	ID         string    `json:"id"`
	BriefingID string    `json:"briefing_id"`
	Headline   string    `json:"headline"`
	Body       string    `json:"body"`
	Audience   []string  `json:"audience"`
	Published  time.Time `json:"published_at"`
}

type SafetyPolicy struct {
	ReviewRequired bool
}

type CreateInput struct {
	Site     string    `json:"site"`
	Topic    string    `json:"topic"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Risk     Risk      `json:"risk"`
}

type EvidenceInput struct {
	Source      string    `json:"source"`
	Summary     string    `json:"summary"`
	Reliability int       `json:"reliability"`
	ObservedAt  time.Time `json:"observed_at"`
}

type Snapshot struct {
	Briefing  Briefing   `json:"briefing"`
	Evidence  []Evidence `json:"evidence"`
	Readiness Readiness  `json:"readiness"`
	Bulletins []Bulletin `json:"bulletins"`
}
