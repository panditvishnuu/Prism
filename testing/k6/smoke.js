import http from "k6/http";
import { check } from "k6";
import { BASE_URL, checkStatus } from "./common.js";

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    checks: ["rate==1"],
  },
};

const jsonHeaders = { headers: { "Content-Type": "application/json" } };

export default function () {
  let response = http.get(`${BASE_URL}/`, { tags: { name: "GET /" } });
  checkStatus(response, 200, "GET /");
  check(response, { "overview contains route list": (res) => res.json("routes") !== undefined });

  for (const [path, name] of [
    ["/health", "GET /health"],
    ["/ready", "GET /ready"],
    ["/version", "GET /version"],
    ["/metrics", "GET /metrics"],
    ["/api/orders", "GET /api/orders"],
    ["/api/orders/1", "GET /api/orders/{id}"],
    ["/api/products", "GET /api/products"],
    ["/api/products/sample-widget", "GET /api/products/{id}"],
    ["/test/echo", "GET /test/echo"],
    ["/test/slow?ms=25", "GET /test/slow"],
  ]) {
    response = http.get(`${BASE_URL}${path}`, { tags: { name } });
    checkStatus(response, 200, name);
  }

  response = http.post(
    `${BASE_URL}/api/orders`,
    JSON.stringify({ product: "k6-smoke-test", quantity: 1 }),
    { ...jsonHeaders, tags: { name: "POST /api/orders" } },
  );
  const orderCreated = checkStatus(response, 201, "POST /api/orders");
  const createdOrderId = orderCreated ? response.json("id") : undefined;
  check(response, { "created order has an ID": () => Boolean(createdOrderId) });

  if (createdOrderId) {
    const orderPath = `/api/orders/${createdOrderId}`;
    response = http.get(`${BASE_URL}${orderPath}`, { tags: { name: "GET /api/orders/{id}" } });
    checkStatus(response, 200, "GET created order");

    response = http.del(`${BASE_URL}${orderPath}`, null, { tags: { name: "DELETE /api/orders/{id}" } });
    checkStatus(response, 204, "DELETE created order");
  }

  response = http.get(`${BASE_URL}/test/error`, {
    responseCallback: http.expectedStatuses(503),
    tags: { name: "GET /test/error" },
  });
  checkStatus(response, 503, "GET /test/error");
}
