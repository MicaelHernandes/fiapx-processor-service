package metrics

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func TestMetricsAreExposed(t *testing.T) {
	registry := prometheus.NewRegistry()
	m := NewPrometheus(registry)
	m.ObserveProcessing("done", 2*time.Second)
	want := errors.New("x")
	if err := m.Track(func() error { return want }); !errors.Is(err, want) {
		t.Errorf("track should return handler error, got %v", err)
	}

	rec := httptest.NewRecorder()
	Handler(registry).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	body := rec.Body.String()
	if !strings.Contains(body, `videos_processed_total{result="done"} 1`) || !strings.Contains(body, "videos_processing_in_flight 0") {
		t.Errorf("metrics body missing values:\n%s", body)
	}
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(prometheus.NewRegistry()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d", rec.Code)
	}
}
