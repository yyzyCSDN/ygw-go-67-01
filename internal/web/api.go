package web

import (
	"net/http"
	"strconv"

	"elevatorcontrol/internal/model"
)

func (s *Server) handleJourney(w http.ResponseWriter, r *http.Request) {
	cabinID, err1 := strconv.Atoi(r.URL.Query().Get("cabin"))
	to, err2 := strconv.Atoi(r.URL.Query().Get("to"))
	if err1 != nil || err2 != nil {
		http.Error(w, "cabin and to required", http.StatusBadRequest)
		return
	}
	plan, ok := s.engine.PlanJourney(cabinID, to)
	if !ok {
		s.writeJSON(w, http.StatusNotFound, map[string]string{"error": "journey unavailable"})
		return
	}
	s.writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handleQuickest(w http.ResponseWriter, r *http.Request) {
	floor, err := strconv.Atoi(r.URL.Query().Get("floor"))
	if err != nil {
		http.Error(w, "floor required", http.StatusBadRequest)
		return
	}
	dir := model.DirUp
	if r.URL.Query().Get("dir") == "down" {
		dir = model.DirDown
	}
	plan, ok := s.engine.QuickestTo(floor, dir)
	if !ok {
		s.writeJSON(w, http.StatusNotFound, map[string]string{"error": "no cabin available"})
		return
	}
	s.writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handleDiagnostics(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, s.engine.Diagnostics())
}

func (s *Server) handleReport(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, s.engine.SystemReport())
}

func (s *Server) handleInterlock(w http.ResponseWriter, r *http.Request) {
	floor := 1
	if text := r.URL.Query().Get("floor"); text != "" {
		if parsed, err := strconv.Atoi(text); err == nil {
			floor = parsed
		}
	}
	s.writeJSON(w, http.StatusOK, s.engine.InterlockStatus(floor))
}

func (s *Server) handleHistory(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, s.engine.JourneyHistory())
}
