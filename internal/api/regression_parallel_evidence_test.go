package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"heritage-field-briefing/internal/field"
)

func TestParallelEvidenceRegistrationKeepsEveryEntry(t *testing.T) {
	handler := New(field.NewService()).Handler()
	now := time.Now().UTC()
	briefingID := createEvidenceBriefing(t, handler, now)
	const workers = 20
	var group sync.WaitGroup
	statuses := make(chan int, workers)
	reads := make(chan struct{})
	go func() {
		defer close(reads)
		for index := 0; index < workers; index++ {
			request := httptest.NewRequest(http.MethodGet, "/briefings/"+briefingID, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
		}
	}()
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			body, err := json.Marshal(map[string]any{"source":"field survey","summary":"parallel marker","reliability":80 + index%10,"observed_at":now})
			if err != nil { statuses <- 0; return }
			request := httptest.NewRequest(http.MethodPost, "/briefings/"+briefingID+"/evidence", bytes.NewReader(body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			statuses <- response.Code
		}(index)
	}
	group.Wait(); <-reads; close(statuses)
	for status := range statuses { if status != http.StatusCreated { t.Fatalf("parallel evidence status = %d", status) } }
	request := httptest.NewRequest(http.MethodGet, "/briefings/"+briefingID, nil)
	response := httptest.NewRecorder(); handler.ServeHTTP(response, request)
	var snapshot struct { Evidence []map[string]any `json:"evidence"` }
	if err := json.Unmarshal(response.Body.Bytes(), &snapshot); err != nil { t.Fatal(err) }
	if len(snapshot.Evidence) != workers { t.Fatalf("evidence count = %d, want %d", len(snapshot.Evidence), workers) }
}

func TestSingleEvidenceRegistrationStillRespondsCreated(t *testing.T) {
	handler := New(field.NewService()).Handler(); now := time.Now().UTC(); briefingID := createEvidenceBriefing(t, handler, now)
	body, err := json.Marshal(map[string]any{"source":"field notebook","summary":"single marker","reliability":86,"observed_at":now}); if err != nil { t.Fatal(err) }
	request := httptest.NewRequest(http.MethodPost, "/briefings/"+briefingID+"/evidence", bytes.NewReader(body)); response := httptest.NewRecorder(); handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated { t.Fatalf("evidence status = %d", response.Code) }
}

func createEvidenceBriefing(t *testing.T, handler http.Handler, now time.Time) string {
	t.Helper(); body, err := json.Marshal(map[string]any{"site":"South Archive","topic":"entry review","starts_at":now.Add(-time.Minute),"ends_at":now.Add(time.Hour)}); if err != nil { t.Fatal(err) }
	request := httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(body)); response := httptest.NewRecorder(); handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated { t.Fatalf("create status = %d", response.Code) }
	var result struct { ID string `json:"id"` }; if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil { t.Fatal(err) }; return result.ID
}
