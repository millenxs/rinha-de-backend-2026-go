import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  vus: 5,
  duration: "10s",
};

const BASE_URL = __ENV.BASE_URL || "http://host.docker.internal:9999";

export default function () {
  const payload = JSON.stringify({
    id: `tx-${__VU}-${Date.now()}`,
    transaction: {
      amount: 41.12,
      installments: 2,
      requested_at: new Date().toISOString(),
    },
    customer: {
      avg_amount: 82.24,
      tx_count_24h: 3,
      known_merchants: ["MERC-003", "MERC-016"],
    },
    merchant: {
      id: "MERC-016",
      mcc: "5411",
      avg_amount: 60.25,
    },
    terminal: {
      is_online: false,
      card_present: true,
      km_from_home: 29.23,
    },
    last_transaction: null,
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  const res = http.post(`${BASE_URL}/fraud-score`, payload, params);

  check(res, {
    "status is 200": (r) => r.status === 200,
    "has approved": (r) => r.json("approved") !== undefined,
    "has fraud_score": (r) => r.json("fraud_score") !== undefined,
  });

  sleep(1);
}
