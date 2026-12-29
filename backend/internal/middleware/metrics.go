package middleware

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// latencyBuckets defines histogram upper bounds in seconds (Prometheus standard web buckets).
var latencyBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type metricKey struct {
	method string
	status string
}

// MetricsRegistry tracks HTTP request metrics in Prometheus text exposition format
// without requiring external dependencies.
type MetricsRegistry struct {
	mu            sync.RWMutex
	requestsTotal map[metricKey]uint64
	inFlight      atomic.Int64
	latencyCount  uint64
	latencySumSec float64
	latencyCounts []uint64
	startTime     time.Time
}

// NewMetricsRegistry creates a new initialized HTTP metrics registry.
func NewMetricsRegistry() *MetricsRegistry {
	return &MetricsRegistry{
		requestsTotal: make(map[metricKey]uint64),
		latencyCounts: make([]uint64, len(latencyBuckets)),
		startTime:     time.Now().UTC(),
	}
}

// Middleware records request counts, in-flight gauge, and latency histogram buckets.
func (m *MetricsRegistry) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		m.inFlight.Add(1)
		defer m.inFlight.Add(-1)

		interceptor := &responseWriterInterceptor{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}
		next.ServeHTTP(interceptor, r)

		elapsed := time.Since(start).Seconds()
		key := metricKey{
			method: r.Method,
			status: strconv.Itoa(interceptor.statusCode),
		}

		m.mu.Lock()
		m.requestsTotal[key]++
		m.latencyCount++
		m.latencySumSec += elapsed
		for i, bound := range latencyBuckets {
			if elapsed <= bound {
				m.latencyCounts[i]++
			}
		}
		m.mu.Unlock()
	})
}

// Handler serves metrics in Prometheus text exposition format (version 0.0.4).
// When bearerToken is non-empty, requests must present a matching Authorization Bearer token.
func (m *MetricsRegistry) Handler(bearerToken string, extraGaugeFn func() string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if bearerToken != "" {
			const prefix = "Bearer "
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, prefix) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			token := strings.TrimPrefix(authHeader, prefix)
			if subtle.ConstantTimeCompare([]byte(token), []byte(bearerToken)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}

		m.mu.RLock()
		keys := make([]metricKey, 0, len(m.requestsTotal))
		for k := range m.requestsTotal {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].method != keys[j].method {
				return keys[i].method < keys[j].method
			}
			return keys[i].status < keys[j].status
		})

		var sb strings.Builder
		sb.WriteString("# HELP ecom_http_requests_total Total HTTP requests handled.\n")
		sb.WriteString("# TYPE ecom_http_requests_total counter\n")
		for _, k := range keys {
			fmt.Fprintf(&sb, "ecom_http_requests_total{method=%q,status=%q} %d\n", k.method, k.status, m.requestsTotal[k])
		}

		sb.WriteString("# HELP ecom_http_requests_in_flight Current in-flight HTTP requests.\n")
		sb.WriteString("# TYPE ecom_http_requests_in_flight gauge\n")
		fmt.Fprintf(&sb, "ecom_http_requests_in_flight %d\n", m.inFlight.Load())

		sb.WriteString("# HELP ecom_http_request_duration_seconds HTTP request duration histogram.\n")
		sb.WriteString("# TYPE ecom_http_request_duration_seconds histogram\n")
		for i, bound := range latencyBuckets {
			fmt.Fprintf(&sb, "ecom_http_request_duration_seconds_bucket{le=\"%g\"} %d\n", bound, m.latencyCounts[i])
		}
		fmt.Fprintf(&sb, "ecom_http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", m.latencyCount)
		fmt.Fprintf(&sb, "ecom_http_request_duration_seconds_sum %.6f\n", m.latencySumSec)
		fmt.Fprintf(&sb, "ecom_http_request_duration_seconds_count %d\n", m.latencyCount)

		sb.WriteString("# HELP ecom_process_uptime_seconds Process uptime in seconds.\n")
		sb.WriteString("# TYPE ecom_process_uptime_seconds gauge\n")
		fmt.Fprintf(&sb, "ecom_process_uptime_seconds %.3f\n", time.Since(m.startTime).Seconds())
		m.mu.RUnlock()

		if extraGaugeFn != nil {
			sb.WriteString(extraGaugeFn())
		}

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sb.String()))
	}
}
