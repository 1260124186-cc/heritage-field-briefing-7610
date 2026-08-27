package briefing

import (
	"testing"
	"time"
)

func TestWindowContainsStartAndExcludesEnd(t *testing.T) {
	start := time.Date(2026, 8, 27, 8, 0, 0, 0, time.UTC)
	window, err := NewWindow(start, start.Add(time.Hour))
	if err != nil { t.Fatalf("new window: %v", err) }
	if !window.Contains(start) { t.Fatal("window should contain start") }
	if window.Contains(start.Add(time.Hour)) { t.Fatal("window should exclude end") }
}

