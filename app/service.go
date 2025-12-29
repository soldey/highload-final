package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"main/monitoring"
	"math"
	"time"

	"github.com/go-redis/redis/v8"
)

type Service struct {
	redis          *redis.Client
	metricsBuffer  *monitoring.MetricsBuffer
	ctx            context.Context
	anomalyChannel chan AnalyticsResult
}

type AnalyticsResult struct {
	DeviceID       string  `json:"device_id"`
	RollingAverage float64 `json:"rolling_average"`
	ZScore         float64 `json:"z_score"`
	IsAnomaly      bool    `json:"is_anomaly"`
	Timestamp      int64   `json:"timestamp"`
	Value          float64 `json:"value"`
}

type Metric struct {
	Timestamp int64   `json:"timestamp"`
	DeviceID  string  `json:"device_id"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
	Memory    float64 `json:"memory"`
}

func NewService(redisAddr string) *Service {
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "",
		DB:       0,
	})

	ctx := context.Background()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Redis connection failed: %v", err)
	}
	log.Println("Connected to Redis")

	return &Service{
		redis:          rdb,
		metricsBuffer:  monitoring.NewMetricsBuffer(50),
		ctx:            ctx,
		anomalyChannel: make(chan AnalyticsResult, 100),
	}
}

func (s *Service) cacheMetric(metric Metric) {
	key := fmt.Sprintf("metric:%s:%d", metric.DeviceID, metric.Timestamp)
	data, _ := json.Marshal(metric)
	s.redis.Set(s.ctx, key, data, 10*time.Minute)
}

func (s *Service) analyzeMetric(metric Metric) {
	rollingAvg := s.metricsBuffer.GetRollingAverage(metric.DeviceID)
	zScore := s.metricsBuffer.GetZScore(metric.DeviceID, metric.CPU)

	isAnomaly := math.Abs(zScore) > 2.0

	if isAnomaly {
		monitoring.AnomaliesDetected.Inc()
		log.Printf("Critical\nDevice: %s, CPU: %.2f, Z-Score: %.2f",
			metric.DeviceID, metric.CPU, zScore)
	}

	result := AnalyticsResult{
		DeviceID:       metric.DeviceID,
		RollingAverage: rollingAvg,
		ZScore:         zScore,
		IsAnomaly:      isAnomaly,
		Timestamp:      metric.Timestamp,
		Value:          metric.CPU,
	}

	select {
	case s.anomalyChannel <- result:
	default:
	}
}
