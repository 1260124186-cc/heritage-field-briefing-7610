package api

import (
	"net/http"

	"heritage-field-briefing/internal/field"
)

type Server struct {
	service *field.Service
	mux     *http.ServeMux
}

func New(service *field.Service) *Server {
	server := &Server{service: service, mux: http.NewServeMux()}
	server.routes()
	return server
}

func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.health)
	s.mux.HandleFunc("/briefings", s.briefings)
	s.mux.HandleFunc("/briefings/", s.briefing)
	s.mux.HandleFunc("/demo/evidence", s.demoEvidence)
	s.mux.HandleFunc("/demo/publish", s.demoPublish)
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}
