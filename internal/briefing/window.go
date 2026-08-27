package briefing

import "time"

type Window struct {
	Start time.Time
	End   time.Time
}

func NewWindow(start time.Time, end time.Time) (Window, error) {
	if err := ValidateWindow(start, end); err != nil {
		return Window{}, err
	}
	return Window{Start: start.UTC(), End: end.UTC()}, nil
}

func (w Window) Contains(at time.Time) bool {
	value := at.UTC()
	return !value.Before(w.Start) && value.Before(w.End)
}

func (w Window) Duration() time.Duration { return w.End.Sub(w.Start) }

func (w Window) Remaining(at time.Time) time.Duration {
	if at.After(w.End) {
		return 0
	}
	if at.Before(w.Start) {
		return w.Duration()
	}
	return w.End.Sub(at)
}

func (w Window) Overlaps(other Window) bool {
	return w.Start.Before(other.End) && other.Start.Before(w.End)
}

func (w Window) Shift(by time.Duration) Window {
	return Window{Start: w.Start.Add(by), End: w.End.Add(by)}
}

func (w Window) Label() string {
	return w.Start.Format(time.RFC3339) + " to " + w.End.Format(time.RFC3339)
}

func WindowFor(item Briefing) Window { return Window{Start: item.StartsAt, End: item.EndsAt} }
