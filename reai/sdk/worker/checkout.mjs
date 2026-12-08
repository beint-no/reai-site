/**
 * Checkout safety guards for ReAI Site API Workers:
 * - Enforces CHECKOUT_ENABLED / STOREFRONT_CHECKOUT_ENABLED environment flags.
 * - Rejects cross-origin mutation POST requests (CSRF protection).
 * - Validates hosted checkoutUrl destinations against the configured ReAI API origin.
 */

/**
 * Returns false when checkout is explicitly disabled in Worker environment bindings.
 * @param {Record<string, unknown> | undefined | null} env
 */
export function isCheckoutEnabled(env) {
  if (!env) return true;
  if (env["CHECKOUT_ENABLED"] === "false" || env["CHECKOUT_ENABLED"] === false) return false;
  if (env["STOREFRONT_CHECKOUT_ENABLED"] === "false" || env["STOREFRONT_CHECKOUT_ENABLED"] === false) return false;
  return true;
}

/**
 * Verify that a state-changing browser request comes from the same origin (CSRF guard).
 * @param {Request} request
 * @returns {boolean}
 */
export function isSameOriginRequest(request) {
  const url = new URL(request.url);
  const origin = request.headers.get("origin");
  if (origin) {
    return origin === url.origin;
  }
  const secFetchSite = request.headers.get("sec-fetch-site");
  if (secFetchSite) {
    return secFetchSite === "same-origin" || secFetchSite === "none";
  }
  return false;
}

/**
 * Validate a hosted checkoutUrl returned by ReaiSiteClient.createCheckoutSession()
 * before handing it back to the browser. Prevents open redirects if upstream data is unexpected.
 *
 * @param {string} checkoutUrl
 * @param {string} allowedApiBaseUrl
 * @returns {string}
 */
export function assertSafeCheckoutUrl(checkoutUrl, allowedApiBaseUrl) {
  if (typeof checkoutUrl !== "string" || checkoutUrl.trim() === "") {
    throw new Error("Missing hosted checkoutUrl");
  }
  const dest = new URL(checkoutUrl);
  const allowed = new URL(allowedApiBaseUrl);
  if (dest.protocol !== "https:" && allowed.hostname !== "localhost" && allowed.hostname !== "127.0.0.1") {
    throw new Error("Invalid checkout destination protocol");
  }
  if (dest.origin !== allowed.origin) {
    throw new Error(`Unexpected checkout destination origin: ${dest.origin}`);
  }
  return dest.toString();
}
