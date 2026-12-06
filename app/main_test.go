package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDeploymentMetadataAndReadiness(t *testing.T) {
	handler := newHealthyTestHandler(config{version: "2.4.1", color: "green", ready: false})

	version := httptest.NewRecorder()
	handler.ServeHTTP(version, httptest.NewRequest(http.MethodGet, "/version", nil))
	if version.Code != http.StatusOK {
		t.Fatalf("GET /version status = %d, want %d", version.Code, http.StatusOK)
	}
	if got := version.Header().Get("X-Deployment-Color"); got != "green" {
		t.Fatalf("X-Deployment-Color = %q, want green", got)
	}
	if !strings.Contains(version.Body.String(), `"version":"2.4.1"`) {
		t.Fatalf("version response missing configured version: %s", version.Body.String())
	}

	ready := httptest.NewRecorder()
	handler.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if ready.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /ready status = %d, want %d", ready.Code, http.StatusServiceUnavailable)
	}
}

func TestCreateGetAndDeleteOrder(t *testing.T) {
	handler := newHealthyTestHandler(config{version: "1.0.0", color: "blue", ready: true})
	create := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBufferString(`{"product":"test-item","quantity":3}`))
	handler.ServeHTTP(create, request)
	if create.Code != http.StatusCreated {
		t.Fatalf("POST /api/orders status = %d, want %d: %s", create.Code, http.StatusCreated, create.Body.String())
	}

	var created order
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created order: %v", err)
	}
	if created.ID == "" || created.Product != "test-item" || created.Quantity != 3 {
		t.Fatalf("unexpected created order: %+v", created)
	}

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/orders/"+created.ID, nil))
	if get.Code != http.StatusOK {
		t.Fatalf("GET order status = %d, want %d", get.Code, http.StatusOK)
	}

	remove := httptest.NewRecorder()
	handler.ServeHTTP(remove, httptest.NewRequest(http.MethodDelete, "/api/orders/"+created.ID, nil))
	if remove.Code != http.StatusNoContent {
		t.Fatalf("DELETE order status = %d, want %d", remove.Code, http.StatusNoContent)
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/orders/"+created.ID, nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("GET deleted order status = %d, want %d", missing.Code, http.StatusNotFound)
	}
}

