/**
 * Cloudflare Worker analytics proxy helper for `/reai/analytics` and `/reai/analytics/events`.
 *
 * Guarantees:
 * - Suppresses analytics ingestion on `*.workers.dev` preview hosts with `204 No Content` + `Cache-Control: no-store`.
 * - Enforces same-origin POST and bounded payload size.
 * - Forwards validated event batches through an injected callback (e.g. `client.recordAnalyticsEvents(...)`).
 */

import { isSameOriginRequest } from "./checkout.mjs";
import { readBoundedJson } from "./storefront.mjs";

const MAX_BODY_BYTES = 32 * 1024;

/**
 * Handle a storefront browser analytics beacon POST request.
 *
 * @param {Request} request
 * @param {{
 *   forward: (payload: Record<string, unknown>, request: Request) => Promise<void>,
 *   suppressWorkersDev?: boolean,
 *   requireSameOrigin?: boolean,
 * }} options
 * @returns {Promise<Response>}
 */
export async function handleAnalyticsIngest(request, options) {
  const noStore = { "Cache-Control": "no-store", "X-Content-Type-Options": "nosniff" };
  if (request.method !== "POST") {
    return new Response(null, { status: 405, headers: { ...noStore, Allow: "POST" } });
  }

  const url = new URL(request.url);
  if ((options.suppressWorkersDev ?? true) && url.hostname.endsWith(".workers.dev")) {
    return new Response(null, { status: 204, headers: noStore });
  }

  if ((options.requireSameOrigin ?? true) && !isSameOriginRequest(request)) {
    return new Response(null, { status: 403, headers: noStore });
  }

  const payload = await readBoundedJson(request, MAX_BODY_BYTES);
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) {
    return new Response(null, { status: 400, headers: noStore });
  }

  try {
    await options.forward(/** @type {Record<string, unknown>} */ (payload), request);
    return new Response(null, { status: 204, headers: noStore });
  } catch (err) {
    console.error("Analytics forward failed", err);
    return new Response(null, { status: 502, headers: noStore });
  }
}
