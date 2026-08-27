package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"heritage-field-briefing/internal/field"
)

func TestIncompleteModerateAndHighPreviewStaysBlocked(t *testing.T) {
	for _, risk := range []string{"moderate", "high"} { t.Run(risk, func(t *testing.T) {
		handler := New(field.NewService()).Handler(); now := time.Now().UTC()
		body, _ := json.Marshal(map[string]any{"site":"South Gallery","topic":"access review","risk":risk,"starts_at":now.Add(-time.Minute),"ends_at":now.Add(time.Hour)})
		created := httptest.NewRecorder(); handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(body)))
		var briefing struct { ID string `json:"id"` }; if err := json.Unmarshal(created.Body.Bytes(), &briefing); err != nil { t.Fatal(err) }
		body, _ = json.Marshal(map[string]any{"source":"field notebook","summary":"single entry","reliability":84}); evidence := httptest.NewRecorder(); handler.ServeHTTP(evidence, httptest.NewRequest(http.MethodPost, "/briefings/"+briefing.ID+"/evidence", bytes.NewReader(body))); if evidence.Code != http.StatusCreated { t.Fatalf("evidence = %d", evidence.Code) }
		preview := httptest.NewRecorder(); handler.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/briefings/"+briefing.ID+"/preview", nil)); var result struct { Decision struct { Allowed bool `json:"allowed"` } `json:"decision"` }; if err := json.Unmarshal(preview.Body.Bytes(), &result); err != nil { t.Fatal(err) }
		if result.Decision.Allowed { t.Fatalf("%s preview allowed incomplete briefing", risk) }
	}) }
}