func TestProductCatalogEndpoints(t *testing.T) {
	handler := newHealthyTestHandler(config{version: "2.0.0", color: "blue", ready: true})

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/products", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("GET /api/products status = %d, want %d", list.Code, http.StatusOK)
	}

	var catalog struct {
		Products []product `json:"products"`
		Count    int       `json:"count"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &catalog); err != nil {
		t.Fatalf("decode product catalog: %v", err)
	}
	if catalog.Count != 2 || len(catalog.Products) != catalog.Count {
		t.Fatalf("unexpected product catalog count: %+v", catalog)
	}

	detail := httptest.NewRecorder()
	handler.ServeHTTP(detail, httptest.NewRequest(http.MethodGet, "/api/products/sample-widget", nil))
	if detail.Code != http.StatusOK {
		t.Fatalf("GET product status = %d, want %d", detail.Code, http.StatusOK)
	}
	var item product
	if err := json.Unmarshal(detail.Body.Bytes(), &item); err != nil {
		t.Fatalf("decode product details: %v", err)
	}
	if item.ID != "sample-widget" || item.Name != "Sample Widget" || item.PriceCents != 1299 || item.InStock < 1 {
		t.Fatalf("unexpected product details: %+v", item)
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/products/unknown", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("GET missing product status = %d, want %d", missing.Code, http.StatusNotFound)
	}

	metrics := httptest.NewRecorder()
	handler.ServeHTTP(metrics, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	for _, expected := range []string{
		`route="/api/products"`,
		`route="/api/products/{id}"`,
		`status="404"`,
		`version="2.0.0"`,
	} {
		if !strings.Contains(metrics.Body.String(), expected) {
			t.Errorf("metrics response missing %q:\n%s", expected, metrics.Body.String())
		}
	}
}

func TestMetricsAndTestRoutes(t *testing.T) {
	handler := newHealthyTestHandler(config{version: "1.0.0", color: "blue", ready: true})

	echo := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/test/echo", nil)
	request.Header.Set("X-Request-ID", "canary-check-1")
	handler.ServeHTTP(echo, request)
	if !strings.Contains(echo.Body.String(), "canary-check-1") {
		t.Fatalf("echo response did not include request ID: %s", echo.Body.String())
	}

	failure := httptest.NewRecorder()
	handler.ServeHTTP(failure, httptest.NewRequest(http.MethodGet, "/test/error", nil))
	if failure.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /test/error status = %d, want %d", failure.Code, http.StatusServiceUnavailable)
	}

	unsupportedMethod := httptest.NewRecorder()
	handler.ServeHTTP(unsupportedMethod, httptest.NewRequest("BREW", "/api/orders", nil))
	if unsupportedMethod.Code != http.StatusMethodNotAllowed {
		t.Fatalf("BREW /api/orders status = %d, want %d", unsupportedMethod.Code, http.StatusMethodNotAllowed)
	}

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))

	metrics := httptest.NewRecorder()
	handler.ServeHTTP(metrics, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	for _, expected := range []string{
		"prism_http_requests_total",
		`route="/test/echo"`,
		`route="/test/error"`,
		`status="503"`,
		`version="1.0.0"`,
		`deployment_color="blue"`,
		`method="OTHER"`,
		"prism_http_request_duration_seconds_count",
		"prism_http_requests_in_flight",
		"prism_build_info",
		"go_goroutines",
		"process_cpu_seconds_total",
	} {
		if !strings.Contains(metrics.Body.String(), expected) {
			t.Errorf("metrics response missing %q:\n%s", expected, metrics.Body.String())
		}
	}
	if strings.Contains(metrics.Body.String(), `route="/health"`) {
		t.Errorf("infrastructure health checks should not be counted:\n%s", metrics.Body.String())
	}
}

func TestOrderValidationAndSlowRouteBounds(t *testing.T) {
	handler := newHealthyTestHandler(config{version: "1.0.0", color: "blue", ready: true})

	invalidOrder := httptest.NewRecorder()
	handler.ServeHTTP(invalidOrder, httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBufferString(`{"product":"","quantity":0}`)))
	if invalidOrder.Code != http.StatusBadRequest {
		t.Fatalf("invalid order status = %d, want %d", invalidOrder.Code, http.StatusBadRequest)
	}

	invalidDelay := httptest.NewRecorder()
	handler.ServeHTTP(invalidDelay, httptest.NewRequest(http.MethodGet, "/test/slow?ms=5001", nil))
	if invalidDelay.Code != http.StatusBadRequest {
		t.Fatalf("out-of-range delay status = %d, want %d", invalidDelay.Code, http.StatusBadRequest)
	}

	trailingJSON := httptest.NewRecorder()
	handler.ServeHTTP(trailingJSON, httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBufferString(`{"product":"widget","quantity":1} trailing`)))
	if trailingJSON.Code != http.StatusBadRequest {
		t.Fatalf("trailing JSON status = %d, want %d", trailingJSON.Code, http.StatusBadRequest)
	}
}

func TestUnknownRouteDoesNotReturnOverview(t *testing.T) {
	handler := newHealthyTestHandler(config{version: "1.0.0", color: "blue", ready: true})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/unknown", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("GET /unknown status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestBusinessAPIDelay(t *testing.T) {
	const delay = 20 * time.Millisecond
	handler := newHandlerWithAPIDelay(
		config{version: "4.0.0", color: "blue", ready: true},
		delay,
	)

	for _, path := range []string{"/api/orders", "/api/products"} {
		response := httptest.NewRecorder()
		start := time.Now()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, response.Code, http.StatusOK)
		}
		if elapsed := time.Since(start); elapsed < delay {
			t.Errorf("GET %s took %s, want at least %s", path, elapsed, delay)
		}
	}

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", health.Code, http.StatusOK)
	}
}

func TestDefaultBusinessAPIDelay(t *testing.T) {
	handler := newHandler(config{version: "4.0.0", color: "blue", ready: true})
	response := httptest.NewRecorder()
	start := time.Now()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/products", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("GET /api/products status = %d, want %d", response.Code, http.StatusOK)
	}
	if elapsed := time.Since(start); elapsed < 4*time.Second {
		t.Errorf("GET /api/products took %s, want at least %s", elapsed, 4*time.Second)
	}
}

func newHealthyTestHandler(cfg config) http.Handler {
	return newHandlerWithAPIDelay(cfg, 0)
}
