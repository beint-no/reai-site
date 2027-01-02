/**
 * Composable Cloudflare Worker factory for static HTML/asset sites (e.g. brochure,
 * restaurant, and service sites without ReAI Site API commerce).
 *
 * Built on ./security.mjs so every static site gets identical:
 * - www -> apex 301 canonical redirects (preserving path and query string)
 * - *.workers.dev X-Robots-Tag noindex and Disallow-all /robots.txt
 * - HTTPS-only HSTS, CSP, X-Content-Type-Options, Referrer-Policy, Permissions-Policy
 * - Links to other pages are fetched on hover or tap (`withLinkPrefetch`)
 * - Separate cache headers for CSS and JavaScript, other static assets and HTML pages, with no-store on errors
 */

import {
  DEFAULT_HSTS,
  DEFAULT_PERMISSIONS_POLICY,
  applySecurityHeaders,
  handleCanonicalRedirect,
  handleWorkersDevRobots,
} from "./security.mjs";
import { REVALIDATE_CACHE, assetCacheControl, withLinkPrefetch } from "./response.mjs";

const DEFAULT_STATIC_ASSET_RE =
  /\.(?:avif|css|eot|gif|ico|jpe?g|js|json|map|mp4|ogg|otf|png|svg|ttf|webm|webp|woff2?)$/i;

export const DEFAULT_STATIC_CSP =
  "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' https: data:; script-src 'self' https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; form-action 'self' mailto:; base-uri 'self'; frame-ancestors 'none'; object-src 'none'";

/**
 * Create a Cloudflare Worker entrypoint for a static site backed by `env.ASSETS`.
 *
 * @param {{
 *   canonicalHost?: string,
 *   canonicalHosts?: string[],
 *   contentSecurityPolicy?: string,
 *   permissionsPolicy?: string,
 *   referrerPolicy?: string,
 *   hsts?: string,
 *   assetCache?: string,
 *   pageCache?: string,
 *   immutablePath?: (pathname: string) => boolean,
 *   beforeRequest?: (ctx: { request: Request, env: Record<string, unknown>, context: unknown, url: URL }) => Response | null | undefined | Promise<Response | null | undefined>,
 * }} [options]
 */
export function createStaticSiteWorker({
  canonicalHost,
  canonicalHosts,
  contentSecurityPolicy = DEFAULT_STATIC_CSP,
  permissionsPolicy = DEFAULT_PERMISSIONS_POLICY,
  referrerPolicy = "strict-origin-when-cross-origin",
  hsts = DEFAULT_HSTS,
  assetCache = "public, max-age=3600, stale-while-revalidate=86400",
  pageCache = REVALIDATE_CACHE,
  immutablePath = (pathname) => DEFAULT_STATIC_ASSET_RE.test(pathname),
  beforeRequest,
} = {}) {
  return withLinkPrefetch({
    /**
     * @param {Request} request
     * @param {{ ASSETS: { fetch: (req: Request) => Promise<Response> } } & Record<string, unknown>} env
     * @param {unknown} context
     */
    async fetch(request, env, context) {
      const url = new URL(request.url);
      const rawCanonicalList = env?.["REAI_CANONICAL_HOSTS"];
      const envCanonicalHosts =
        typeof rawCanonicalList === "string"
          ? rawCanonicalList.split(",").map((h) => h.trim()).filter(Boolean)
          : [];
      const rawCanonical = env?.["REAI_CANONICAL_HOST"];
      const effectiveCanonicalHost =
        canonicalHost || (typeof rawCanonical === "string" ? rawCanonical.trim() : "");
      const effectiveCanonicalHosts = Array.isArray(canonicalHosts) && canonicalHosts.length
        ? canonicalHosts
        : envCanonicalHosts;

      if (effectiveCanonicalHosts.length || effectiveCanonicalHost) {
        const redirect = handleCanonicalRedirect(request, {
          ...(effectiveCanonicalHosts.length
            ? { canonicalHosts: effectiveCanonicalHosts }
            : { canonicalHost: effectiveCanonicalHost }),
          status: 301,
        });
        if (redirect) {
          if (url.protocol === "https:" && hsts !== DEFAULT_HSTS) {
            const headers = new Headers(redirect.headers);
            headers.set("Strict-Transport-Security", hsts);
            return new Response(null, { status: redirect.status, headers });
          }
          return redirect;
        }
      }

      const robots = handleWorkersDevRobots(request);
      if (robots) return robots;

      const early = await beforeRequest?.({ request, env, context, url });
      if (early) {
        const headers = new Headers(early.headers);
        applySecurityHeaders(headers, {
          url,
          csp: headers.get("Content-Security-Policy") ?? contentSecurityPolicy,
          permissionsPolicy: headers.get("Permissions-Policy") ?? permissionsPolicy,
          referrerPolicy: headers.get("Referrer-Policy") ?? referrerPolicy,
          hsts,
        });
        return new Response(early.body, {
          status: early.status,
          statusText: early.statusText,
          headers,
        });
      }

      const response = await env.ASSETS.fetch(request);
      const headers = new Headers(response.headers);
      applySecurityHeaders(headers, {
        url,
        csp: contentSecurityPolicy,
        permissionsPolicy,
        referrerPolicy,
        hsts,
      });
      if (response.status === 301 || response.status === 308) {
        if (!headers.get("Cache-Control")) {
          headers.set("Cache-Control", "public, max-age=3600");
        }
      } else if (response.status === 302 || response.status === 303 || response.status === 307) {
        if (!headers.get("Cache-Control")) {
          headers.set("Cache-Control", "no-store");
        }
      } else if (response.ok || response.status === 304) {
        const existingCache = headers.get("Cache-Control") || "";
        if (!existingCache || existingCache.includes("max-age=0")) {
          headers.set("Cache-Control", assetCacheControl(url.pathname, immutablePath(url.pathname) ? assetCache : pageCache));
        }
      } else {
        headers.set("Cache-Control", "no-store");
      }

      return new Response(response.body, {
        status: response.status,
        statusText: response.statusText,
        headers,
      });
    },
  });
}
