import http from "k6/http";
import { Trend } from "k6/metrics";
import { BASE_URL, boundedLoadOptions, checkStatus } from "./common.js";

const healthLatency = new Trend("health_latency", true);
const apiLatency = new Trend("business_api_latency", true);
const controlledDelayLatency = new Trend("controlled_delay_latency", true);

export const options = {
  ...boundedLoadOptions(1, "30s"),
  thresholds: {
    checks: ["rate==1"],
    health_latency: ["p(95)<500"],
    business_api_latency: ["p(95)>3900", "p(95)<6000"],
    controlled_delay_latency: ["p(95)>450", "p(95)<1500"],
  },
};

export default function () {
  let response = http.get(`${BASE_URL}/health`, { tags: { name: "GET /health" } });
  checkStatus(response, 200, "GET /health");
  healthLatency.add(response.timings.duration);

  response = http.get(`${BASE_URL}/api/products`, { tags: { name: "GET /api/products" } });
  checkStatus(response, 200, "GET /api/products");
  apiLatency.add(response.timings.duration);

  response = http.get(`${BASE_URL}/test/slow?ms=500`, { tags: { name: "GET /test/slow" } });
  checkStatus(response, 200, "GET /test/slow");
  controlledDelayLatency.add(response.timings.duration);
}
