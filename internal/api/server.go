package api

import (
	"example.com/calibration-orchestrator/internal/service"
	"net/http"
	"strings"
)

type Server struct {
	service *service.Service
	mux     *http.ServeMux
}

func New(svc *service.Service) *Server {
	server := &Server{service: svc, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.health)
	s.mux.HandleFunc("GET /v1/instruments", s.listInstruments)
	s.mux.HandleFunc("POST /v1/instruments", s.createInstrument)
	s.mux.HandleFunc("POST /v1/campaigns", s.createCampaign)
	s.mux.HandleFunc("GET /v1/campaigns", s.listCampaigns)
	s.mux.HandleFunc("GET /v1/campaigns/", s.campaignRoutes)
	s.mux.HandleFunc("POST /v1/campaigns/", s.campaignRoutes)
	s.mux.HandleFunc("GET /v1/reports/campaigns/", s.reportRoute)
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "service": "calibration-orchestrator"})
}
func campaignIDFromPath(path, suffix string) (string, bool) {
	if !strings.HasPrefix(path, "/v1/campaigns/") {
		return "", false
	}
	value := strings.TrimPrefix(path, "/v1/campaigns/")
	if suffix != "" {
		if !strings.HasSuffix(value, suffix) {
			return "", false
		}
		value = strings.TrimSuffix(value, suffix)
	}
	value = strings.Trim(value, "/")
	return value, value != ""
}
