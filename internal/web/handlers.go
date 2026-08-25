package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/hall"
	"elevatorcontrol/internal/model"
)

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(filepath.Join("web", "console.html"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) handleCalls(w http.ResponseWriter, r *http.Request) {
	calls := s.engine.Calls()
	summary := map[string]any{
		"calls":   calls,
		"pending": call.PendingCalls(calls),
		"up":      call.CallsByDirection(calls, model.DirUp),
		"down":    call.CallsByDirection(calls, model.DirDown),
	}
	if floorText := r.URL.Query().Get("floor"); floorText != "" {
		floor, err := strconv.Atoi(floorText)
		if err == nil {
			summary["atFloor"] = call.CallsAtFloor(calls, floor)
			summary["active"] = call.HasActive(calls, floor, model.DirUp) || call.HasActive(calls, floor, model.DirDown)
			summary["lightUp"] = s.engine.Hall().Light(floor, model.DirUp)
			summary["lightDown"] = s.engine.Hall().Light(floor, model.DirDown)
		}
	}
	s.writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleCabins(w http.ResponseWriter, _ *http.Request) {
	hall.RefreshLights(s.engine.Hall(), s.engine.Calls())
	live := s.engine.Cabins()
	type cabinView struct {
		model.CabinSnapshot
		GroupPlan []int
		OrderOnly []int
		LoadPct   int
		Full      bool
		Cached    model.CabinSnapshot
	}
	views := make([]cabinView, 0, len(live))
	for _, snap := range live {
		order, _ := s.engine.OrderOnly(snap.ID)
		_, _, pct, full := s.engine.CabinLoad(snap.ID)
		cachedSnap, _ := s.engine.CachedCabin(snap.ID)
		s.engine.RefreshCache(snap.ID)
		views = append(views, cabinView{
			CabinSnapshot: snap,
			GroupPlan:     s.engine.GroupPlan(snap.ID),
			OrderOnly:     order,
			LoadPct:       pct,
			Full:          full,
			Cached:        cachedSnap,
		})
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"live":          views,
		"cached":        s.engine.CachedCabins(),
		"announcements": s.engine.Hall().Recent(),
	})
}

func (s *Server) handleDispatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	floor, err := strconv.Atoi(r.FormValue("floor"))
	if err != nil {
		http.Error(w, "floor required", http.StatusBadRequest)
		return
	}
	dir := model.DirUp
	if r.FormValue("dir") == "down" {
		dir = model.DirDown
	}
	schedule := hall.DefaultSchedule()
	peak := schedule.IsPeak(time.Now())
	priority := schedule.Priority(floor, dir, peak)
	cabinID, ok := s.engine.Dispatch(floor, dir)
	if !ok {
		s.writeJSON(w, http.StatusAccepted, map[string]any{"queued": true, "floor": floor, "priority": priority, "peak": peak})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"cabin": cabinID, "floor": floor, "priority": priority, "peak": peak})
}

func (s *Server) handleRescue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.FormValue("cabin"))
	if err != nil {
		http.Error(w, "cabin required", http.StatusBadRequest)
		return
	}
	action := r.FormValue("action")
	switch action {
	case "alarm":
		err = s.engine.Alarm(id)
	case "start":
		err = s.engine.StartRescue(id)
	case "complete":
		err = s.engine.CompleteRescue(id)
	case "restore":
		err = s.engine.RestoreRescue(id)
	default:
		http.Error(w, "unknown action", http.StatusBadRequest)
		return
	}
	if err != nil {
		s.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) handleStats(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{
		"stats":  s.engine.Stats(),
		"rescue": s.engine.RescueStates(),
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, s.engine.Events())
}
