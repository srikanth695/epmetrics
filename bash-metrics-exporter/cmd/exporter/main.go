package main

import (
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

const metricsPath = "/metrics"

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	cmd := exec.Command("/bin/bash", "scripts/collect.sh")
	output, err := cmd.Output()
	if err != nil {
		http.Error(w, "Failed to collect metrics", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Write(output)
}

func main() {
	http.HandleFunc(metricsPath, metricsHandler)

	server := &http.Server{
		Addr:         ":9055",
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Println("Starting metrics exporter on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Could not start server: %s\n", err)
	}
}