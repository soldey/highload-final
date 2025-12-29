package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "highload_requests_total",
			Help: "Total number of requests",
		},
		[]string{"endpoint"},
	)

	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "highload_request_duration_seconds",
			Help:    "Request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"endpoint"},
	)

	AnomaliesDetected = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "highload_anomalies_detected_total",
			Help: "Total number of anomalies detected",
		},
	)

	MetricsProcessed = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "highload_metrics_processed_total",
			Help: "Total number of metrics processed",
		},
	)

	CurrentRPS = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "highload_current_rps",
			Help: "Current RPS value",
		},
	)
)
