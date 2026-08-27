package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"heritage-field-briefing/internal/field"
)

func TestModeratePreviewRetainsIndependentEvidenceSources(t *testing.T) {
	handler := New(field.NewService()).Handler(); now := time.Now().UTC()
	create, _ := json.Marshal(map[string]any{"site":"North Gallery", "topic":"masonry review", "risk":"moderate", "starts_at":now.Add(-time.Minute), "ends_at":now.Add(time.Hour)})
	created := httptest.NewRecorder(); handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(create)))
	var item struct{ ID string `json:"id"` }; if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil { t.Fatal(err) }
	for _, input := range []map[string]any{{"source":"field notebook","summary":"wall marker confirmed","reliability":84,"observed_at":now},{"source":"site image","summary":"catalogued image confirms marker","reliability":86,"observed_at":now}} {
		entry, _ := json.Marshal(input); response:=httptest.NewRecorder(); handler.ServeHTTP(response,httptest.NewRequest(http.MethodPost,"/briefings/"+item.ID+"/evidence",bytes.NewReader(entry))); if response.Code != http.StatusCreated { t.Fatalf("evidence = %d", response.Code) }
	}
	preview := httptest.NewRecorder(); handler.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/briefings/"+item.ID+"/preview", nil))
	var response struct{ Bulletin struct{ Body string `json:"body"` } `json:"bulletin"` }; if err := json.Unmarshal(preview.Body.Bytes(), &response); err != nil { t.Fatal(err) }
	if !strings.Contains(response.Bulletin.Body, "field notebook, site image") { t.Errorf("preview lost independent source trace: %q", response.Bulletin.Body) }
	if strings.Contains(response.Bulletin.Body, "unavailable") || strings.Contains(response.Bulletin.Body, "withheld") { t.Errorf("preview replaced source trace: %q", response.Bulletin.Body) }
}
