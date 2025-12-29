package app

import (
	"encoding/json"
	"main/monitoring"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func (s *Service) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	timer := prometheus.NewTimer(monitoring.RequestDuration.WithLabelValues("/metrics"))
	defer timer.ObserveDuration()
	monitoring.RequestsTotal.WithLabelValues("/metrics").Inc()

	var metric Metric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if metric.DeviceID == "" {
		http.Error(w, "device_id is required", http.StatusBadRequest)
		return
	}

	s.metricsBuffer.Add(metric.DeviceID, metric.CPU)

	monitoring.MetricsProcessed.Inc()
	monitoring.CurrentRPS.Set(metric.RPS)

	go s.cacheMetric(metric)

	go s.analyzeMetric(metric)

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "accepted",
		"message": "Metric received and queued for processing",
	})
}

func (s *Service) AnalyzeHandler(w http.ResponseWriter, r *http.Request) {
	timer := prometheus.NewTimer(monitoring.RequestDuration.WithLabelValues("/analyze"))
	defer timer.ObserveDuration()
	monitoring.RequestsTotal.WithLabelValues("/analyze").Inc()

	deviceID := r.URL.Query().Get("device_id")
	if deviceID == "" {
		http.Error(w, "device_id parameter is required", http.StatusBadRequest)
		return
	}

	rollingAvg := s.metricsBuffer.GetRollingAverage(deviceID)

	response := map[string]interface{}{
		"device_id":       deviceID,
		"rolling_average": rollingAvg,
		"window_size":     50,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Service) AnomaliesHandler(w http.ResponseWriter, r *http.Request) {
	monitoring.RequestsTotal.WithLabelValues("/anomalies").Inc()

	anomalies := make([]AnalyticsResult, 0)
	timeout := time.After(100 * time.Millisecond)

drainLoop:
	for {
		select {
		case anomaly := <-s.anomalyChannel:
			anomalies = append(anomalies, anomaly)
		case <-timeout:
			break drainLoop
		default:
			break drainLoop
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":     len(anomalies),
		"anomalies": anomalies,
	})
}

func (s *Service) HealthHandler(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status": "healthy",
		"time":   time.Now().Unix(),
	}

	_, err := s.redis.Ping(s.ctx).Result()
	if err != nil {
		health["redis"] = "disconnected"
		health["status"] = "degraded"
	} else {
		health["redis"] = "connected"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}
