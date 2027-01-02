/**
 * Standard Cloudflare Worker security headers, canonical www->apex redirects,
 * and *.workers.dev noindex / robots.txt guards for ReAI storefronts.
 */

export const DEFAULT_CSP =
  "default-src 'self'; img-src 'self' https: data:; script-src 'self'; style-src 'self'; font-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'self'; object-src 'none'";

export const DEFAULT_PERMISSIONS_POLICY = "camera=(), microphone=(), geolocation=(), payment=()";
export const DEFAULT_REFERRER_POLICY = "strict-origin-when-cross-origin";
export const DEFAULT_HSTS = "max-age=31536000; includeSubDomains";

/**
 * Apply baseline ReAI security headers, HTTPS HSTS, and *.workers.dev X-Robots-Tag noindex.
 * @param {Headers} headers
 * @param {{
 *   url: URL,
 *   csp?: string,
 *   permissionsPolicy?: string,
 *   referrerPolicy?: string,
 *   hsts?: string,
 * }} options
 */
export function applySecurityHeaders(headers, options) {
  headers.set("Content-Security-Policy", options.csp ?? DEFAULT_CSP);
  headers.set("X-Content-Type-Options", "nosniff");
  headers.set("Referrer-Policy", options.referrerPolicy ?? DEFAULT_REFERRER_POLICY);
  headers.set("Permissions-Policy", options.permissionsPolicy ?? DEFAULT_PERMISSIONS_POLICY);
  if (options.url.protocol === "https:") {
    headers.set("Strict-Transport-Security", options.hsts ?? DEFAULT_HSTS);
  }
  if (options.url.hostname.endsWith(".workers.dev")) {
    headers.set("X-Robots-Tag", "noindex, nofollow");
  }
  return headers;
}

/**
 * Redirect www.<canonicalHost> to https://<canonicalHost>, preserving path and query string.
 * Supports either a single `canonicalHost` or multiple `canonicalHosts` (e.g. multi-domain markets).
 * Returns null if the request does not require a canonical redirect.
 * @param {Request} request
 * @param {{ canonicalHost?: string, canonicalHosts?: string[], status?: 301 | 308 }} options
 * @returns {Response | null}
 */
export function handleCanonicalRedirect(request, options) {
  const url = new URL(request.url);
  const requestHost = url.hostname.toLowerCase();
  const candidates = Array.isArray(options.canonicalHosts)
    ? options.canonicalHosts
        .map((host) => String(host || "").trim().toLowerCase())
        .filter((host) => host && !host.startsWith("www."))
    : options.canonicalHost
      ? [options.canonicalHost.trim().toLowerCase().replace(/^www\./, "")].filter(Boolean)
      : [];
  const matched = candidates.find((canonical) => requestHost === `www.${canonical}`);
  if (!matched) {
    return null;
  }
  const target = `https://${matched}${url.pathname}${url.search}`;
  const headers = new Headers({ Location: target, "Cache-Control": "public, max-age=3600" });
  if (url.protocol === "https:") {
    headers.set("Strict-Transport-Security", DEFAULT_HSTS);
  }
  return new Response(null, { status: options.status ?? 301, headers });
}

/**
 * Serve a Disallow-all robots.txt on *.workers.dev preview hosts so search engines never index previews.
 * Returns null for non-preview hosts or non-robots paths.
 * @param {Request} request
 * @returns {Response | null}
 */
export function handleWorkersDevRobots(request) {
  const url = new URL(request.url);
  if (!url.hostname.endsWith(".workers.dev") || url.pathname !== "/robots.txt") {
    return null;
  }
  const headers = new Headers({
    "Content-Type": "text/plain; charset=utf-8",
    "Cache-Control": "no-store",
    "X-Content-Type-Options": "nosniff",
    "X-Robots-Tag": "noindex, nofollow",
  });
  if (url.protocol === "https:") {
    headers.set("Strict-Transport-Security", DEFAULT_HSTS);
  }
  if (request.method !== "GET" && request.method !== "HEAD") {
    headers.set("Allow", "GET, HEAD");
    return new Response("Method Not Allowed", { status: 405, headers });
  }
  return new Response(request.method === "HEAD" ? null : "User-agent: *\nDisallow: /\n", {
    status: 200,
    headers,
  });
}

/**
 * Normalize a URL, string, or Request into a URL instance.
 * @param {URL | string | Request} input
 * @returns {URL}
 */
function toUrl(input) {
  if (input instanceof URL) return input;
  if (typeof input === "string") return new URL(input);
  return new URL(input.url);
}

/**
 * Add Strict-Transport-Security to an HTTPS response when not already present.
 * Leaves non-HTTPS responses and responses that already set HSTS untouched.
 * @param {Response} response
 * @param {URL | string | Request} urlOrRequest
 * @param {string} [hsts=DEFAULT_HSTS]
 * @returns {Response}
 */
export function withHsts(response, urlOrRequest, hsts = DEFAULT_HSTS) {
  const url = toUrl(urlOrRequest);
  if (url.protocol !== "https:" || response.headers.has("Strict-Transport-Security")) {
    return response;
  }
  const headers = new Headers(response.headers);
  headers.set("Strict-Transport-Security", hsts);
  return new Response(response.body, {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}

/**
 * Wrap any Response (including env.ASSETS.fetch responses or custom HTML/redirect responses)
 * to guarantee HTTPS HSTS, baseline security headers, and *.workers.dev X-Robots-Tag noindex.
 * Existing response headers are preserved unless overwrite is true; X-Robots-Tag on *.workers.dev
 * is always enforced.
 * @param {Response} response
 * @param {URL | string | Request} urlOrRequest
 * @param {{
 *   csp?: string,
 *   applyDefaultCsp?: boolean,
 *   permissionsPolicy?: string,
 *   referrerPolicy?: string,
 *   hsts?: string,
 *   frameOptions?: string,
 *   overwrite?: boolean,
 * }} [options]
 * @returns {Response}
 */
export function finalizeResponse(response, urlOrRequest, options = {}) {
  const url = toUrl(urlOrRequest);
  const headers = new Headers(response.headers);
  const set = (name, value) => {
    if (options.overwrite || !headers.has(name)) {
      headers.set(name, value);
    }
  };
  if (options.csp || options.applyDefaultCsp) {
    set("Content-Security-Policy", options.csp ?? DEFAULT_CSP);
  }
  set("X-Content-Type-Options", "nosniff");
  set("Referrer-Policy", options.referrerPolicy ?? DEFAULT_REFERRER_POLICY);
  set("Permissions-Policy", options.permissionsPolicy ?? DEFAULT_PERMISSIONS_POLICY);
  if (options.frameOptions) {
    set("X-Frame-Options", options.frameOptions);
  }
  if (url.protocol === "https:") {
    set("Strict-Transport-Security", options.hsts ?? DEFAULT_HSTS);
  }
  if (url.hostname.endsWith(".workers.dev")) {
    headers.set("X-Robots-Tag", "noindex, nofollow");
  }
  return new Response(response.body, {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}
