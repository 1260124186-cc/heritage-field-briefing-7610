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

func TestHighRiskPreviewKeepsSafetyReviewer(t *testing.T) {
	handler := New(field.NewService()).Handler()
	now := time.Now().UTC()
	body, _ := json.Marshal(map[string]any{"site":"North Vault","topic":"access scan","risk":"high","starts_at":now.Add(-time.Minute),"ends_at":now.Add(time.Hour)})
	created := httptest.NewRecorder(); handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(body)))
	var briefing struct { ID string `json:"id"` }; if err := json.Unmarshal(created.Body.Bytes(), &briefing); err != nil { t.Fatal(err) }
	for _, entry := range []map[string]any{{"source":"field notebook","summary":"seal visible","reliability":82},{"source":"site image","summary":"seal confirmed","reliability":87}} {
		body, _ = json.Marshal(entry); response := httptest.NewRecorder(); handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/briefings/"+briefing.ID+"/evidence", bytes.NewReader(body))); if response.Code != http.StatusCreated { t.Fatalf("evidence = %d", response.Code) }
	}
	preview := httptest.NewRecorder(); handler.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/briefings/"+briefing.ID+"/preview", nil))
	var result struct { Bulletin struct { Audience []string `json:"audience"` } `json:"bulletin"` }; if err := json.Unmarshal(preview.Body.Bytes(), &result); err != nil { t.Fatal(err) }
	for _, name := range result.Bulletin.Audience { if name == "site safety reviewer" { return } }
	t.Fatalf("preview audience = %v, want site safety reviewer", result.Bulletin.Audience)
}
