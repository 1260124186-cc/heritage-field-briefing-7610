package field

import (
	"sort"
	"time"

	"heritage-field-briefing/internal/briefing"
)

type Event struct {
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
}

func Timeline(snapshot briefing.Snapshot) []Event {
	events := []Event{{At: snapshot.Briefing.CreatedAt, Kind: "briefing-created", Detail: snapshot.Briefing.Site}}
	for _, item := range snapshot.Evidence {
		events = append(events, Event{At: item.ObservedAt, Kind: "evidence-observed", Detail: item.Source})
	}
	for _, item := range snapshot.Bulletins {
		events = append(events, Event{At: item.Published, Kind: "bulletin-published", Detail: item.Headline})
	}
	sort.Slice(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	return events
}

func LatestEvent(events []Event) (Event, bool) {
	if len(events) == 0 {
		return Event{}, false
	}
	return events[len(events)-1], true
}

func EventsAfter(events []Event, at time.Time) []Event {
	result := make([]Event, 0)
	for _, event := range events {
		if event.At.After(at) {
			result = append(result, event)
		}
	}
	return result
}

func CountKind(events []Event, kind string) int {
	count := 0
	for _, event := range events {
		if event.Kind == kind {
			count++
		}
	}
	return count
}

func Duration(events []Event) time.Duration {
	if len(events) < 2 {
		return 0
	}
	return events[len(events)-1].At.Sub(events[0].At)
}
