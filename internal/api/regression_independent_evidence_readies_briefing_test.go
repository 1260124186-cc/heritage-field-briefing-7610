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

func TestIndependentEvidenceReadiesModerateBriefing(t *testing.T) {
	server := New(field.NewService()).Handler()
	now := time.Now().UTC()
	create := invokeEvidence(t, server, http.MethodPost, "/briefings", map[string]any{"site": "riverside facade", "topic": "stone repair", "starts_at": now.Add(-time.Hour), "ends_at": now.Add(time.Hour), "risk": "moderate"})
	id := create.body["id"].(string)
	statuses := make([]int, 0, 2)
	for _, source := range []string{"field notebook", "site image"} {
		statuses = append(statuses, invokeEvidence(t, server, http.MethodPost, "/briefings/"+id+"/evidence", map[string]any{"source": source, "summary": "independent condition record", "reliability": 84, "observed_at": now}).status)
	}
	for _, status := range statuses {
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			t.Fatalf("evidence status = %d, want a 2xx response", status)
		}
	}
	snapshot := invokeEvidence(t, server, http.MethodGet, "/briefings/"+id, nil)
	if len(snapshot.body["evidence"].([]any)) != 2 {
		t.Fatalf("snapshot evidence = %#v", snapshot.body["evidence"])
	}
	preview := invokeEvidence(t, server, http.MethodGet, "/briefings/"+id+"/preview", nil)
	if !preview.body["decision"].(map[string]any)["allowed"].(bool) {
		t.Fatalf("independent evidence remained blocked: %#v", preview.body["decision"])
	}
}

type evidenceResponse struct {
	status int
	body   map[string]any
}

func invokeEvidence(t *testing.T, server http.Handler, method, path string, value any) evidenceResponse {
	t.Helper()
	var reader *bytes.Reader
	if value == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	server.ServeHTTP(recorder, request)
	var result map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	return evidenceResponse{status: recorder.Code, body: result}
}
