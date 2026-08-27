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

func TestParallelBriefingCreationKeepsEveryRequest(t *testing.T) {
	handler := New(field.NewService()).Handler()
	now := time.Now().UTC()
	const workers = 24
	var group sync.WaitGroup
	responses := make(chan int, workers)
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			payload := map[string]any{"site": "North Gallery", "topic": "parallel field review", "risk": "moderate", "starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour)}
			body, err := json.Marshal(payload)
			if err != nil {
				responses <- 0
				return
			}
			request := httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			responses <- response.Code
		}(index)
	}
	group.Wait()
	close(responses)
	for status := range responses {
		if status != http.StatusCreated {
			t.Fatalf("parallel create status = %d, want %d", status, http.StatusCreated)
		}
	}
	listRequest := httptest.NewRequest(http.MethodGet, "/briefings", nil)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, listRequest)
	var briefings []map[string]any
	if err := json.Unmarshal(listResponse.Body.Bytes(), &briefings); err != nil {
		t.Fatal(err)
	}
	if len(briefings) != workers {
		t.Fatalf("stored briefings = %d, want %d", len(briefings), workers)
	}
}

func TestSequentialBriefingCreationStillListsBoth(t *testing.T) {
	handler := New(field.NewService()).Handler()
	now := time.Now().UTC()
	for _, site := range []string{"East Gate", "West Gate"} {
		body, err := json.Marshal(map[string]any{"site": site, "topic": "access review", "starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour)})
		if err != nil { t.Fatal(err) }
		request := httptest.NewRequest(http.MethodPost, "/briefings", bytes.NewReader(body))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusCreated { t.Fatalf("create status = %d", response.Code) }
	}
	request := httptest.NewRequest(http.MethodGet, "/briefings", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	var briefings []map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &briefings); err != nil { t.Fatal(err) }
	if len(briefings) != 2 { t.Fatalf("stored briefings = %d, want 2", len(briefings)) }
}
