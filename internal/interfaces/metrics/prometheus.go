package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Prometheus struct {
	processed *prometheus.CounterVec
	duration  *prometheus.HistogramVec
	inFlight  prometheus.Gauge
}

func NewPrometheus(registry prometheus.Registerer) *Prometheus {
	m := &Prometheus{
		processed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "videos_processed_total",
			Help: "Videos processed by result.",
		}, []string{"result"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "video_processing_duration_seconds",
			Help:    "Time spent processing a video.",
			Buckets: []float64{1, 2, 5, 10, 30, 60, 120, 300, 600},
		}, []string{"result"}),
		inFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "videos_processing_in_flight",
			Help: "Videos currently being processed.",
		}),
	}
	registry.MustRegister(m.processed, m.duration, m.inFlight)
	return m
}

func (m *Prometheus) ObserveProcessing(result string, duration time.Duration) {
	m.processed.WithLabelValues(result).Inc()
	m.duration.WithLabelValues(result).Observe(duration.Seconds())
}

func (m *Prometheus) Track(handler func() error) error {
	m.inFlight.Inc()
	defer m.inFlight.Dec()
	return handler()
}

func Handler(gatherer prometheus.Gatherer) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(gatherer, promhttp.HandlerOpts{}))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return mux
}
