/**
 * Reusable Cloudflare Worker helpers for ReAI Site API storefronts:
 * - Bounded JSON body reader (`readBoundedJson`)
 * - Checkout line & analytics batch validators (`parseCheckoutLines`, `extractAttribution`, `sanitizeAnalyticsBatch`)
 * - Batched live variant availability loader (`loadVariantAvailability`, never cached)
 * - Tenant-isolated `caches.default` storefront/site loader (`createStorefrontLoader`) with ETag/304, SWR, and stale-if-error
 */

import { createIsolatedSiteCache } from "./cache.mjs";

const UUID_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

const ANALYTICS_KINDS = new Set([
  "page_view",
  "product_view",
  "add_to_cart",
  "remove_from_cart",
  "checkout_view",
]);

const ATTRIBUTION_FIELDS = /** @type {const} */ ([
  ["utmSource", 100],
  ["utmMedium", 100],
  ["utmCampaign", 150],
  ["utmId", 100],
  ["utmContent", 150],
  ["utmTerm", 150],
  ["referrerHost", 253],
]);

/**
 * Unwrap a generated ReaiSiteClient response, throwing an Error with `.status` and `.response` on non-2xx.
 * @param {Promise<{ response: Response }> | { response: Response }} result
 * @returns {Promise<any>}
 */
export async function unwrapSiteDelivery(result) {
  const { response } = await result;
  if (!response.ok) {
    /** @type {Error & { status?: number, response?: Response }} */
    const error = new Error(`Site API returned ${response.status}`);
    error.status = response.status;
    error.response = response;
    throw error;
  }
  return response.json();
}

/**
 * Read and parse a JSON request body while enforcing a strict byte limit.
 * Returns `null` when the body is missing, exceeds `limit`, or is invalid JSON.
 * @param {Request} request
 * @param {number} [limit=16384]
 * @returns {Promise<any>}
 */
export async function readBoundedJson(request, limit = 16_384) {
  const reader = request.body?.getReader();
  if (!reader) return null;
  const decoder = new TextDecoder();
  let raw = "";
  let bytes = 0;
  while (true) {
    const { done, value } = await reader.read();
    if (done) break;
    bytes += value.byteLength;
    if (bytes > limit) {
      await reader.cancel();
      return null;
    }
    raw += decoder.decode(value, { stream: true });
  }
  try {
    return JSON.parse(raw + decoder.decode());
  } catch {
    return null;
  }
}

/**
 * Validate and normalize checkout/cart lines including optional recurring purchases.
 * Returns `null` if invalid.
 * @param {any} body
 * @param {{ maxLines?: number, maxQuantity?: number }} [options]
 * @returns {Array<{ variantId: string, quantity: number, subscriptionPlanId?: string }> | null}
 */
export function parseCheckoutLines(body, options = {}) {
  const maxLines = options.maxLines ?? 100;
  const maxQuantity = options.maxQuantity ?? 20;
  if (
    !body ||
    !Array.isArray(body.lines) ||
    body.lines.length < 1 ||
    body.lines.length > maxLines
  ) {
    return null;
  }
  /** @type {Array<{ variantId: string, quantity: number, subscriptionPlanId?: string }>} */
  const lines = [];
  for (const line of body.lines) {
    const variantId = line?.variantId;
    const quantity = line?.quantity;
    if (
      typeof variantId !== "string" ||
      !UUID_RE.test(variantId) ||
      !Number.isInteger(quantity) ||
      quantity < 1 ||
      quantity > maxQuantity
    ) {
      return null;
    }
    const { subscriptionPlanId } = line;
    if (line.subscriptionIntervalMonths != null ||
        (subscriptionPlanId != null && (typeof subscriptionPlanId !== "string" || !UUID_RE.test(subscriptionPlanId)))) {
      return null;
    }
    lines.push(subscriptionPlanId == null
      ? { variantId, quantity }
      : { variantId, quantity, subscriptionPlanId });
  }
  return lines;
}

