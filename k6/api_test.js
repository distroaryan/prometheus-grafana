import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  stages: [
    { duration: "30s", target: 20 },  // ramp up to 20 users
    { duration: "1m", target: 20 },   // stay at 20 users
    { duration: "30s", target: 0 },   // ramp down
  ],
  thresholds: {
    http_req_duration: ["p(95)<500"], // 95% of requests must finish within 500ms
    http_req_failed: ["rate<0.1"],    // error rate must be below 10%
  },
};

const BASE_URL = "http://host.docker.internal:8080";

export default function () {
  // Hit root
  const root = http.get(`${BASE_URL}/`);
  check(root, { "root status 200": (r) => r.status === 200 });

  // Hit get-user - success
  const userOk = http.get(`${BASE_URL}/get-user`);
  check(userOk, { "get-user 200": (r) => r.status === 200 });

  // Hit get-user - 500
  const userErr = http.get(`${BASE_URL}/get-user?param=error`);
  check(userErr, { "get-user 500": (r) => r.status === 500 });

  // Hit get-user - 404
  const userNotFound = http.get(`${BASE_URL}/get-user?param=not-found`);
  check(userNotFound, { "get-user 404": (r) => r.status === 404 });

  // Hit get-role - success
  const roleOk = http.get(`${BASE_URL}/get-role`);
  check(roleOk, { "get-role 200": (r) => r.status === 200 });

  // Hit get-role - 500
  const roleErr = http.get(`${BASE_URL}/get-role?param=error`);
  check(roleErr, { "get-role 500": (r) => r.status === 500 });

  // Hit get-level - success
  const levelOk = http.get(`${BASE_URL}/get-level`);
  check(levelOk, { "get-level 200": (r) => r.status === 200 });

  // Hit get-level - 404
  const levelNotFound = http.get(`${BASE_URL}/get-level?param=not-found`);
  check(levelNotFound, { "get-level 404": (r) => r.status === 404 });

  sleep(1);
}