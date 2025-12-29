package main

import (
	"log"
	"main/app"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	service := app.NewService(redisAddr)

	r := mux.NewRouter()

	r.HandleFunc("/api/metrics", service.MetricsHandler).Methods("POST")
	r.HandleFunc("/api/analyze", service.AnalyzeHandler).Methods("GET")
	r.HandleFunc("/api/anomalies", service.AnomaliesHandler).Methods("GET")
	r.HandleFunc("/health", service.HealthHandler).Methods("GET")

	r.Handle("/metrics", promhttp.Handler())

	log.Printf("Running server on localhost:%s", port)

	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}
