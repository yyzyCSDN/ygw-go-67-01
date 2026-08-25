package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"elevatorcontrol/internal/config"
	"elevatorcontrol/internal/service"
	"elevatorcontrol/internal/web"
)

func main() {
	cfg, err := config.FromFlags()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if dwell := os.Getenv("ELEV_DWELL"); dwell != "" {
		d, travel, derr := config.ParseDurations(dwell, os.Getenv("ELEV_TRAVEL"))
		if derr != nil {
			log.Fatalf("durations: %v", derr)
		}
		cfg.DoorDwell = d
		if travel > 0 {
			cfg.TravelPer = travel
		}
	}
	engine, err := service.New(cfg)
	if err != nil {
		log.Fatalf("engine: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		if err := engine.Run(ctx); err != nil && err != context.Canceled {
			log.Printf("engine stopped: %v", err)
		}
	}()
	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: web.New(engine).Handler(),
	}
	go func() {
		log.Printf("elevator control listening on %s", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("http stopped: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
	cancel()
}
