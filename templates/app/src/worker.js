/**
 * Full-stack Cloudflare Worker app template backed by ReAI Site API + ReAI Public API.
 *
 * Security invariants:
 * - `REAI_API_TOKEN` stays strictly server-side in Worker secrets (never exposed to browser).
 * - `/api/*` routes always return `Cache-Control: no-store` and are never written to `caches.default`.
 * - Privileged `/api/app/*` routes require caller authentication before touching ReAI Public API.
 * - Webhook endpoints verify HMAC-SHA256 signatures via `verifyWebhookHmac`.
 */

import {
  DEFAULT_STATIC_CSP,
  applySecurityHeaders,
  createReaiClients,
  finalizeResponse,
  handleCanonicalRedirect,
  handleWorkersDevRobots,
  jsonResponse,
  verifyWebhookHmac,
} from "../../../reai/sdk/index.mjs";

const CANONICAL_HOST = "";
const STATIC_ASSET_RE =
  /\.(?:avif|css|ico|jpe?g|js|json|map|mp4|png|svg|webm|webp|woff2?)$/i;

/**
 * Constant-time string comparison for bearer/session secrets.
 * @param {string} a
 * @param {string} b
 * @returns {boolean}
 */
function timingSafeEqualString(a, b) {
  const enc = new TextEncoder();
  const ab = enc.encode(a);
  const bb = enc.encode(b);
  if (ab.byteLength !== bb.byteLength) return false;
  let diff = 0;
  for (let i = 0; i < ab.byteLength; i++) {
    diff |= (ab[i] ?? 0) ^ (bb[i] ?? 0);
  }
  return diff === 0;
}

/**
 * Verify a server-side app session/bearer token before invoking privileged ReAI Public API calls.
 * Replace this helper with your real user auth (signed session cookie, OAuth/OIDC, passkey, etc.).
 *
 * @param {Request} request
 * @param {Record<string, unknown>} env
 * @returns {boolean}
 */
function isAuthenticatedAppRequest(request, env) {
  const expected = typeof env["APP_SESSION_SECRET"] === "string" ? env["APP_SESSION_SECRET"].trim() : "";
  if (!expected) return false;
  const auth = request.headers.get("authorization") || "";
  if (!auth.startsWith("Bearer ")) return false;
  return timingSafeEqualString(auth.slice("Bearer ".length).trim(), expected);
}

export default {
  /**
   * @param {Request} request
   * @param {{ ASSETS: { fetch: (req: Request) => Promise<Response> } } & Record<string, unknown>} env
   */
  async fetch(request, env) {
    const url = new URL(request.url);

    if (CANONICAL_HOST) {
      const redirect = handleCanonicalRedirect(request, { canonicalHost: CANONICAL_HOST, status: 301 });
      if (redirect) return redirect;
    }

    const robots = handleWorkersDevRobots(request);
    if (robots) return robots;

    const { site, publicApi } = createReaiClients(env);

    if (url.pathname === "/api/health" && request.method === "GET") {
      return jsonResponse(
        {
          ok: true,
          siteConfigured: Boolean(site),
          publicApiConfigured: Boolean(publicApi),
        },
        { url, status: 200, cacheControl: "no-store", csp: DEFAULT_STATIC_CSP },
      );
    }

    if (url.pathname === "/api/webhooks/reai" && request.method === "POST") {
      const secret = typeof env["REAI_WEBHOOK_SECRET"] === "string" ? env["REAI_WEBHOOK_SECRET"].trim() : "";
      if (!secret) {
        return jsonResponse(
          { error: "Webhook secret is not configured" },
          { url, status: 503, cacheControl: "no-store", csp: DEFAULT_STATIC_CSP },
        );
      }
      const payload = await request.text();
      const rawSig = request.headers.get("x-reai-signature") || "";
      const signatureHex = rawSig.replace(/^sha256=/i, "").trim();
      const ok = signatureHex ? await verifyWebhookHmac({ payload, secret, signatureHex }) : false;
      if (!ok) {
        return jsonResponse(
          { error: "Invalid webhook signature" },
          { url, status: 401, cacheControl: "no-store", csp: DEFAULT_STATIC_CSP },
        );
      }
      return jsonResponse(
        { received: true },
        { url, status: 200, cacheControl: "no-store", csp: DEFAULT_STATIC_CSP },
      );
    }

    if (url.pathname === "/api/app/status" && request.method === "GET") {
      if (!isAuthenticatedAppRequest(request, env)) {
        return jsonResponse(
          { error: "Unauthorized" },
          { url, status: 401, cacheControl: "no-store", csp: DEFAULT_STATIC_CSP },
        );
      }
      if (!publicApi) {
        return jsonResponse(
          { error: "REAI_API_TOKEN is not configured" },
          { url, status: 503, cacheControl: "no-store", csp: DEFAULT_STATIC_CSP },
        );
      }
      return jsonResponse(
        { ok: true, connected: true },
        { url, status: 200, cacheControl: "no-store", csp: DEFAULT_STATIC_CSP },
      );
    }

    const assetResponse = await env.ASSETS.fetch(request);
    const headers = new Headers(assetResponse.headers);
    applySecurityHeaders(headers, { url, csp: DEFAULT_STATIC_CSP });
    headers.set(
      "Cache-Control",
      assetResponse.ok
        ? STATIC_ASSET_RE.test(url.pathname)
          ? "public, max-age=3600, stale-while-revalidate=86400"
          : "public, max-age=300, stale-while-revalidate=3600"
        : "no-store",
    );
    return finalizeResponse(
      new Response(assetResponse.body, {
        status: assetResponse.status,
        statusText: assetResponse.statusText,
        headers,
      }),
      url,
      { csp: DEFAULT_STATIC_CSP },
    );
  },
};
