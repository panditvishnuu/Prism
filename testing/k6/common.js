import { check } from "k6";

export const BASE_URL = (__ENV.BASE_URL || "http://localhost:8080").replace(/\/+$/, "");

export function checkStatus(response, expectedStatus, name) {
  return check(response, {
    [`${name} returns ${expectedStatus}`]: (res) => res.status === expectedStatus,
  });
}

export function boundedLoadOptions(defaultVUs = 2, defaultDuration = "1m") {
  const vus = Number(__ENV.VUS || defaultVUs);
  const duration = __ENV.DURATION || defaultDuration;
  const durationMatch = /^([1-9]\d*)(s|m)$/.exec(duration);

  if (!Number.isInteger(vus) || vus < 1 || vus > 5) {
    throw new Error("VUS must be an integer from 1 to 5");
  }
  if (!durationMatch) {
    throw new Error("DURATION must be a positive number of seconds or minutes (for example 30s or 5m)");
  }

  const durationSeconds = Number(durationMatch[1]) * (durationMatch[2] === "m" ? 60 : 1);
  if (durationSeconds > 600) {
    throw new Error("DURATION cannot exceed 10m");
  }

  return { vus, duration };
}
