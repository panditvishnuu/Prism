# k6 endpoint tests

These scripts exercise the Prism application running at `http://localhost:8080` by default. Start the app before running them. Set `BASE_URL` to an explicitly authorized test deployment when needed. The `/test/*` routes are test fixtures and should not be exposed publicly.

Run from the repository root:

```powershell
k6 run testing/k6/smoke.js
k6 run testing/k6/error-rate.js
k6 run testing/k6/latency.js
k6 run testing/k6/continuous-traffic.js
```

The smoke scenario makes one pass through the probes, catalog and order routes, including creating and deleting its own test order. API routes have the app's intentional four-second delay, so this scenario takes longer than a basic health check.

The continuous, error-rate, and latency scenarios use modest defaults. Their `VUS` setting is limited to 1–5, and `DURATION` accepts seconds or minutes up to 10 minutes:

```powershell
$env:BASE_URL = "http://localhost:8080"
$env:VUS = "2"
$env:DURATION = "1m"
k6 run testing/k6/continuous-traffic.js
```

`error-rate.js` verifies that `/health` succeeds and the deliberate `/test/error` response is HTTP 503; that expected fixture response is not counted as a failed HTTP request. `latency.js` checks p95 targets for health (<500 ms), the intentionally delayed business API (3.9–6 seconds), and `/test/slow?ms=500` (450–1500 ms). Run the latency scenario against a local or controlled environment where the application has its documented four-second API delay.
