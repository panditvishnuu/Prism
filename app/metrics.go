package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var httpMetricLabels = []string{"method", "route", "status", "version", "deployment_color"}

type httpMetrics struct {
	registry *prometheus.Registry
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
	inFlight prometheus.Gauge
	version  string
	color    string
}

func newHTTPMetrics(cfg config) *httpMetrics {
	registry := prometheus.NewRegistry()
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "prism_http_requests_total",
		Help: "Total HTTP requests handled by this instance.",
	}, httpMetricLabels)
	duration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "prism_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds.",
		Buckets: prometheus.DefBuckets,
	}, httpMetricLabels)
	inFlight := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "prism_http_requests_in_flight",
		Help: "Current number of HTTP requests being handled.",
	})
	buildInfo := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "prism_build_info",
		Help: "Build and deployment metadata for this instance.",
	}, []string{"version", "deployment_color"})

	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		requests,
		duration,
		inFlight,
		buildInfo,
	)
	buildInfo.WithLabelValues(cfg.version, cfg.color).Set(1)

	return &httpMetrics{
		registry: registry,
		requests: requests,
		duration: duration,
		inFlight: inFlight,
		version:  cfg.version,
		color:    cfg.color,
	}
}

func (m *httpMetrics) handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *httpMetrics) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isInfrastructureEndpoint(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		m.inFlight.Inc()
		defer m.inFlight.Dec()

		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		labels := prometheus.Labels{
			"method":           metricMethod(r.Method),
			"route":            metricRoute(r.URL.Path),
			"status":           strconv.Itoa(status),
			"version":          m.version,
			"deployment_color": m.color,
		}
		m.requests.With(labels).Inc()
		m.duration.With(labels).Observe(time.Since(start).Seconds())
	})
}

func metricMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodConnect, http.MethodOptions,
		http.MethodTrace:
		return method
	default:
		return "OTHER"
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func isInfrastructureEndpoint(path string) bool {
	switch path {
	case "/health", "/ready", "/metrics":
		return true
	default:
		return false
	}
}

func metricRoute(path string) string {
	switch path {
	case "/", "/health", "/ready", "/version", "/metrics", "/api/orders", "/api/products",
		"/test/echo", "/test/slow", "/test/error":
		return path
	}
	const orderPrefix = "/api/orders/"
	if strings.HasPrefix(path, orderPrefix) && !strings.Contains(strings.TrimPrefix(path, orderPrefix), "/") {
		return orderPrefix + "{id}"
	}
	const productPrefix = "/api/products/"
	if strings.HasPrefix(path, productPrefix) && !strings.Contains(strings.TrimPrefix(path, productPrefix), "/") {
		return productPrefix + "{id}"
	}
	return "unmatched"
}
