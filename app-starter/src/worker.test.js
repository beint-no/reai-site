import assert from "node:assert/strict";
import { createHmac } from "node:crypto";
import test from "node:test";
import worker from "./worker.js";

function mockEnv(overrides = {}) {
  return {
    REAI_API_BASE_URL: "https://app.reai.no",
    ASSETS: {
      async fetch(request) {
        const { pathname } = new URL(request.url);
        if (pathname === "/" || pathname === "/index.html") {
          return new Response("<!doctype html><title>App</title>", {
            status: 200,
            headers: { "Content-Type": "text/html; charset=utf-8" },
          });
        }
        return new Response("Not Found", { status: 404 });
      },
    },
    ...overrides,
  };
}

test("app starter serves GET /api/health with no-store and security headers", async () => {
  const res = await worker.fetch(
    new Request("https://app.example.no/api/health"),
    mockEnv({ REAI_API_TOKEN: "tok-123" }),
  );
  assert.equal(res.status, 200);
  assert.equal(res.headers.get("cache-control"), "no-store");
  assert.equal(res.headers.get("x-content-type-options"), "nosniff");
  assert.deepEqual(await res.json(), {
    ok: true,
    siteConfigured: false,
    publicApiConfigured: true,
  });
});

test("app starter gates /api/app/status behind authentication", async () => {
  const unauth = await worker.fetch(
    new Request("https://app.example.no/api/app/status"),
    mockEnv({ APP_SESSION_SECRET: "secret-1", REAI_API_TOKEN: "tok-1" }),
  );
  assert.equal(unauth.status, 401);

  const auth = await worker.fetch(
    new Request("https://app.example.no/api/app/status", {
      headers: { Authorization: "Bearer secret-1" },
    }),
    mockEnv({ APP_SESSION_SECRET: "secret-1", REAI_API_TOKEN: "tok-1" }),
  );
  assert.equal(auth.status, 200);
  assert.equal(auth.headers.get("cache-control"), "no-store");
});

test("app starter verifies webhook HMAC signatures", async () => {
  const secret = "whsec-test-123";
  const body = JSON.stringify({ event: "order.paid" });
  const sig = createHmac("sha256", secret).update(body).digest("hex");

  const bad = await worker.fetch(
    new Request("https://app.example.no/api/webhooks/reai", {
      method: "POST",
      headers: { "X-Reai-Signature": "sha256=deadbeef" },
      body,
    }),
    mockEnv({ REAI_WEBHOOK_SECRET: secret }),
  );
  assert.equal(bad.status, 401);

  const ok = await worker.fetch(
    new Request("https://app.example.no/api/webhooks/reai", {
      method: "POST",
      headers: { "X-Reai-Signature": `sha256=${sig}` },
      body,
    }),
    mockEnv({ REAI_WEBHOOK_SECRET: secret }),
  );
  assert.equal(ok.status, 200);
  assert.deepEqual(await ok.json(), { received: true });
});

test("app starter serves workers.dev noindex and Disallow-all robots.txt", async () => {
  const robots = await worker.fetch(
    new Request("https://my-app.respiro.workers.dev/robots.txt"),
    mockEnv(),
  );
  assert.equal(robots.status, 200);
  assert.match(await robots.text(), /Disallow:\s*\//);

  const page = await worker.fetch(
    new Request("https://my-app.respiro.workers.dev/"),
    mockEnv(),
  );
  assert.equal(page.status, 200);
  assert.equal(page.headers.get("x-robots-tag"), "noindex, nofollow");
});
