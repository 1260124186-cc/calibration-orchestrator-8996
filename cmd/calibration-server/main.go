package main

import (
	"example.com/calibration-orchestrator/internal/api"
	"example.com/calibration-orchestrator/internal/service"
	"example.com/calibration-orchestrator/internal/store"
	"log"
	"net/http"
	"os"
)

func main() {
	addr := os.Getenv("CALIBRATION_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8086"
	}
	server := api.New(service.New(store.NewMemory()))
	log.Printf("calibration service listening on %s", addr)
	if err := http.ListenAndServe(addr, server); err != nil {
		log.Fatal(err)
	}
}
