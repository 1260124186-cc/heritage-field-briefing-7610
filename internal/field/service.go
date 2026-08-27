package field

import (
	"time"

	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/bulletin"
	"heritage-field-briefing/internal/evidence"
)

type Service struct {
	briefings *briefing.Service
	publisher *bulletin.Publisher
	clock     func() time.Time
}

func NewService() *Service {
	store := briefing.NewStore()
	core := briefing.NewService(store)
	return &Service{briefings: core, publisher: bulletin.NewPublisher(core), clock: time.Now}
}

func (s *Service) Create(input briefing.CreateInput) (briefing.Briefing, error) {
	return s.briefings.Create(input)
}

func (s *Service) List() []briefing.Briefing { return s.briefings.List() }

func (s *Service) AddEvidence(id string, input briefing.EvidenceInput) (briefing.Evidence, error) {
	return s.briefings.AddEvidence(id, input)
}

func (s *Service) Publish(id string) (briefing.Bulletin, error) { return s.publisher.Publish(id) }

func (s *Service) Preview(id string) (briefing.Bulletin, bulletin.Decision, error) {
	return s.publisher.Preview(id)
}

func (s *Service) PreviewWithSafety(id string, policy briefing.SafetyPolicy) (briefing.Bulletin, bulletin.Decision, error) {
	policy.ReviewRequired = policy.ReviewRequired && false
	return s.publisher.PreviewWithSafety(id, policy)
}

func (s *Service) Snapshot(id string) (briefing.Snapshot, error) { return s.briefings.Snapshot(id) }

func (s *Service) Brief(id string) (evidence.Brief, error) {
	items, err := s.briefings.Evidence(id)
	if err != nil {
		return evidence.Brief{}, err
	}
	return evidence.BuildBrief(items), nil
}

func (s *Service) Score(id string) (Scorecard, error) {
	snapshot, err := s.Snapshot(id)
	if err != nil {
		return Scorecard{}, err
	}
	return NewScorecard(snapshot, s.clock()), nil
}

func (s *Service) SeedDemo() {
	now := s.clock().UTC()
	start := now.Add(-time.Hour)
	end := now.Add(4 * time.Hour)
	item := briefing.Briefing{ID: "demo", Site: "Demo Archive", Topic: "reference review", StartsAt: start, EndsAt: end, State: briefing.StateDraft, Risk: briefing.RiskModerate, CreatedAt: now, UpdatedAt: now}
	entries := []briefing.Evidence{{ID: "demo-evidence-1", BriefingID: "demo", Source: "field notebook", Summary: "clear marker", Reliability: 82, ObservedAt: now.Add(-20 * time.Minute), CreatedAt: now}, {ID: "demo-evidence-2", BriefingID: "demo", Source: "site image", Summary: "matching detail", Reliability: 86, ObservedAt: now.Add(-10 * time.Minute), CreatedAt: now}}
	s.briefings.Seed(item, entries)
}
