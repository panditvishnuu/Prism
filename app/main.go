package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type config struct {
	port    string
	version string
	color   string
	ready   bool
}

type order struct {
	ID       string `json:"id"`
	Product  string `json:"product"`
	Quantity int    `json:"quantity"`
	Status   string `json:"status"`
}

type product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceCents  int    `json:"price_cents"`
	InStock     int    `json:"in_stock"`
}

type orderStore struct {
	mu     sync.RWMutex
	orders map[string]order
	nextID int
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           newHandler(cfg),
		ReadHeaderTimeout: 5 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}()

	log.Printf("starting %s (%s) on %s", cfg.version, cfg.color, server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func loadConfig() (config, error) {
	cfg := config{
		port:    envOr("PORT", "8080"),
		version: envOr("APP_VERSION", "3.0.0"),
		color:   envOr("DEPLOYMENT_COLOR", "blue"),
		ready:   true,
	}
	if value, ok := os.LookupEnv("APP_READY"); ok {
		ready, err := strconv.ParseBool(value)
		if err != nil {
			return config{}, fmt.Errorf("APP_READY must be true or false: %w", err)
		}
		cfg.ready = ready
	}
	port, err := strconv.Atoi(cfg.port)
	if err != nil || port < 1 || port > 65535 {
		return config{}, fmt.Errorf("PORT must be a number from 1 to 65535")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func newHandler(cfg config) http.Handler {
	return newHandlerWithFailureDecision(cfg, func() bool {
		return rand.Intn(2) == 0
	})
}

func newHandlerWithFailureDecision(cfg config, shouldFail func() bool) http.Handler {
	mux := http.NewServeMux()
	store := &orderStore{
		orders: map[string]order{
			"1": {ID: "1", Product: "sample-widget", Quantity: 2, Status: "accepted"},
			"2": {ID: "2", Product: "sample-gadget", Quantity: 1, Status: "shipped"},
		},
		nextID: 3,
	}
	products := []product{
		{
			ID: "sample-widget", Name: "Sample Widget",
			Description: "A versatile widget for everyday tasks.",
			Category:    "widgets", PriceCents: 1299, InStock: 24,
		},
		{
			ID: "sample-gadget", Name: "Sample Gadget",
			Description: "A compact gadget for more specialized work.",
			Category:    "gadgets", PriceCents: 2450, InStock: 8,
		},
	}
	stats := newHTTPMetrics(cfg)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"name":             "Prism canary demo",
			"version":          cfg.version,
			"deployment_color": cfg.color,
			"message":          "Use /version to identify this instance. Version 3 simulates HTTP 500 failures on about half of /api/ requests.",
			"routes":           routeDescriptions,
		})
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if !cfg.ready {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"version":          cfg.version,
			"deployment_color": cfg.color,
		})
	})
	mux.Handle("GET /metrics", stats.handler())
	mux.HandleFunc("GET /api/orders", store.list)
	mux.HandleFunc("POST /api/orders", store.create)
	mux.HandleFunc("GET /api/orders/{id}", store.get)
	mux.HandleFunc("DELETE /api/orders/{id}", store.delete)
	mux.HandleFunc("GET /api/products", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"products": products, "count": len(products)})
	})
	mux.HandleFunc("GET /api/products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		for _, item := range products {
			if item.ID == id {
				writeJSON(w, http.StatusOK, item)
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
	})
	mux.HandleFunc("GET /test/echo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"method": r.Method,
			"path":   r.URL.Path,
			"headers": map[string]string{
				"X-Request-ID":       r.Header.Get("X-Request-ID"),
				"X-Forwarded-For":    r.Header.Get("X-Forwarded-For"),
				"X-Deployment-Color": r.Header.Get("X-Deployment-Color"),
			},
		})
	})
	mux.HandleFunc("GET /test/slow", func(w http.ResponseWriter, r *http.Request) {
		delay, err := strconv.Atoi(r.URL.Query().Get("ms"))
		if err != nil || delay < 0 || delay > 5000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ms must be a number from 0 to 5000"})
			return
		}
		timer := time.NewTimer(time.Duration(delay) * time.Millisecond)
		defer timer.Stop()
		select {
		case <-timer.C:
			writeJSON(w, http.StatusOK, map[string]int{"delayed_ms": delay})
		case <-r.Context().Done():
		}
	})
	mux.HandleFunc("GET /test/error", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "intentional test response",
			"hint":  "Use this route to verify how the deployment engine handles an unhealthy canary response.",
		})
	})

	return deploymentHeaders(cfg, stats.middleware(injectBusinessAPIFailures(mux, shouldFail)))
}

func injectBusinessAPIFailures(next http.Handler, shouldFail func() bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") && shouldFail() {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "simulated internal server error",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

var routeDescriptions = []map[string]string{
	{"path": "/", "purpose": "Service overview and route guide."},
	{"path": "/health", "purpose": "Liveness probe; confirms the process can answer requests."},
	{"path": "/ready", "purpose": "Readiness probe; APP_READY=false makes this return 503."},
	{"path": "/version", "purpose": "Reports version and deployment color for blue/green identification."},
	{"path": "/metrics", "purpose": "Prometheus HTTP request, latency, Go runtime, and process metrics."},
	{"path": "/api/orders", "purpose": "List orders (GET) or create one (POST with product and quantity)."},
	{"path": "/api/orders/{id}", "purpose": "Fetch one order (GET) or remove it (DELETE)."},
	{"path": "/api/products", "purpose": "List the available products and their details."},
	{"path": "/api/products/{id}", "purpose": "Fetch details for one product; returns 404 if it does not exist."},
	{"path": "/test/echo", "purpose": "Shows request method, path, and selected proxy/deployment headers."},
	{"path": "/test/slow?ms=500", "purpose": "Adds bounded latency for timeout and latency-shift testing."},
	{"path": "/test/error", "purpose": "Always returns 503 to exercise error-rate and rollback policies."},
}

func deploymentHeaders(cfg config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-App-Version", cfg.version)
		w.Header().Set("X-Deployment-Color", cfg.color)
		next.ServeHTTP(w, r)
	})
}

func (s *orderStore) list(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	orders := make([]order, 0, len(s.orders))
	for _, item := range s.orders {
		orders = append(orders, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": orders, "count": len(orders)})
}

func (s *orderStore) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Product  string `json:"product"`
		Quantity int    `json:"quantity"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	input.Product = strings.TrimSpace(input.Product)
	if input.Product == "" || input.Quantity < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "product is required and quantity must be at least 1"})
		return
	}

	s.mu.Lock()
	item := order{
		ID:       strconv.Itoa(s.nextID),
		Product:  input.Product,
		Quantity: input.Quantity,
		Status:   "accepted",
	}
	s.nextID++
	s.orders[item.ID] = item
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, item)
}

func (s *orderStore) get(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	item, ok := s.orders[r.PathValue("id")]
	s.mu.RUnlock()
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *orderStore) delete(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	id := r.PathValue("id")
	if _, ok := s.orders[id]; !ok {
		s.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	delete(s.orders, id)
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("request body must contain only one JSON object")
		}
		return fmt.Errorf("invalid trailing data: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("writing JSON response: %v", err)
	}
}
