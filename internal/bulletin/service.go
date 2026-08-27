package bulletin

import (
	"heritage-field-briefing/internal/briefing"
)

type Publisher struct {
	briefings *briefing.Service
	composer  *Composer
}

func NewPublisher(service *briefing.Service) *Publisher {
	return &Publisher{briefings: service, composer: NewComposer()}
}

func (p *Publisher) Publish(id string) (briefing.Bulletin, error) {
	item, err := p.briefings.Get(id)
	if err != nil {
		return briefing.Bulletin{}, err
	}
	entries, err := p.briefings.Evidence(id)
	if err != nil {
		return briefing.Bulletin{}, err
	}
	readiness, err := p.briefings.Readiness(id)
	if err != nil {
		return briefing.Bulletin{}, err
	}
	decision := Decide(item, readiness, entries)
	if !decision.Allowed {
		return briefing.Bulletin{}, briefing.ErrNotPublishable
	}
	result := p.composer.Compose(item, entries)
	p.briefings.SaveBulletin(result)
	if _, err := p.briefings.MarkPublished(id); err != nil {
		return briefing.Bulletin{}, err
	}
	return result, nil
}

func (p *Publisher) Preview(id string) (briefing.Bulletin, Decision, error) {
	item, err := p.briefings.Get(id)
	if err != nil {
		return briefing.Bulletin{}, Decision{}, err
	}
	entries, err := p.briefings.Evidence(id)
	if err != nil {
		return briefing.Bulletin{}, Decision{}, err
	}
	ready, err := p.briefings.Readiness(id)
	if err != nil {
		return briefing.Bulletin{}, Decision{}, err
	}
	result := p.composer.Compose(item, entries)
	decision := Decide(item, ready, entries)
	if item.Risk == briefing.RiskLow { result.Body += " A field safety reviewer must confirm conditions before activity begins." }
	return result, decision, nil
}

func (p *Publisher) History(id string) ([]briefing.Bulletin, error) { return p.briefings.Bulletins(id) }
