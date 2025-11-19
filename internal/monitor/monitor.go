package monitor

import (
	"sync"
	"time"
)

// Monitor tracks metrics and evaluation data
type Monitor struct {
	mu              sync.RWMutex
	requestCounts   map[string]int64
	requestDurations map[string][]time.Duration
	errorCounts     map[string]int64
	totalRequests   int64
	totalErrors     int64
}

// NewMonitor creates a new monitor
func NewMonitor() *Monitor {
	return &Monitor{
		requestCounts:    make(map[string]int64),
		requestDurations: make(map[string][]time.Duration),
		errorCounts:      make(map[string]int64),
	}
}

// RecordRequest records a successful request
func (m *Monitor) RecordRequest(endpoint string, duration time.Duration, success bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.requestCounts[endpoint]++
	m.totalRequests++
	
	// Keep last 100 durations per endpoint
	durations := m.requestDurations[endpoint]
	if len(durations) >= 100 {
		durations = durations[1:]
	}
	m.requestDurations[endpoint] = append(durations, duration)

	if !success {
		m.errorCounts[endpoint]++
		m.totalErrors++
	}
}

// RecordError records an error
func (m *Monitor) RecordError(endpoint string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.errorCounts[endpoint]++
	m.totalErrors++
	m.totalRequests++
}

// Metrics represents current monitoring metrics
type Metrics struct {
	TotalRequests   int64             `json:"total_requests"`
	TotalErrors     int64             `json:"total_errors"`
	ErrorRate       float64           `json:"error_rate"`
	RequestCounts   map[string]int64  `json:"request_counts"`
	ErrorCounts     map[string]int64   `json:"error_counts"`
	AvgDurations    map[string]float64 `json:"avg_durations_ms"`
}

// GetMetrics returns current metrics
func (m *Monitor) GetMetrics() Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	metrics := Metrics{
		TotalRequests: m.totalRequests,
		TotalErrors:   m.totalErrors,
		RequestCounts: make(map[string]int64),
		ErrorCounts:   make(map[string]int64),
		AvgDurations:  make(map[string]float64),
	}

	// Copy counts
	for k, v := range m.requestCounts {
		metrics.RequestCounts[k] = v
	}
	for k, v := range m.errorCounts {
		metrics.ErrorCounts[k] = v
	}

	// Calculate average durations
	for endpoint, durations := range m.requestDurations {
		if len(durations) > 0 {
			var sum time.Duration
			for _, d := range durations {
				sum += d
			}
			avg := sum / time.Duration(len(durations))
			metrics.AvgDurations[endpoint] = float64(avg.Nanoseconds()) / 1e6 // Convert to ms
		}
	}

	// Calculate error rate
	if metrics.TotalRequests > 0 {
		metrics.ErrorRate = float64(metrics.TotalErrors) / float64(metrics.TotalRequests) * 100
	}

	return metrics
}

