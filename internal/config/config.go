package config

import (
	"errors"
	"time"
)

type Config struct {
	Addr      string
	Floors    int
	Cabins    int
	Capacity  int
	DataDir   string
	DoorDwell time.Duration
	TravelPer time.Duration
	Segments  int
}

func Default() Config {
	return Config{
		Addr:      "127.0.0.1:8090",
		Floors:    20,
		Cabins:    4,
		Capacity:  8,
		DataDir:   "./data",
		DoorDwell: 300 * time.Millisecond,
		TravelPer: 50 * time.Millisecond,
		Segments:  20,
	}
}

func (c Config) Validate() error {
	if c.Floors < 3 {
		return errors.New("floors must be at least 3")
	}
	if c.Cabins < 1 || c.Cabins > 8 {
		return errors.New("cabins must be between 1 and 8")
	}
	if c.Capacity < 1 {
		return errors.New("capacity must be positive")
	}
	if c.Segments < 1 {
		return errors.New("segments must be positive")
	}
	return nil
}
