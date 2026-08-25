package web

import (
	"net/http"

	"elevatorcontrol/internal/service"
)

type Server struct {
	engine *service.Engine
	mux    *http.ServeMux
}

func New(engine *service.Engine) *Server {
	s := &Server{engine: engine, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.handleHealth)
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/api/v1/calls", s.handleCalls)
	s.mux.HandleFunc("/api/v1/cabins", s.handleCabins)
	s.mux.HandleFunc("/api/v1/dispatch", s.handleDispatch)
	s.mux.HandleFunc("/api/v1/rescue", s.handleRescue)
	s.mux.HandleFunc("/api/v1/stats", s.handleStats)
	s.mux.HandleFunc("/api/v1/events", s.handleEvents)
	s.mux.HandleFunc("/api/v1/journey", s.handleJourney)
	s.mux.HandleFunc("/api/v1/quickest", s.handleQuickest)
	s.mux.HandleFunc("/api/v1/diagnostics", s.handleDiagnostics)
	s.mux.HandleFunc("/api/v1/report", s.handleReport)
	s.mux.HandleFunc("/api/v1/interlock", s.handleInterlock)
	s.mux.HandleFunc("/api/v1/history", s.handleHistory)
}
