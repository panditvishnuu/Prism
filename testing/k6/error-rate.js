import http from "k6/http";
import { BASE_URL, boundedLoadOptions, checkStatus } from "./common.js";

export const options = {
  ...boundedLoadOptions(1, "30s"),
  thresholds: {
    checks: ["rate==1"],
    http_req_failed: ["rate<0.01"],
  },
};

export default function () {
  const healthyResponse = http.get(`${BASE_URL}/health`, { tags: { name: "GET /health" } });
  checkStatus(healthyResponse, 200, "GET /health");

  const expectedErrorResponse = http.get(`${BASE_URL}/test/error`, {
    responseCallback: http.expectedStatuses(503),
    tags: { name: "GET /test/error" },
  });
  checkStatus(expectedErrorResponse, 503, "GET /test/error");
}