/**
 * @param {unknown} value
 * @param {number} maxLen
 */
function validOptionalString(value, maxLen) {
  return value == null || (typeof value === "string" && value.length <= maxLen);
}

/**
 * Extract trimmed, length-bounded UTM and referrer attribution fields from an object.
 * @param {any} obj
 * @returns {Record<string, string>}
 */
export function extractAttribution(obj) {
  if (!obj || typeof obj !== "object") return {};
  /** @type {Record<string, string>} */
  const out = {};
  for (const [key, maxLen] of ATTRIBUTION_FIELDS) {
    if (typeof obj[key] === "string") {
      const trimmed = obj[key].trim();
      if (trimmed && trimmed.length <= maxLen) out[key] = trimmed;
    }
  }
  return out;
}

/**
 * Validate and sanitize a storefront analytics event batch before forwarding to ReAI.
 * Returns `null` if any event is malformed.
 * @param {any} body
 * @returns {{ events: Array<Record<string, unknown>>, emailVisitTracking?: true } | null}
 */
export function sanitizeAnalyticsBatch(body) {
  if (
    !body ||
    !Array.isArray(body.events) ||
    body.events.length < 1 ||
    body.events.length > 25
  ) {
    return null;
  }
  /** @type {Array<Record<string, unknown>>} */
  const events = [];
  for (const event of body.events) {
    if (
      !event ||
      typeof event.id !== "string" ||
      !UUID_RE.test(event.id) ||
      typeof event.sessionId !== "string" ||
      !UUID_RE.test(event.sessionId) ||
      !ANALYTICS_KINDS.has(event.kind) ||
      typeof event.path !== "string" ||
      event.path.length > 500 ||
      !/^\/[^?#\s]*$/.test(event.path)
    ) {
      return null;
    }
    if (
      event.productId != null &&
      (typeof event.productId !== "string" || !UUID_RE.test(event.productId))
    ) {
      return null;
    }
    if (
      event.variantId != null &&
      (typeof event.variantId !== "string" || !UUID_RE.test(event.variantId))
    ) {
      return null;
    }
    if (
      event.campaignRecipient != null &&
      (typeof event.campaignRecipient !== "string" ||
        !UUID_RE.test(event.campaignRecipient))
    ) {
      return null;
    }
    if (
      !validOptionalString(event.utmSource, 100) ||
      !validOptionalString(event.utmMedium, 100) ||
      !validOptionalString(event.utmCampaign, 150) ||
      !validOptionalString(event.utmId, 100) ||
      !validOptionalString(event.utmContent, 150) ||
      !validOptionalString(event.utmTerm, 150) ||
      !validOptionalString(event.referrerHost, 253)
    ) {
      return null;
    }
    if (
      event.quantity != null &&
      (!Number.isInteger(event.quantity) ||
        event.quantity < 1 ||
        event.quantity > 100)
    ) {
      return null;
    }
    events.push({
      id: event.id,
      sessionId: event.sessionId,
      kind: event.kind,
      path: event.path,
      ...(event.productId ? { productId: event.productId } : {}),
      ...(event.variantId ? { variantId: event.variantId } : {}),
      ...(event.campaignRecipient
        ? { campaignRecipient: event.campaignRecipient }
        : {}),
      ...extractAttribution(event),
      ...(event.quantity != null ? { quantity: event.quantity } : {}),
    });
  }
  return {
    events,
    ...(body.emailVisitTracking === true ? { emailVisitTracking: true } : {}),
  };
}

/**
 * Fetch live variant availability in batches of 100 (never cached), setting `variant.outOfStock`
 * on each variant in `products` and returning `{ entries }` (or `{ entries: null }` on failure).
 * @param {{ availabilities: (ids: string[], context?: Record<string, string>) => Promise<{ response: Response }> }} client
 * @param {Array<{ variants?: Array<{ id: string, outOfStock?: boolean }> }>} products
 * @param {Record<string, string>} [context]
 * @returns {Promise<{ entries: Array<[string, string]> | null }>}
 */
export async function loadVariantAvailability(client, products, context) {
  const ids = [
    ...new Set(
      (products || []).flatMap((product) =>
        (product.variants || []).map((variant) => variant.id),
      ),
    ),
  ];
  if (!ids.length) return { entries: [] };
  /** @type {string[][]} */
  const batches = [];
  for (let start = 0; start < ids.length; start += 100) {
    batches.push(ids.slice(start, start + 100));
  }
  try {
    const results = await Promise.all(
      batches.map((batch) =>
        unwrapSiteDelivery(client.availabilities(batch, context)),
      ),
    );
    /** @type {Map<string, string>} */
    const availability = new Map();
    for (const batch of results) {
      for (const variant of batch.variants || []) {
        availability.set(variant.variantId, variant.status);
      }
    }
    for (const product of products || []) {
      for (const variant of product.variants || []) {
        variant.outOfStock = availability.get(variant.id) !== "AVAILABLE";
      }
    }
    return {
      entries: ids.map((id) => [id, availability.get(id) || "OUT_OF_STOCK"]),
    };
  } catch (error) {
    console.error("Availability check failed", error);
    return { entries: null };
  }
}

/**
 * Create a tenant-isolated Cloudflare edge cache loader for Site metadata and Storefront snapshots.
 * Supports ETag / 304 revalidation, SWR via `ctx.waitUntil`, stale-if-error, and `structuredClone` isolation.
 *
 * @param {{
 *   client: {
 *     site: () => Promise<{ response: Response }>,
 *     storefront: (context: { market: string, locale: string }, etag?: string | null) => Promise<{ response: Response }>,
 *   },
 *   origin: string,
 *   apiBaseUrl: string,
 *   credential: string,
 *   cache?: Cache,
 *   version?: string,
 *   freshMs?: number,
 *   swrMs?: number,
 *   retentionSeconds?: number,
 * }} options
 */
export function createStorefrontLoader(options) {
  const siteCache = createIsolatedSiteCache({
    origin: options.origin,
    apiBaseUrl: options.apiBaseUrl,
    credential: options.credential,
    ...(options.cache ? { cache: options.cache } : {}),
    version: options.version ?? "v1",
    freshMs: options.freshMs ?? 60_000,
    swrMs: options.swrMs ?? 300_000,
    retentionSeconds: options.retentionSeconds ?? 86_400,
    clone: true,
    onRefreshError(error, key) {
      console.error(`Storefront cache refresh failed for ${key}`, error);
    },
  });

  /**
   * @param {{ waitUntil?: (promise: Promise<unknown>) => void }} [ctx]
   */
  function getSite(ctx) {
    return siteCache.getOrFetch(
      "site",
      async () => ({ status: 200, data: await unwrapSiteDelivery(options.client.site()), etag: null }),
      ctx,
    );
  }

  /**
   * @param {{ market: string, locale: string }} context
   * @param {{ waitUntil?: (promise: Promise<unknown>) => void }} [ctx]
   */
  function getStorefront(context, ctx) {
    const key = `storefront/${encodeURIComponent(context.market)}/${encodeURIComponent(context.locale)}`;
    return siteCache.getOrFetch(
      key,
      async (etag) => {
        const { response } = await options.client.storefront(context, etag);
        if (response.status === 304) {
          return { status: 304, etag: response.headers.get("ETag") };
        }
        if (!response.ok) {
          /** @type {Error & { status?: number, response?: Response }} */
          const error = new Error(`Site API returned ${response.status}`);
          error.status = response.status;
          error.response = response;
          throw error;
        }
        return {
          status: 200,
          data: await response.json(),
          etag: response.headers.get("ETag"),
        };
      },
      ctx,
    );
  }

  return { getSite, getStorefront };
}
