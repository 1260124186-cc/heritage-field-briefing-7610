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

func TestLowRiskPreviewDoesNotInventSafetyReview(t *testing.T) {
	handler := New(field.NewService()).Handler()
	now := time.Now().UTC()
	create, _ := json.Marshal(map[string]any{"site": "East Path", "topic": "surface check", "risk": "low", "starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour)})
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(create)))
	var item struct{ ID string `json:"id"` }
	if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil { t.Fatal(err) }
	for _, source := range []string{"field notebook", "site image"} {
		entry, _ := json.Marshal(map[string]any{"source": source, "summary": "clear marker", "reliability": 82, "observed_at": now})
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/briefings/"+item.ID+"/evidence", bytes.NewReader(entry)))
		if response.Code != http.StatusCreated { t.Fatalf("evidence = %d", response.Code) }
	}
	preview := httptest.NewRecorder()
	handler.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/briefings/"+item.ID+"/preview", nil))
	var response struct {
		Bulletin struct { Body string `json:"body"`; Audience []string `json:"audience"` } `json:"bulletin"`
		Decision struct { Reasons []string `json:"reasons"` } `json:"decision"`
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &response); err != nil { t.Fatal(err) }
	for _, person := range response.Bulletin.Audience { if person == "site safety reviewer" { t.Errorf("low-risk preview added safety reviewer: %#v", response.Bulletin.Audience) } }
	if strings.Contains(response.Bulletin.Body, "safety reviewer") { t.Errorf("low-risk preview added safety body reminder: %q", response.Bulletin.Body) }
	for _, reason := range response.Decision.Reasons { if strings.Contains(reason, "safety reviewer") { t.Errorf("low-risk preview added safety reason: %#v", response.Decision.Reasons) } }
}
