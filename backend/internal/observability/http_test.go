package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsExcludeScrapesAndWebSocket(t *testing.T) {
	metrics := new(HTTP)
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", metrics)
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, _ *http.Request) {
		if _, wrapped := w.(*statusWriter); wrapped {
			t.Error("WebSocket writer was wrapped")
		}
		w.WriteHeader(http.StatusSwitchingProtocols)
	})
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("GET /error", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })
	handler := metrics.Middleware(mux)
	for _, path := range []string{"/ok", "/error", "/api/events", "/metrics"} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}
	out := httptest.NewRecorder()
	handler.ServeHTTP(out, httptest.NewRequest("GET", "/metrics", nil))
	if got := out.Header().Get("Content-Type"); got != "text/plain; version=0.0.4; charset=utf-8" {
		t.Fatalf("Content-Type = %s", got)
	}
	for _, sample := range []string{"drbear_http_requests_total 2\n", "drbear_http_server_errors_total 1\n", "drbear_http_request_duration_seconds_count 2\n"} {
		if !strings.Contains(out.Body.String(), sample) {
			t.Errorf("missing metric %q in %s", sample, out.Body.String())
		}
	}
}
