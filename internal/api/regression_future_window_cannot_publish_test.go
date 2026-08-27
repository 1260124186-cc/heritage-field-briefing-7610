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

func TestFutureWindowStaysBlockedFromPreviewAndPublication(t *testing.T) {
	server := New(field.NewService()).Handler()
	now := time.Now().UTC()
	created := callFutureWindow(t, server, http.MethodPost, "/briefings", map[string]any{"site": "east courtyard", "topic": "stone alignment", "starts_at": now.Add(time.Hour), "ends_at": now.Add(3 * time.Hour), "risk": "moderate"})
	id := created["id"].(string)
	for _, source := range []string{"field notebook", "site image"} {
		callFutureWindow(t, server, http.MethodPost, "/briefings/"+id+"/evidence", map[string]any{"source": source, "summary": "prepared record", "reliability": 85, "observed_at": now})
	}
	preview := httptest.NewRecorder()
	server.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/briefings/"+id+"/preview", nil))
	if preview.Code != http.StatusOK {
		t.Fatalf("preview status = %d", preview.Code)
	}
	var body struct {
		Decision struct {
			Allowed bool `json:"allowed"`
		} `json:"decision"`
	}
	if err := json.NewDecoder(preview.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Decision.Allowed {
		t.Fatal("future window was allowed in preview")
	}
	publish := httptest.NewRecorder()
	server.ServeHTTP(publish, httptest.NewRequest(http.MethodPost, "/briefings/"+id+"/publish", nil))
	if publish.Code != http.StatusUnprocessableEntity {
		t.Fatalf("publish status = %d, want %d", publish.Code, http.StatusUnprocessableEntity)
	}
	snapshot := callFutureWindow(t, server, http.MethodGet, "/briefings/"+id, nil)
	if snapshot["briefing"].(map[string]any)["state"] != "draft" {
		t.Fatalf("future briefing state = %#v", snapshot["briefing"])
	}
	if bulletins, ok := snapshot["bulletins"].([]any); ok && len(bulletins) != 0 {
		t.Fatalf("future briefing wrote bulletin history: %#v", bulletins)
	}
}

func callFutureWindow(t *testing.T, server http.Handler, method, path string, value any) map[string]any {
	t.Helper()
	var body *bytes.Reader
	if value == nil {
		body = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(raw)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, body)
	request.Header.Set("Content-Type", "application/json")
	server.ServeHTTP(recorder, request)
	if recorder.Code < 200 || recorder.Code >= 300 {
		t.Fatalf("%s %s status = %d: %s", method, path, recorder.Code, recorder.Body.String())
	}
	var response map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}
