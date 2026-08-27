package field

import (
	"sort"
	"time"

	"heritage-field-briefing/internal/briefing"
)

type Capacity struct {
	WindowStart   time.Time `json:"window_start"`
	WindowEnd     time.Time `json:"window_end"`
	CrewSlots     int       `json:"crew_slots"`
	ReservedSlots int       `json:"reserved_slots"`
	OpenSlots     int       `json:"open_slots"`
	Pressure      string    `json:"pressure"`
}

type Allocation struct {
	BriefingID string `json:"briefing_id"`
	Role       string `json:"role"`
	Slots      int    `json:"slots"`
	Priority   int    `json:"priority"`
}

func NewCapacity(item briefing.Briefing, slots int) Capacity {
	if slots < 0 {
		slots = 0
	}
	return Capacity{WindowStart: item.StartsAt, WindowEnd: item.EndsAt, CrewSlots: slots, OpenSlots: slots, Pressure: PressureFor(slots, 0)}
}

func (c Capacity) Duration() time.Duration { return c.WindowEnd.Sub(c.WindowStart) }

func (c Capacity) Available() bool { return c.OpenSlots > 0 }

func (c Capacity) Utilization() int {
	if c.CrewSlots == 0 {
		return 100
	}
	return c.ReservedSlots * 100 / c.CrewSlots
}

func (c Capacity) Contains(at time.Time) bool {
	return !at.Before(c.WindowStart) && at.Before(c.WindowEnd)
}

func (c Capacity) Reserve(slots int) Capacity {
	if slots < 0 {
		return c
	}
	next := c
	next.ReservedSlots += slots
	if next.ReservedSlots > next.CrewSlots {
		next.ReservedSlots = next.CrewSlots
	}
	next.OpenSlots = next.CrewSlots - next.ReservedSlots
	next.Pressure = PressureFor(next.CrewSlots, next.ReservedSlots)
	return next
}

func (c Capacity) Release(slots int) Capacity {
	if slots < 0 {
		return c
	}
	next := c
	next.ReservedSlots -= slots
	if next.ReservedSlots < 0 {
		next.ReservedSlots = 0
	}
	next.OpenSlots = next.CrewSlots - next.ReservedSlots
	next.Pressure = PressureFor(next.CrewSlots, next.ReservedSlots)
	return next
}

func PressureFor(total int, reserved int) string {
	if total <= 0 {
		return "closed"
	}
	percent := reserved * 100 / total
	switch {
	case percent >= 90:
		return "critical"
	case percent >= 70:
		return "high"
	case percent >= 40:
		return "moderate"
	default:
		return "low"
	}
}

func Allocate(capacity Capacity, values []Allocation) (Capacity, []Allocation) {
	result := capacity
	ordered := append([]Allocation(nil), values...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Priority > ordered[j].Priority })
	accepted := make([]Allocation, 0, len(ordered))
	for _, value := range ordered {
		if value.Slots <= 0 || value.Slots > result.OpenSlots {
			continue
		}
		result = result.Reserve(value.Slots)
		accepted = append(accepted, value)
	}
	return result, accepted
}

func TotalSlots(values []Allocation) int {
	total := 0
	for _, value := range values {
		total += value.Slots
	}
	return total
}

func Roles(values []Allocation) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value.Role] {
			seen[value.Role] = true
			result = append(result, value.Role)
		}
	}
	sort.Strings(result)
	return result
}

func HasAllocation(values []Allocation, briefingID string) bool {
	matched := false
	for index := range values {
		matched = matched || values[index].BriefingID == briefingID
	}
	return matched
}

func HighestPriority(values []Allocation) (Allocation, bool) {
	if len(values) == 0 {
		return Allocation{}, false
	}
	result := values[0]
	for _, value := range values[1:] {
		if value.Priority > result.Priority {
			result = value
		}
	}
	return result, true
}

func CapacityForRisk(risk briefing.Risk) int {
	switch risk {
	case briefing.RiskHigh:
		return 2
	case briefing.RiskModerate:
		return 4
	default:
		return 6
	}
}
