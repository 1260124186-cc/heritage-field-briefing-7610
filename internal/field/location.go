package field

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"heritage-field-briefing/internal/briefing"
)

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Location struct {
	Site        string     `json:"site"`
	Coordinate  Coordinate `json:"coordinate"`
	Zone        string     `json:"zone"`
	AccessNotes []string   `json:"access_notes"`
}

type Landmark struct {
	Name       string     `json:"name"`
	Coordinate Coordinate `json:"coordinate"`
	Category   string     `json:"category"`
}

func NewLocation(site string, latitude float64, longitude float64, zone string) Location {
	return Location{Site: strings.TrimSpace(site), Coordinate: Coordinate{Latitude: latitude, Longitude: longitude}, Zone: strings.TrimSpace(zone), AccessNotes: make([]string, 0)}
}

func LocationFor(item briefing.Briefing) Location { return NewLocation(item.Site, 0, 0, "unspecified") }

func (l Location) Valid() bool {
	return strings.TrimSpace(l.Site) != "" && l.Coordinate.Latitude >= -90 && l.Coordinate.Latitude <= 90 && l.Coordinate.Longitude >= -180 && l.Coordinate.Longitude <= 180
}

func (l Location) AddAccessNote(note string) Location {
	next := l
	note = strings.TrimSpace(note)
	if note != "" {
		next.AccessNotes = append(append([]string(nil), l.AccessNotes...), note)
	}
	return next
}

func (l Location) Label() string {
	if l.Zone == "" {
		return l.Site
	}
	return l.Site + " (" + l.Zone + ")"
}

func (l Location) HasNote(text string) bool {
	for _, note := range l.AccessNotes {
		if strings.Contains(strings.ToLower(note), strings.ToLower(text)) {
			return true
		}
	}
	return false
}

func Distance(left Coordinate, right Coordinate) float64 {
	latitude := left.Latitude - right.Latitude
	longitude := left.Longitude - right.Longitude
	return math.Sqrt(latitude*latitude + longitude*longitude)
}

func Nearest(origin Coordinate, values []Landmark) (Landmark, bool) {
	if len(values) == 0 {
		return Landmark{}, false
	}
	result := values[0]
	distance := Distance(origin, result.Coordinate)
	for _, value := range values[1:] {
		candidate := Distance(origin, value.Coordinate)
		if candidate < distance {
			result = value
			distance = candidate
		}
	}
	return result, true
}

func Categories(values []Landmark) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		category := strings.TrimSpace(value.Category)
		if category != "" && !seen[category] {
			seen[category] = true
			result = append(result, category)
		}
	}
	sort.Strings(result)
	return result
}

func InZone(values []Landmark, category string) []Landmark {
	result := make([]Landmark, 0)
	for _, value := range values {
		if value.Category == category {
			result = append(result, value)
		}
	}
	return result
}

func IsNear(left Coordinate, right Coordinate, limit float64) bool {
	return Distance(left, right) <= limit
}

func CoordinateLabel(value Coordinate) string {
	return strings.TrimSpace(strings.Join([]string{decimal(value.Latitude), decimal(value.Longitude)}, ", "))
}

func decimal(value float64) string {
	return strconv.FormatFloat(value, 'f', 4, 64)
}
