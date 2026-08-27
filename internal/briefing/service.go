package briefing

import "time"

type Service struct {
	store *Store
	now   func() time.Time
}

func NewService(store *Store) *Service { return &Service{store: store, now: time.Now} }

func (s *Service) Create(input CreateInput) (Briefing, error) {
	input = NormalizeCreate(input)
	if err := ValidateCreate(input); err != nil {
		return Briefing{}, err
	}
	now := s.now().UTC()
	item := Briefing{ID: s.store.NextID("briefing"), Site: input.Site, Topic: input.Topic, StartsAt: input.StartsAt, EndsAt: input.EndsAt, State: StateDraft, Risk: input.Risk, CreatedAt: now, UpdatedAt: now}
	s.store.PutBriefing(item)
	return item, nil
}

func (s *Service) Get(id string) (Briefing, error) {
	item, ok := s.store.GetBriefing(id)
	if !ok {
		return Briefing{}, ErrNotFound
	}
	return item, nil
}

func (s *Service) List() []Briefing { return s.store.ListBriefings() }

func (s *Service) AddEvidence(id string, input EvidenceInput) (Evidence, error) {
	return s.addEvidence(id, input)
}

func (s *Service) addEvidence(id string, input EvidenceInput) (Evidence, error) {
	item, err := s.Get(id)
	if err != nil {
		return Evidence{}, err
	}
	if !IsMutable(item) {
		return Evidence{}, ErrStateLocked
	}
	input = NormalizeEvidence(input, s.now())
	if err := ValidateEvidence(input); err != nil {
		return Evidence{}, err
	}
	evidence := Evidence{ID: s.store.NextID("evidence"), BriefingID: id, Source: input.Source, Summary: input.Summary, Reliability: input.Reliability, ObservedAt: input.ObservedAt, CreatedAt: s.now().UTC()}
	s.store.AddEvidence(evidence)
	s.refreshState(item)
	return evidence, nil
}

func (s *Service) Evidence(id string) ([]Evidence, error) {
	if _, err := s.Get(id); err != nil {
		return nil, err
	}
	return s.store.EvidenceFor(id), nil
}

func (s *Service) Readiness(id string) (Readiness, error) {
	item, err := s.Get(id)
	if err != nil {
		return Readiness{}, err
	}
	return ComputeReadiness(item, s.store.EvidenceFor(id), s.now()), nil
}

func (s *Service) Snapshot(id string) (Snapshot, error) {
	item, err := s.Get(id)
	if err != nil {
		return Snapshot{}, err
	}
	evidence := s.store.EvidenceFor(id)
	return Snapshot{Briefing: item, Evidence: evidence, Readiness: ComputeReadiness(item, evidence, s.now()), Bulletins: s.store.BulletinsFor(id)}, nil
}

func (s *Service) SaveBulletin(item Bulletin) { s.store.AddBulletin(item) }
func (s *Service) Bulletins(id string) ([]Bulletin, error) {
	if _, err := s.Get(id); err != nil {
		return nil, err
	}
	return s.store.BulletinsFor(id), nil
}

func (s *Service) MarkPublished(id string) (Briefing, error) {
	item, err := s.Get(id)
	if err != nil {
		return Briefing{}, err
	}
	if item.State == StatePublished {
		return Briefing{}, ErrAlreadyPublished
	}
	updated, err := Transition(item, StatePublished)
	if err != nil {
		return Briefing{}, err
	}
	updated.UpdatedAt = s.now().UTC()
	s.store.PutBriefing(updated)
	return updated, nil
}

func (s *Service) Seed(item Briefing, entries []Evidence) {
	s.store.PutBriefing(item)
	for _, entry := range entries {
		s.store.AddEvidence(entry)
	}
	s.refreshState(item)
}

func (s *Service) refreshState(item Briefing) {
	readiness := ComputeReadiness(item, s.store.EvidenceFor(item.ID), s.now())
	next := StateDraft
	if readiness.Publishable {
		next = StateReady
	}
	if item.State != StatePublished && item.State != StateArchived {
		item.State = next
		item.UpdatedAt = s.now().UTC()
		s.store.PutBriefing(item)
	}
}
