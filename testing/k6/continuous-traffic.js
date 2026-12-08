import http from "k6/http";
import { BASE_URL, boundedLoadOptions, checkStatus } from "./common.js";

export const options = {
  ...boundedLoadOptions(),
  thresholds: {
    checks: ["rate==1"],
    http_req_failed: ["rate<0.01"],
  },
};

export default function () {
  for (const [path, name] of [
    ["/health", "GET /health"],
    ["/version", "GET /version"],
    ["/api/products", "GET /api/products"],
    ["/api/orders", "GET /api/orders"],
  ]) {
    const response = http.get(`${BASE_URL}${path}`, { tags: { name } });
    checkStatus(response, 200, name);
  }
}
