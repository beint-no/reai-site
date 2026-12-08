import assert from "node:assert/strict";
import test from "node:test";
import worker from "./worker.js";

function mockEnv(files = {}) {
  return {
    REAI_API_BASE_URL: "https://app.reai.no",
    ASSETS: {
      async fetch(request) {
        const { pathname } = new URL(request.url);
        const body = files[pathname];
        if (body !== undefined) {
          return new Response(body, {
            status: 200,
            headers: { "Content-Type": pathname.endsWith(".css") ? "text/css" : "text/html; charset=utf-8" },
          });
        }
        return new Response("Not Found", { status: 404 });
      },
    },
  };
}

test("static starter serves HTML with security headers and workers.dev noindex", async () => {
  const res = await worker.fetch(
    new Request("https://example-site.respiro.workers.dev/"),
    mockEnv({ "/": "<!doctype html><title>Example</title>" }),
    {},
  );
  assert.equal(res.status, 200);
  assert.equal(res.headers.get("x-content-type-options"), "nosniff");
  assert.equal(res.headers.get("x-robots-tag"), "noindex, nofollow");
  assert.ok(res.headers.get("content-security-policy"));
  assert.match(res.headers.get("strict-transport-security") || "", /max-age=/);
});

test("static starter serves Disallow-all robots.txt on workers.dev", async () => {
  const res = await worker.fetch(
    new Request("https://example-site.respiro.workers.dev/robots.txt"),
    mockEnv(),
    {},
  );
  assert.equal(res.status, 200);
  assert.match(await res.text(), /Disallow:\s*\//);
});

test("static starter enforces same-origin on POST /api/newsletter", async () => {
  const res = await worker.fetch(
    new Request("https://example.no/api/newsletter", {
      method: "POST",
      headers: { Origin: "https://evil.example", "Content-Type": "application/json" },
      body: JSON.stringify({ email: "post+test@aiak.no" }),
    }),
    { ...mockEnv(), REAI_SITE_CREDENTIAL: "test-token" },
    {},
  );
  assert.equal(res.status, 403);
  assert.equal(res.headers.get("x-content-type-options"), "nosniff");
});

test("static starter validates email/consent and fails closed on Turnstile when configured", async () => {
  const env = { ...mockEnv(), REAI_SITE_CREDENTIAL: "test-token", TURNSTILE_SECRET_KEY: "secret" };
  const bad = await worker.fetch(
    new Request("https://example.no/api/newsletter", {
      method: "POST",
      headers: { Origin: "https://example.no", "Content-Type": "application/json" },
      body: JSON.stringify({ email: "post+test@aiak.no", consent: false }),
    }),
    env,
    {},
  );
  assert.equal(bad.status, 400);

  const missingToken = await worker.fetch(
    new Request("https://example.no/api/newsletter", {
      method: "POST",
      headers: { Origin: "https://example.no", "Content-Type": "application/json" },
      body: JSON.stringify({ email: "post+test@aiak.no", consent: true }),
    }),
    env,
    {},
  );
  assert.equal(missingToken.status, 403);
});
