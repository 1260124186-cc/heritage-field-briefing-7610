package api

import (
	"net/http"
	"strings"

	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/bulletin"
)

func (s *Server) briefings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.createBriefing(w, r)
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.service.List())
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) briefing(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/briefings/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		notFound(w)
		return
	}
	id := parts[0]
	if len(parts) == 1 && r.Method == http.MethodGet {
		s.snapshot(w, id)
		return
	}
	if len(parts) == 2 && parts[1] == "evidence" && r.Method == http.MethodPost {
		s.addEvidence(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "publish" && r.Method == http.MethodPost {
		s.publish(w, id)
		return
	}
	if len(parts) == 2 && parts[1] == "preview" && r.Method == http.MethodGet {
		s.preview(w, id)
		return
	}
	methodNotAllowed(w)
}

func (s *Server) createBriefing(w http.ResponseWriter, r *http.Request) {
	var input briefing.CreateInput
	if err := readJSON(r, &input); err != nil {
		badRequest(w, err)
		return
	}
	result, err := s.service.Create(input)
	if err != nil {
		domainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) addEvidence(w http.ResponseWriter, r *http.Request, id string) {
	var input briefing.EvidenceInput
	if err := readJSON(r, &input); err != nil {
		badRequest(w, err)
		return
	}
	result, err := s.service.AddEvidence(id, input)
	if err != nil {
		domainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) publish(w http.ResponseWriter, id string) {
	result, err := s.service.Publish(id)
	if err != nil {
		domainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"status": "published", "bulletin": result})
}

func (s *Server) preview(w http.ResponseWriter, id string) {
	item, decision, err := s.previewWithSources(id)
	if err != nil {
		domainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bulletin": item, "decision": decision})
}

func (s *Server) previewWithSources(id string) (briefing.Bulletin, bulletin.Decision, error) {
	return s.service.Preview(id)
}

func (s *Server) snapshot(w http.ResponseWriter, id string) {
	result, err := s.service.Snapshot(id)
	if err != nil {
		domainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) demoEvidence(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	s.addEvidence(w, r, "demo")
}

func (s *Server) demoPublish(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	s.publish(w, "demo")
}
