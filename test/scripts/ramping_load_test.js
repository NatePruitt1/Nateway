import http from "k6/http";
import { check } from "k6";
// USAGE:
// k6 -e TARGET_URL=[target] TARGET_RPS=[target_rps] ramping_load_test.js

const baseUrl = __ENV.TARGET_URL || "http://localhost:8080"
const targetRPS = parseInt(__ENV.TARGET_RPS || '100', 10)
const saveLoc = __ENV.SAVE_LOC || "sample.json"

export const options = {
  summaryTrendStats: ['avg', 'min', 'max', 'p(95)', 'p(99)', 'p(99.9)'],

  // Dummy threshold to force stat generation.
  thresholds: {
    'http_req_duration{scenario:latency_sample}': ['max>=0'],
  },

  scenarios: {
    warmup: {
      executor: "ramping-arrival-rate",
      startRate: 0,
      timeUnit: '1s',
      preAllocatedVUs: 500,
      stages: [
        // Ramp up over 30s
        {duration: "5s", target: targetRPS},
        // Hold for a minute.
        {duration: "5s", target: targetRPS}
      ]
    },

    latency_sample: {
      executor: 'constant-arrival-rate',
      startTime: '10s',
      rate: targetRPS,
      timeUnit: '1s',
      duration: '5s',
      preAllocatedVUs: 500
    }
  }
}

export default function () {
  const res = http.post(baseUrl)
  check(res, {
    'response code was 200': (res) => res.status == 200
  });

}

export function handleSummary(data) {
  const steady_data = data.metrics["http_req_duration{scenario:latency_sample}"]
  return {
    [saveLoc]: JSON.stringify({
      RPS: targetRPS,
      p95: steady_data.values['p(95)'],
      p99: steady_data.values['p(99)'],
      p999: steady_data.values['p(99.9)'],
    }, null, 2),
  }
}