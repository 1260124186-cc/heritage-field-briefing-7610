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

func TestPreviewDoesNotPublishOrLockModerateBriefing(t *testing.T) {
	server := New(field.NewService()).Handler()
	now := time.Now().UTC()
	created := callPreviewAPI(t, server, http.MethodPost, "/briefings", map[string]any{
		"site": "north gallery", "topic": "masonry review", "starts_at": now.Add(-time.Hour), "ends_at": now.Add(time.Hour), "risk": "moderate",
	})
	briefing := created["id"].(string)
	for _, source := range []string{"field notebook", "site image"} {
		response := callPreviewAPI(t, server, http.MethodPost, "/briefings/"+briefing+"/evidence", map[string]any{
			"source": source, "summary": "independent record", "reliability": 86, "observed_at": now,
		})
		if response["id"] == "" {
			t.Fatalf("evidence response did not include an id")
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/briefings/"+briefing+"/preview", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("preview status = %d, want %d", response.Code, http.StatusOK)
	}
	var preview struct {
		Bulletin struct {
			Audience []string `json:"audience"`
		} `json:"bulletin"`
	}
	if err := json.NewDecoder(response.Body).Decode(&preview); err != nil {
		t.Fatal(err)
	}
	for _, audience := range preview.Bulletin.Audience {
		if audience == "site safety reviewer" {
			t.Fatal("moderate preview unexpectedly includes a safety reviewer")
		}
	}

	snapshot := callPreviewAPI(t, server, http.MethodGet, "/briefings/"+briefing, nil)
	if snapshot["briefing"].(map[string]any)["state"] != "ready" {
		t.Fatalf("preview changed briefing state: %#v", snapshot["briefing"])
	}
	if bulletins, ok := snapshot["bulletins"].([]any); ok && len(bulletins) != 0 {
		t.Fatalf("preview persisted bulletin history: %#v", bulletins)
	}
	callPreviewAPI(t, server, http.MethodPost, "/briefings/"+briefing+"/evidence", map[string]any{
		"source": "field survey", "summary": "follow-up record", "reliability": 88, "observed_at": now,
	})
}

func callPreviewAPI(t *testing.T, server http.Handler, method, path string, payload any) map[string]any {
	t.Helper()
	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, body)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code < 200 || response.Code >= 300 {
		t.Fatalf("%s %s status = %d: %s", method, path, response.Code, response.Body.String())
	}
	var decoded map[string]any
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}
