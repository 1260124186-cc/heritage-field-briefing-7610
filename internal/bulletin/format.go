package bulletin

import (
	"encoding/json"
	"strings"

	"heritage-field-briefing/internal/briefing"
)

func Plain(item briefing.Bulletin) string {
	return item.Headline + "\n" + item.Body + "\nAudience: " + strings.Join(item.Audience, ", ")
}

func Compact(item briefing.Bulletin) string { return item.Headline + " | " + item.Body }

func Marshal(item briefing.Bulletin) ([]byte, error) { return json.Marshal(item) }

func HasSafetyReminder(item briefing.Bulletin) bool {
	return strings.Contains(item.Body, "safety reviewer")
}

func AudienceLabel(item briefing.Bulletin) string { return strings.Join(item.Audience, ", ") }
