# Prism Canary Demo

A small Go REST service for exercising blue/green and canary deployment workflows. It uses the Go standard library, keeps order data in memory, and includes a sample product catalog.

## Run

```powershell
$env:APP_VERSION = "4.0.0"
$env:DEPLOYMENT_COLOR = "green"
$env:PORT = "8080"
go run .
```

Open `http://localhost:8080/`. Each response includes `X-App-Version` and `X-Deployment-Color` headers so a proxy or test client can identify which deployment served it.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP listen port (1–65535). |
| `APP_VERSION` | `4.0.0` | Version reported by `/version` and response headers. |
| `DEPLOYMENT_COLOR` | `blue` | Deployment label, typically `blue` or `green`. |
| `APP_READY` | `true` | Set to `false` to make `/ready` return HTTP 503. |

## Routes

| Route | Behavior and deployment use |
| --- | --- |
| `GET /` | Service overview and a JSON route guide. |
| `GET /health` | Liveness probe. Returns 200 while the process can serve requests. |
| `GET /ready` | Readiness probe. Returns 503 when `APP_READY=false`, allowing a deployment controller to keep an instance out of traffic. |
| `GET /version` | Reports `APP_VERSION` and `DEPLOYMENT_COLOR`; useful for verifying traffic split and cutover. |
| `GET /metrics` | Prometheus HTTP request counter and latency histogram, in-flight requests, build metadata, and Go/process runtime metrics. Request metrics use method, matched route, status, version, and deployment color labels. Health, readiness, and metrics scrapes are excluded from HTTP request metrics. |
| `GET /api/orders` | Lists the in-memory sample orders. |
| `POST /api/orders` | Creates an order from `{"product":"widget","quantity":2}`. Product is required and quantity must be positive. |
| `GET /api/orders/{id}` | Returns one order; returns 404 if it does not exist. |
| `DELETE /api/orders/{id}` | Deletes an order; returns 204 on success and 404 when missing. |
| `GET /api/products` | Lists available products with their details. |
| `GET /api/products/{id}` | Returns a product's name, description, category, price in cents, and stock; returns 404 if it does not exist. |
| `GET /test/echo` | Returns the request method, path, and selected request headers to inspect proxy forwarding. |
| `GET /test/slow?ms=500` | Adds a bounded delay (0–5000 ms) for latency and timeout policy tests. |
| `GET /test/error` | Deliberately returns 503 for error-rate alarms and rollback policy tests. |

The `/test/*` routes are deliberate test fixtures; do not expose them on a public production deployment.

Version 4 adds a fixed four-second delay to requests under `/api/`. Health, readiness, version, metrics, and test routes are unaffected. The previous version's randomized HTTP 500 behavior has been removed.

The HTTP metrics are `prism_http_requests_total`, `prism_http_request_duration_seconds`, and `prism_http_requests_in_flight`. The request duration histogram uses Prometheus' default latency buckets. `prism_build_info` identifies the application version and deployment color; standard `go_*` and `process_*` metrics expose runtime and process health.

## Try it

```powershell
Invoke-RestMethod http://localhost:8080/version
Invoke-RestMethod http://localhost:8080/api/orders
Invoke-RestMethod http://localhost:8080/api/products
Invoke-RestMethod http://localhost:8080/api/products/sample-widget
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/orders `
  -ContentType "application/json" -Body '{"product":"widget","quantity":2}'
Invoke-WebRequest http://localhost:8080/test/error
```

Run the tests with `go test ./...`.

## Build and run the container

From the `app` directory:

```powershell
docker build -t prism-canary:4.0.0 .
docker run --rm -p 8080:8080 `
  -e APP_VERSION=4.0.0 -e DEPLOYMENT_COLOR=blue `
  prism-canary:4.0.0
```

The image is built as a static Linux binary and runs as a non-root user. Prometheus can scrape `http://localhost:8080/metrics`.
