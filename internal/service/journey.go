package service

import (
	"time"

	"elevatorcontrol/internal/dispatch"
	"elevatorcontrol/internal/model"
)

type JourneyPlan struct {
	Cabin       int
	From        int
	To          int
	ETA         time.Duration
	Estimated   time.Duration
	Travel      time.Duration
	Distance    int
	Stops       []int
	StopPreview int
}

func (e *Engine) PlanJourney(cabinID int, to int) (JourneyPlan, bool) {
	snap, ok := e.cabins.Current(cabinID)
	if !ok {
		return JourneyPlan{}, false
	}
	eta, ok := e.cabins.Get(cabinID).ETA(to, e.cfg.TravelPer)
	if !ok {
		return JourneyPlan{}, false
	}
	estimated, ok := dispatch.EstimateArrival(e.cabins, cabinID, to, e.cfg.TravelPer)
	if !ok {
		return JourneyPlan{}, false
	}
	travel, _, err := e.cabins.Get(cabinID).TravelTime(to, e.cfg.TravelPer)
	if err != nil {
		return JourneyPlan{}, false
	}
	return JourneyPlan{
		Cabin:       cabinID,
		From:        snap.Floor,
		To:          to,
		ETA:         eta,
		Estimated:   estimated,
		Travel:      travel,
		Distance:    model.Max(snap.Floor, to) - model.Min(snap.Floor, to),
		Stops:       snap.Stops,
		StopPreview: dispatch.EstimateStops(snap.Stops, snap.Floor, snap.Direction),
	}, true
}

func (e *Engine) QuickestTo(floor int, dir model.Direction) (JourneyPlan, bool) {
	cabinID, ok := e.Recommend(floor, dir)
	if !ok {
		return JourneyPlan{}, false
	}
	return e.PlanJourney(cabinID, floor)
}

func (e *Engine) recordJourney(cabinID int, to int) {
	snap, ok := e.cabins.Current(cabinID)
	if !ok {
		return
	}
	record := model.JourneyRecord{
		Cabin:     cabinID,
		From:      snap.Floor,
		To:        to,
		Direction: snap.Direction,
		Stops:     snap.Stops,
		StartedAt: time.Now().UTC(),
		Distance:  model.Max(snap.Floor, to) - model.Min(snap.Floor, to),
	}
	e.journeys = append(e.journeys, record)
	if len(e.journeys) > 100 {
		e.journeys = e.journeys[len(e.journeys)-100:]
	}
}

func (e *Engine) JourneyHistory() []model.JourneyRecord {
	out := make([]model.JourneyRecord, len(e.journeys))
	copy(out, e.journeys)
	return out
}
