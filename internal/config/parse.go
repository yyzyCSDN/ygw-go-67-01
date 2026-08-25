package config

import (
	"flag"
	"time"
)

func FromFlags() (Config, error) {
	cfg := Default()
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "listen address")
	flag.IntVar(&cfg.Floors, "floors", cfg.Floors, "building floors")
	flag.IntVar(&cfg.Cabins, "cabins", cfg.Cabins, "cabin count")
	flag.IntVar(&cfg.Capacity, "capacity", cfg.Capacity, "cabin passenger capacity")
	flag.StringVar(&cfg.DataDir, "dir", cfg.DataDir, "data directory")
	flag.DurationVar(&cfg.DoorDwell, "dwell", cfg.DoorDwell, "door dwell duration")
	flag.DurationVar(&cfg.TravelPer, "travel", cfg.TravelPer, "travel time per floor")
	flag.IntVar(&cfg.Segments, "segments", cfg.Segments, "interlock segments")
	flag.Parse()
	return cfg, cfg.Validate()
}

func ParseDurations(dwell, travel string) (time.Duration, time.Duration, error) {
	d, err := time.ParseDuration(dwell)
	if err != nil {
		return 0, 0, err
	}
	t, err := time.ParseDuration(travel)
	if err != nil {
		return 0, 0, err
	}
	return d, t, nil
}
