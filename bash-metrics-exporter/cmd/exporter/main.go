package main

import (
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"your_module_path/internal/collector"
)

func main() {
	// Register the metrics collector
	collector := collector.NewCollector()
	prometheus.MustRegister(collector)

	// Set up the HTTP server
	http.Handle("/metrics", promhttp.Handler())
	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Starting metrics exporter on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}