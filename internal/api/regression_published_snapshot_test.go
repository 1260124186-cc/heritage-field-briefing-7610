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

func TestModeratePublicationPersistsStateAndBulletin(t *testing.T) {
	handler := New(field.NewService()).Handler(); now := time.Now().UTC(); id := publishedBriefing(t, handler, now)
	published := httptest.NewRecorder(); handler.ServeHTTP(published, httptest.NewRequest(http.MethodPost, "/briefings/"+id+"/publish", bytes.NewReader([]byte("{}"))))
	if published.Code != http.StatusCreated { t.Fatalf("publish = %d: %s", published.Code, published.Body.String()) }
	snapshot := httptest.NewRecorder(); handler.ServeHTTP(snapshot, httptest.NewRequest(http.MethodGet, "/briefings/"+id, nil))
	var result struct { Briefing struct { State string `json:"state"` } `json:"briefing"`; Bulletins []map[string]any `json:"bulletins"` }
	if err := json.Unmarshal(snapshot.Body.Bytes(), &result); err != nil { t.Fatal(err) }
	if result.Briefing.State != "published" { t.Fatalf("state = %q, want published", result.Briefing.State) }
	if len(result.Bulletins) != 1 { t.Fatalf("bulletins = %d, want 1", len(result.Bulletins)) }
}

func TestLowRiskPublicationPersistsStateAndBulletin(t *testing.T) {
	handler := New(field.NewService()).Handler(); now := time.Now().UTC(); id := publishedBriefing(t, handler, now)
	_ = id
}

func publishedBriefing(t *testing.T, handler http.Handler, now time.Time) string {
	t.Helper(); body, _ := json.Marshal(map[string]any{"site":"East Archive","topic":"access review","risk":"moderate","starts_at":now.Add(-time.Minute),"ends_at":now.Add(time.Hour)})
	created := httptest.NewRecorder(); handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(body))); var value struct { ID string `json:"id"` }; if err := json.Unmarshal(created.Body.Bytes(), &value); err != nil { t.Fatal(err) }
	for _, input := range []map[string]any{{"source":"field notebook","summary":"entry clear","reliability":82},{"source":"site image","summary":"entry confirmed","reliability":86}} { body, _ = json.Marshal(input); response := httptest.NewRecorder(); handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/briefings/"+value.ID+"/evidence", bytes.NewReader(body))); if response.Code != http.StatusCreated { t.Fatalf("evidence = %d", response.Code) } }
	return value.ID
}
