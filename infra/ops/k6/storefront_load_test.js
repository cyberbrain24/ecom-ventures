/**
 * Throttled k6 load test for Ecom Ventures multi-tenant storefront & API.
 * SAFETY: Run against STAGING or during a low-traffic window—do NOT saturate the
 * shared VPS while live Poshplex orders are active.
 *
 * Usage:
 *   BASE_URL=https://miorbd.com API_URL=https://api.dropiobd.com k6 run infra/ops/k6/storefront_load_test.js
 */
import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://127.0.0.1:5100';
const API_URL = __ENV.API_URL || 'http://127.0.0.1:5000';
const STORE_HOST = __ENV.STORE_HOST || 'miorbd.com';

export const options = {
  stages: [
    { duration: '30s', target: 10 },
    { duration: '1m', target: 25 },
    { duration: '30s', target: 0 },
  ],
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
  },
};

export default function () {
  const headers = { 'x-storefront-host': STORE_HOST };

  const health = http.get(`${API_URL}/readyz`);
  check(health, { 'readyz 200': (r) => r.status === 200 });

  const home = http.get(`${BASE_URL}/`, { headers });
  check(home, { 'storefront home 200': (r) => r.status === 200 });

  const catalog = http.get(`${API_URL}/api/v1/storefront/products?page=1&limit=20`, { headers });
  check(catalog, { 'catalog API 200': (r) => r.status === 200 });

  const categories = http.get(`${API_URL}/api/v1/storefront/categories`, { headers });
  check(categories, { 'categories API 200': (r) => r.status === 200 });

  sleep(1);
}
