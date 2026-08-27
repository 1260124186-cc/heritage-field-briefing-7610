package field

import (
	"testing"
	"time"

	"heritage-field-briefing/internal/briefing"
)

func TestServicePublishesReadyBriefing(t *testing.T) {
	service := NewService()
	now := time.Now().UTC()
	item, err := service.Create(briefing.CreateInput{Site:"West Gallery",Topic:"surface review",StartsAt:now.Add(-time.Minute),EndsAt:now.Add(time.Hour),Risk:briefing.RiskLow})
	if err != nil { t.Fatalf("create briefing: %v", err) }
	for _, input := range []briefing.EvidenceInput{{Source:"field notebook",Summary:"marker visible",Reliability:82,ObservedAt:now},{Source:"site image",Summary:"detail matches",Reliability:88,ObservedAt:now}} {
		if _, err := service.AddEvidence(item.ID, input); err != nil { t.Fatalf("add evidence: %v", err) }
	}
	bulletin, err := service.Publish(item.ID)
	if err != nil { t.Fatalf("publish briefing: %v", err) }
	if bulletin.BriefingID != item.ID { t.Fatalf("bulletin briefing id = %q, want %q", bulletin.BriefingID, item.ID) }
}

func TestServiceRejectsInsufficientEvidence(t *testing.T) {
	service := NewService()
	now := time.Now().UTC()
	item, err := service.Create(briefing.CreateInput{Site:"South Passage",Topic:"edge review",StartsAt:now.Add(-time.Minute),EndsAt:now.Add(time.Hour),Risk:briefing.RiskModerate})
	if err != nil { t.Fatalf("create briefing: %v", err) }
	if _, err := service.AddEvidence(item.ID, briefing.EvidenceInput{Source:"field notebook",Summary:"one entry",Reliability:80,ObservedAt:now}); err != nil { t.Fatalf("add evidence: %v", err) }
	if _, err := service.Publish(item.ID); err == nil { t.Fatal("publish succeeded with insufficient evidence") }
}

