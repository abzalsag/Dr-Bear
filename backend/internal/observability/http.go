package observability

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type HTTP struct {
	mu               sync.Mutex
	requests, errors uint64
	duration         time.Duration
}

func (m *HTTP) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Path == "/api/events" {
			next.ServeHTTP(w, r)
			slog.Info("websocket finished", "duration_ms", time.Since(start).Milliseconds())
			return
		}
		recorder := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		elapsed := time.Since(start)
		if r.URL.Path != "/metrics" {
			m.mu.Lock()
			m.requests++
			m.duration += elapsed
			if status >= 500 {
				m.errors++
			}
			m.mu.Unlock()
		}
		slog.Info("request", "method", r.Method, "route", r.Pattern, "status", status, "duration_ms", elapsed.Milliseconds())
	})
}

func (m *HTTP) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	requests, failures, duration := m.requests, m.errors, m.duration
	m.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, "# HELP drbear_http_requests_total Completed non-WebSocket HTTP requests.\n# TYPE drbear_http_requests_total counter\ndrbear_http_requests_total %d\n", requests)
	fmt.Fprintf(w, "# HELP drbear_http_server_errors_total Completed HTTP responses with status 5xx.\n# TYPE drbear_http_server_errors_total counter\ndrbear_http_server_errors_total %d\n", failures)
	fmt.Fprintf(w, "# HELP drbear_http_request_duration_seconds HTTP request duration, without quantiles.\n# TYPE drbear_http_request_duration_seconds summary\ndrbear_http_request_duration_seconds_sum %g\ndrbear_http_request_duration_seconds_count %d\n", duration.Seconds(), requests)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if code >= 200 {
		if w.status != 0 {
			return
		}
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
