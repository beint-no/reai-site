// @ts-check
/** @typedef {{ REAI_SITE_CREDENTIAL?: string, REAI_API_BASE_URL?: string, DEMO_MARKET?: string, DEMO_CHECKOUT_ENABLED?: string, CHECKOUT_ENABLED?: string, DEMO_PAYMENT_MODE?: string, DEMO_MERCHANT_NAME?: string, DEMO_MERCHANT_ORG_NUMBER?: string, DEMO_PREVIEW?: string, TURNSTILE_SECRET_KEY?: string, NEWSLETTER_RATE_LIMIT?: { limit(options: { key: string }): Promise<{ success: boolean }> }, ASSETS: Fetcher }} DemoEnv */
import { ReaiSiteClient } from "../../reai/client/index.mjs";
import { storeContent as starterContent } from "../../templates/storefront/src/store-content.js";
import starter from "../../templates/storefront/src/worker.js";
import { humanCheckFailed } from "../../templates/storefront/src/turnstile.js";
import { TURNSTILE_SITE_KEY } from "./showcase.mjs";
import {
  HANDLE,
  learningRoutes,
  renderHome,
  renderDesign,
  renderDesigns,
  renderScenario,
  renderShop,
  renderProduct,
  renderCart,
  renderEditorial,
  renderError,
} from "./storefront.mjs";
import {
  renderFashion,
  renderEssential,
  renderCollections,
  renderLaunch,
  renderLookbook,
  renderTrade,
} from "./design-storefronts.mjs";
import { uxRoutes } from "../content/ux.mjs";
import { renderUxBody, designLearning, uxTitle } from "./ux.mjs";
import { documentHtml } from "./storefront.mjs";
import { renderMerchantCheckout } from "./merchant-checkout.mjs";
import { renderFulfillmentScenario } from "./fulfillment-scenario.mjs";
import { educationalPaths, normalizedPath, pageMetadata, applyPageMetadata, educationalSitemap, publicOrigin } from "./seo.mjs";
const UUID =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
const CHECKOUT_ID = /^[0-9a-f]{32}$/i;
const CACHE_FRESH_MS = 60_000;
const CACHE_SWR_MS = 300_000;
const CACHE_RETENTION_S = 86_400;
const CACHE_RETENTION_MS = 86_400_000;
const headers = {
  "X-Content-Type-Options": "nosniff",
  "Referrer-Policy": "strict-origin-when-cross-origin",
  "X-Robots-Tag": "noindex, follow",
  "Permissions-Policy": "camera=(), microphone=(), geolocation=()",
  "Content-Security-Policy":
    "default-src 'self'; script-src 'self' https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; style-src 'self'; img-src 'self' https://app.reai.no https://app-test.reai.no data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'",
};
function response(body, status = 200, json = false) {
  return new Response(json ? JSON.stringify(body) : body, {
    status,
    headers: {
      ...headers,
      "Content-Type": json
        ? "application/json; charset=utf-8"
        : "text/html; charset=utf-8",
      "Cache-Control": "no-store",
    },
  });
}
/** @param {Response} res @param {URL} url */
function finalizeResponse(res, url) {
  const next = new Response(res.body, res);
  if (url.protocol === "https:") {
    next.headers.set("Strict-Transport-Security", "max-age=31536000");
  } else {
    next.headers.delete("Strict-Transport-Security");
  }
  if (url.hostname.endsWith(".workers.dev")) {
    next.headers.set("X-Robots-Tag", "noindex, nofollow");
  }
  return next;
}
function demoCache() {
  return typeof caches !== "undefined" && caches?.default
    ? caches.default
    : null;
}
/** @param {string} cacheKey */
async function readDemoCache(cacheKey) {
  const store = demoCache();
  if (!store) return null;
  try {
    const cached = await store.match(new Request(cacheKey));
    if (!cached) return null;
    return {
      data: await cached.json(),
      etag: cached.headers.get("ETag"),
      cachedAt: Number(cached.headers.get("X-ReAI-Cached-At")) || 0,
    };
  } catch (error) {
    console.error("Demo cache read failed", error);
    return null;
  }
}
/** @param {string} cacheKey @param {any} value @param {string | null} [etag] */
async function writeDemoCache(cacheKey, value, etag = null) {
  const store = demoCache();
  if (!store) return;
  try {
    await store.put(
      new Request(cacheKey),
      new Response(JSON.stringify(value), {
        headers: {
          "Content-Type": "application/json; charset=utf-8",
          "Cache-Control": `public, max-age=${CACHE_RETENTION_S}`,
          "X-ReAI-Cached-At": String(Date.now()),
          ...(etag ? { ETag: etag } : {}),
        },
      }),
    );
  } catch (error) {
    console.error("Demo cache write failed", error);
  }
}
/** @param {string} origin @param {string} apiUrl @param {string | undefined} credential */
async function demoCachePrefix(origin, apiUrl, credential) {
  const scope = new TextEncoder().encode(JSON.stringify([origin, apiUrl, credential || ""]));
  const digest = await crypto.subtle.digest("SHA-256", scope);
  const hex = Array.from(new Uint8Array(digest), (byte) =>
    byte.toString(16).padStart(2, "0"),
  ).join("");
  return `https://reai-site-cache.invalid/demo/${hex}`;
}
/** @param {ReaiSiteClient} client @param {string} cachePrefix @param {ExecutionContext} ctx */
async function getCachedSite(client, cachePrefix, ctx) {
  const cacheKey = `${cachePrefix}/site`;
  const cached = await readDemoCache(cacheKey);
  const refresh = async () => {
    const site = await data(client.site());
    await writeDemoCache(cacheKey, site);
    return site;
  };
  if (cached) {
    const age = Date.now() - cached.cachedAt;
    if (age <= CACHE_FRESH_MS) return cached.data;
    if (age <= CACHE_FRESH_MS + CACHE_SWR_MS && ctx?.waitUntil) {
      ctx.waitUntil(refresh().catch(console.error));
      return cached.data;
    }
    try {
      return await refresh();
    } catch (error) {
      if (age <= CACHE_RETENTION_MS) {
        console.error("Demo site refresh failed, serving stale cache", error);
        return cached.data;
      }
      throw error;
    }
  }
  return refresh();
}
/** @param {ReaiSiteClient} client @param {string} cachePrefix @param {{ market: string, locale: string }} delivery @param {ExecutionContext} ctx */
async function getCachedStorefront(client, cachePrefix, delivery, ctx) {
  const cacheKey = `${cachePrefix}/storefront/${encodeURIComponent(delivery.market)}/${encodeURIComponent(delivery.locale)}`;
  const cached = await readDemoCache(cacheKey);
  const refresh = async () => {
    const result = await client.storefront(delivery, cached?.etag || null);
    const r = result.response;
    if (r.status === 304 && cached) {
      await writeDemoCache(cacheKey, cached.data, cached.etag);
      return cached.data;
    }
    if (!r.ok) {
      throw Object.assign(new Error("Upstream unavailable"), {
        status: r.status === 404 ? 404 : 502,
      });
    }
    const payload = await r.json();
    await writeDemoCache(cacheKey, payload, r.headers.get("ETag"));
    return payload;
  };
  if (cached) {
    const age = Date.now() - cached.cachedAt;
    if (age <= CACHE_FRESH_MS) return cached.data;
    if (age <= CACHE_FRESH_MS + CACHE_SWR_MS && ctx?.waitUntil) {
      ctx.waitUntil(refresh().catch(console.error));
      return cached.data;
    }
    try {
      return await refresh();
    } catch (error) {
      if (age <= CACHE_RETENTION_MS) {
        console.error("Demo storefront refresh failed, serving stale cache", error);
        return cached.data;
      }
      throw error;
    }
  }
  return refresh();
}
/** @template T @param {Promise<import("../../reai/client/index.mjs").SiteApiResponse<T>>} result @returns {Promise<T>} */
async function data(result) {
  const r = (await result).response;
  if (!r.ok)
    throw Object.assign(new Error("Upstream unavailable"), {
      status: r.status === 404 ? 404 : 502,
    });
  return r.json();
}
export default {
  /** @param {Request} request @param {DemoEnv} env @param {ExecutionContext} ctx */
  async fetch(request, env, ctx) {
    const url = new URL(request.url);
    if (url.protocol === "http:" && url.hostname === "nettbutikk.reai.no") {
      url.protocol = "https:";
      return Response.redirect(url.href, 308);
    }
    return finalizeResponse(await handleDemo(request, env, ctx, url), url);
  },
};

/** @param {Request} request @param {DemoEnv} env @param {ExecutionContext} ctx @param {URL} url */
async function handleDemo(request, env, ctx, url) {
    const educational = educationalPaths.includes(normalizedPath(url.pathname));
    const requestedLocale = url.searchParams.get("lang") || (url.pathname.startsWith("/designs/starter") ? url.searchParams.get("locale") : null);
    let locale =
      requestedLocale === "en"
        ? "en"
        : ["nb", "nb-NO"].includes(requestedLocale || "")
          ? "nb-NO"
          : !educational && request.headers.get("Cookie")?.includes("reai-demo-lang=en")
            ? "en"
            : "nb-NO";
    const paymentMode =
      ["test", "live"].includes(env.DEMO_PAYMENT_MODE || "") &&
      env.DEMO_CHECKOUT_ENABLED === "true" &&
      String(env.CHECKOUT_ENABLED || "").trim().toLowerCase() !== "false" &&
      (env.DEMO_PAYMENT_MODE !== "live" || !!env.DEMO_MERCHANT_NAME?.trim())
        ? env.DEMO_PAYMENT_MODE
        : "disabled";
    let context = {
      locale,
      preview: env.DEMO_PREVIEW === "true",
      paymentMode,
      configured: !!env.REAI_SITE_CREDENTIAL,
      merchantName: env.DEMO_MERCHANT_NAME?.trim(),
      merchantOrgNumber: env.DEMO_MERCHANT_ORG_NUMBER?.trim(),
      checkoutOrigin: new URL(env.REAI_API_BASE_URL || "https://app.reai.no")
        .origin,
    };
    if (url.pathname.startsWith("/assets/")) {
      const asset = await env.ASSETS.fetch(request);
      const secured = new Response(asset.body, asset);
      for (const [name, value] of Object.entries(headers))
        secured.headers.set(name, value);
      return secured;
    }
    const starterBase = "/designs/starter";
    if (
      url.pathname === starterBase ||
      url.pathname.startsWith(starterBase + "/")
    ) {
      const target = new URL(url);
      target.pathname = url.pathname.slice(starterBase.length) || "/";
      if (!target.searchParams.has("locale"))
        target.searchParams.set("locale", locale);
      const result = await starter.fetch(new Request(target, request), {
        REAI_API_BASE_URL: env.REAI_API_BASE_URL,
        REAI_SITE_CREDENTIAL: env.REAI_SITE_CREDENTIAL,
        TURNSTILE_SECRET_KEY: env.TURNSTILE_SECRET_KEY,
        NEWSLETTER_RATE_LIMIT: env.NEWSLETTER_RATE_LIMIT,
        STOREFRONT_BASE_PATH: starterBase,
        STOREFRONT_CONTENT: {
          ...starterContent,
          turnstileSiteKey: TURNSTILE_SITE_KEY,
          legalName: "Better Integration",
          organizationNumber: "935733944",
          contactEmail: "post+owner@reai.no",
        },
        STOREFRONT_CHECKOUT_ENABLED:
          paymentMode === "disabled" ? "false" : "true",
        STOREFRONT_SIGNUP_ENABLED: context.preview ? "false" : "true",
        ASSETS: {
          fetch: (assetRequest) => {
            const assetUrl = new URL(assetRequest.url);
            assetUrl.pathname = "/starter" + assetUrl.pathname;
            return env.ASSETS.fetch(new Request(assetUrl, assetRequest));
          },
        },
      }, ctx);
      if (result.headers.get("content-type")?.includes("text/html")) {
        const markup = (await result.text()).replace(
          /(<body[^>]*>)/,
          `$1<div class="demo-notice"><a href="/designs/">← Alle butikkdesign / All designs</a> · ${context.preview ? "Simulerte data. Checkout og påmelding er deaktivert." : "ReAI sin test-nettbutikk · Betaling i kassen fungerer · Mottaker: Better Integration"}</div>`,
        );
        const annotated = applyPageMetadata(markup
          .replace("</main>", designLearning("starter", context) + "</main>")
          .replace(
            "</head>",
            `<link rel="stylesheet" href="/assets/ux-notes.css"></head>`,
          ), url, context);
        return new Response(request.method === "HEAD" ? null : annotated, {
          status: result.status,
          headers: { ...headers, ...Object.fromEntries(result.headers), "X-Robots-Tag": "noindex, follow" },
        });
      }
      return result;
    }
    if (url.pathname === "/health")
      return response(
        {
          ok: true,
          configured: !!env.REAI_SITE_CREDENTIAL,
          checkoutEnabled: paymentMode !== "disabled",
        },
        200,
        true,
      );
    if (url.pathname === "/robots.txt") {
      const disallowAll = url.hostname.endsWith(".workers.dev");
      return new Response(
        request.method === "HEAD"
          ? null
          : disallowAll
            ? "User-agent: *\nDisallow: /\n"
            : `User-agent: *\nAllow: /\nSitemap: ${publicOrigin}/sitemap.xml\n`,
        {
          headers: {
            ...headers,
            "Content-Type": "text/plain; charset=utf-8",
            ...(disallowAll ? { "X-Robots-Tag": "noindex, nofollow" } : {}),
          },
        },
      );
    }
    if (url.pathname === "/sitemap.xml")
      return new Response(request.method === "HEAD" ? null : educationalSitemap(), { headers: { ...headers, "Content-Type": "application/xml; charset=utf-8" } });
    const path = normalizedPath(url.pathname);
    try {
      if (!["GET", "HEAD", "POST"].includes(request.method))
        return response({ error: "Method not allowed" }, 405, true);
      if (
        request.method === "POST" &&
        !["/reai/checkout/start", "/reai/checkout/merchant/start", "/reai/checkout/merchant/options", "/reai/checkout/merchant/prepare", "/reai/newsletter"].includes(path)
      )
        return response({ error: "Not found" }, 404, true);
      if (request.method !== "POST" && path === "/")
        return finish(renderHome({}, context), context);
      if (request.method !== "POST" && uxRoutes.includes(path))
        return finish(
          documentHtml(
            uxTitle(path, context),
            renderUxBody(path, { ...context, topic: url.searchParams.get("topic"), library: url.searchParams }),
            context,
          ),
          context,
        );
      if (request.method !== "POST" && path === "/designs")
        return finish(renderDesigns(context), context);
      if (
        request.method !== "POST" &&
        ["/scenarios/studio", "/scenarios/supply"].includes(path)
      )
        return finish(renderScenario(path.split("/")[2], context), context);
      if (request.method !== "POST" && path === "/scenarios/fulfillment")
        return finish(renderFulfillmentScenario(context), context);
      if (request.method !== "POST" && path === "/checkout/merchant") {
        const checkoutId = url.searchParams.get("checkout");
        if (!checkoutId || !CHECKOUT_ID.test(checkoutId)) return finish(renderMerchantCheckout(context), context);
        if (!env.REAI_SITE_CREDENTIAL) return response({ error: "Site integration not configured" }, 503, true);
        const merchantClient = new ReaiSiteClient({
          baseUrl: env.REAI_API_BASE_URL || "https://app.reai.no",
          token: env.REAI_SITE_CREDENTIAL,
          timeoutMs: 15_000,
        });
        const checkout = await data(merchantClient.checkoutDetails(checkoutId));
        return finish(renderMerchantCheckout(context, checkout), context);
      }
      if (
        request.method !== "POST" &&
        [
          "/features",
          "/about",
          "/privacy",
          "/api",
          "/checkout/return",
          "/cart",
          ...learningRoutes,
        ].includes(path)
      ) {
        const html =
          path === "/cart"
            ? renderCart(context)
            : renderEditorial(
                path === "/checkout/return" ? "return" : path.slice(1),
                context,
              );
        return finish(html, context);
      }
      if (
        request.method !== "POST" &&
        (path === "/designs/famme" || path.startsWith("/designs/famme/"))
      ) {
        const html = renderFashion(
          path === "/designs/famme" ? "" : path.slice(15),
          context,
        );
        return html
          ? finish(html, context)
          : response(renderError(404, context), 404);
      }
      if (request.method !== "POST" && path === "/designs/lookbook")
        return finish(renderLookbook(context), context);
      if (!env.REAI_SITE_CREDENTIAL) {
        return response(
          path.startsWith("/reai/")
            ? { error: "Site integration not configured" }
            : renderError(503, context),
          503,
          path.startsWith("/reai/"),
        );
      }
      const apiBaseUrl = env.REAI_API_BASE_URL || "https://app.reai.no";
      const client = new ReaiSiteClient({
        baseUrl: apiBaseUrl,
        token: env.REAI_SITE_CREDENTIAL,
        timeoutMs: 15_000,
      });
      if (path === "/reai/newsletter") {
        if (request.method !== "POST")
          return response({ error: "Method not allowed" }, 405, true);
        if (
          request.headers.get("Origin") !== url.origin ||
          !request.headers.get("Content-Type")?.startsWith("application/json")
        )
          return response({ error: "Same-origin JSON required" }, 403, true);
        if (env.NEWSLETTER_RATE_LIMIT) {
          const { success } = await env.NEWSLETTER_RATE_LIMIT.limit({
            key: `newsletter:${url.host}:${request.headers.get("CF-Connecting-IP") || "local"}`,
          });
          if (!success)
            return response({ error: "Please wait a moment before signing up again" }, 429, true);
        }
        let body;
        try {
          body = await readBoundedJson(request, 4096);
        } catch (e) {
          return response({ error: "Invalid signup" }, e.status || 400, true);
        }
        if (
          typeof body?.email !== "string" ||
          body.email.length > 254 ||
          !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(body.email) ||
          body.consent !== true
        )
          return response(
            { error: "Valid email and explicit consent required" },
            400,
            true,
          );
        if (body.website) return response({ accepted: true }, 200, true);
        if (env.DEMO_PREVIEW === "true")
          return response(
            { error: "Signup is unavailable in offline preview" },
            503,
            true,
          );
        if (await humanCheckFailed(request, env.TURNSTILE_SECRET_KEY, body.turnstileToken, "newsletter"))
          return response({ error: "Signup verification failed" }, 403, true);
        // Only a passed Turnstile check vouches for a person; otherwise ReAI asks the address to confirm by email.
        const result = await client.subscribeNewsletter({
          email: body.email.trim(),
          consent: true,
          ...(env.TURNSTILE_SECRET_KEY ? { humanVerified: true } : {}),
        });
        if (!result.response.ok)
          return response(
            { error: "Signup is temporarily unavailable" },
            result.response.status === 400 ? 400 : 503,
            true,
          );
        return response({ accepted: true }, 200, true);
      }
      const cachePrefix = await demoCachePrefix(
        url.origin,
        apiBaseUrl,
        env.REAI_SITE_CREDENTIAL,
      );
      const site = await getCachedSite(client, cachePrefix, ctx);
      const selected =
        site.markets?.find((m) => m.handle === env.DEMO_MARKET) ||
        site.markets?.find((m) => m.default) ||
        site.markets?.[0];
      if (!selected)
        throw Object.assign(new Error("Market not configured"), {
          status: 503,
        });
      const requestedLanguage = locale.startsWith("en") ? "en" : "nb";
      locale =
        selected.locales?.find((l) => l.startsWith(requestedLanguage)) ||
        selected.defaultLocale;
      context = { ...context, locale };
      const delivery = { market: selected.handle, locale };
      if (path === "/reai/checkout/start") {
        if (request.method !== "POST")
          return response({ error: "Method not allowed" }, 405, true);
        if (paymentMode === "disabled")
          return response({ error: "Checkout is not enabled" }, 403, true);
        if (
          request.headers.get("Origin") !== url.origin ||
          !request.headers.get("Content-Type")?.startsWith("application/json")
        )
          return response({ error: "Same-origin JSON required" }, 403, true);
        const reader = request.body?.getReader();
        let bytes = 0,
          chunks = [];
        if (!reader) return response({ error: "Invalid JSON" }, 400, true);
        while (true) {
          const chunk = await reader.read();
          if (chunk.done) break;
          bytes += chunk.value.byteLength;
          if (bytes > 16384) {
            await reader.cancel();
            return response({ error: "Cart too large" }, 413, true);
          }
          chunks.push(chunk.value);
        }
        const combined = new Uint8Array(bytes);
        let offset = 0;
        for (const chunk of chunks) {
          combined.set(chunk, offset);
          offset += chunk.byteLength;
        }
        const raw = new TextDecoder().decode(combined);
        let body;
        try {
          body = JSON.parse(raw);
        } catch {
          return response({ error: "Invalid JSON" }, 400, true);
        }
        if (
          !Array.isArray(body?.lines) ||
          body.lines.length < 1 ||
          body.lines.length > 30 ||
          body.lines.some(
            (l) =>
              !UUID.test(l?.variantId) ||
              !Number.isInteger(l.quantity) ||
              l.quantity < 1 ||
              l.quantity > 20,
          )
        )
          return response({ error: "Invalid cart" }, 400, true);
        const key = request.headers.get("Idempotency-Key");
        if (!key || !UUID.test(key))
          return response(
            { error: "Valid idempotency key required" },
            400,
            true,
          );
        const result = await client.createCheckoutSession(
          {
            lines: body.lines.map((l) => ({
              variantId: l.variantId,
              quantity: l.quantity,
            })),
            returnUrl: new URL("/checkout/return/", url).href,
          },
          delivery,
          key,
        );
        const upstream = result.response;
        if (!upstream.ok) {
          let detail = { error: "Checkout could not be started" };
          if (upstream.status === 409) detail = await upstream.json();
          return response(detail, upstream.status === 409 ? 409 : 502, true);
        }
        const checkout = await result.json();
        const destination = new URL(checkout.checkoutUrl);
        if (
          destination.protocol !== "https:" ||
          destination.origin !==
            new URL(env.REAI_API_BASE_URL || "https://app.reai.no").origin
        )
          throw new Error("Unexpected checkout destination");
        return response(checkout, 200, true);
      }
      if (path === "/reai/checkout/merchant/start") {
        if (request.method !== "POST" || paymentMode === "disabled") return response({ error: "Checkout is not enabled" }, 403, true);
        if (request.headers.get("Origin") !== url.origin || !request.headers.get("Content-Type")?.startsWith("application/json")) return response({ error: "Same-origin JSON required" }, 403, true);
        const body = await readBoundedJson(request, 16384);
        if (!Array.isArray(body?.lines) || body.lines.length < 1 || body.lines.length > 30 || body.lines.some((l) => !UUID.test(l?.variantId) || !Number.isInteger(l.quantity) || l.quantity < 1 || l.quantity > 20)) return response({ error: "Invalid cart" }, 400, true);
        const key = request.headers.get("Idempotency-Key");
        if (!key || !UUID.test(key)) return response({ error: "Valid idempotency key required" }, 400, true);
        const result = await client.createCheckoutSession({
          lines: body.lines.map((l) => ({ variantId: l.variantId, quantity: l.quantity })),
          returnUrl: new URL("/checkout/return/", url).href,
          merchantCheckoutUrl: new URL("/checkout/merchant/", url).href,
        }, delivery, key);
        const upstream = result.response;
        if (!upstream.ok) return response({ error: "Merchant checkout could not be started" }, upstream.status === 409 ? 409 : 502, true);
        return response(await result.json(), 200, true);
      }
      if (path === "/reai/checkout/merchant/options") {
        if (paymentMode === "disabled") return response({ error: "Checkout is not enabled" }, 403, true);
        if (request.method === "GET") {
          const checkoutId = url.searchParams.get("checkout");
          if (!checkoutId || !CHECKOUT_ID.test(checkoutId)) return response({ error: "Invalid checkout" }, 400, true);
          const result = client.checkoutDeliveryOptions(checkoutId, { customer: {}, includeOtherOptions: true });
          return response(await data(result), 200, true);
        }
        if (request.method !== "POST") return response({ error: "Method not allowed" }, 405, true);
        if (request.headers.get("Origin") !== url.origin || !request.headers.get("Content-Type")?.startsWith("application/json")) return response({ error: "Same-origin JSON required" }, 403, true);
        const body = await readBoundedJson(request, 8192);
        if (!CHECKOUT_ID.test(body?.checkout) || !Number.isInteger(body?.revision) || !body.customer || typeof body.customer !== "object") return response({ error: "Invalid checkout details" }, 400, true);
        const updated = await data(client.updateCheckout(body.checkout, { revision: body.revision, customer: body.customer }));
        const options = await data(client.checkoutDeliveryOptions(body.checkout, { customer: body.customer, includeOtherOptions: true }));
        return response({ ...options, revision: updated.revision }, 200, true);
      }
      if (path === "/reai/checkout/merchant/prepare") {
        if (request.method !== "POST" || paymentMode === "disabled") return response({ error: "Checkout is not enabled" }, 403, true);
        if (request.headers.get("Origin") !== url.origin || !request.headers.get("Content-Type")?.startsWith("application/json")) return response({ error: "Same-origin JSON required" }, 403, true);
        const body = await readBoundedJson(request, 4096);
        if (!CHECKOUT_ID.test(body?.checkout) || !Number.isInteger(body?.revision)) return response({ error: "Invalid checkout details" }, 400, true);
        const prepared = await data(client.prepareCheckoutPayment(body.checkout, { revision: body.revision }));
        return response({ paymentUrl: prepared.paymentUrl, revision: prepared.revision }, 200, true);
      }
      if (request.method === "POST")
        return response({ error: "Method not allowed" }, 405, true);
      if (path.startsWith("/reai/")) {
        const endpoint = path.slice(6),
          resource = url.searchParams.get("resource") || "";
        let result;
        if (endpoint === "site") return response(site, 200, true);
        if (endpoint === "storefront") result = client.storefront(delivery);
        else if (endpoint === "catalog") result = client.catalog(delivery);
        else if (endpoint === "products") result = client.products(delivery);
        else if (endpoint === "collections")
          result = client.collections(delivery);
        else if (
          ["product", "collection"].includes(endpoint) &&
          HANDLE.test(resource)
        )
          result =
            endpoint === "product"
              ? client.product(resource, delivery)
              : client.collection(resource, delivery);
        else if (endpoint === "availability" && UUID.test(resource))
          result = client.availability(resource, delivery);
        else if (endpoint === "availabilities") {
          const ids = resource.split(",");
          if (
            !ids.length ||
            ids.length > 100 ||
            ids.some((id) => !UUID.test(id))
          )
            return response(
              { error: "Supply up to 100 variant UUIDs" },
              400,
              true,
            );
          result = client.availabilities(ids, delivery);
        } else
          return response(
            { error: "Unknown route or invalid resource" },
            400,
            true,
          );
        return response(await data(result), 200, true);
      }
      const store = await getCachedStorefront(client, cachePrefix, delivery, ctx);
      if (
        ["/designs/studio", "/designs/atelier", "/designs/supply"].includes(
          path,
        )
      ) {
        const ids = store.products.flatMap((p) => p.variants.map((v) => v.id));
        const availability = ids.length
          ? await data(client.availabilities(ids.slice(0, 100), delivery))
          : { variants: [] };
        return finish(
          renderDesign(path.split("/")[2], store, availability, context),
          context,
        );
      }
      if (
        ["/designs/essential", "/designs/launch", "/designs/trade"].includes(
          path,
        )
      ) {
        const ids = store.products
          .filter((p) =>
            (path === "/designs/launch"
              ? ["reai-gavekort"]
              : ["test-betaling", "reai-gavekort", "heia-reai"]
            ).includes(p.handle),
          )
          .flatMap((p) => p.variants.map((v) => v.id));
        const availability = ids.length
          ? await data(client.availabilities(ids, delivery))
          : { variants: [] };
        const render =
          path === "/designs/launch"
            ? renderLaunch
            : path === "/designs/trade"
              ? renderTrade
              : renderEssential;
        return finish(render(store, availability, context), context);
      }
      if (
        path === "/designs/collections" ||
        path.startsWith("/designs/collections/")
      ) {
        if (path === "/designs/collections")
          return finish(renderCollections(store, context), context);
        const handle = path.slice(21);
        if (!HANDLE.test(handle))
          return response(renderError(404, context), 404);
        const collection = await data(client.collection(handle, delivery));
        const byId = new Map(store.products.map((p) => [p.id, p]));
        return finish(
          renderCollections(store, context, {
            ...collection,
            products: collection.products.flatMap((p) =>
              byId.has(p.id) ? [byId.get(p.id)] : [],
            ),
          }),
          context,
        );
      }
      if (path === "/shop") return finish(renderShop(store, context), context);
      if (path.startsWith("/collections/")) {
        const handle = path.slice(13);
        if (!HANDLE.test(handle))
          return response(renderError(404, context), 404);
        const collection = await data(client.collection(handle, delivery));
        const byId = new Map(store.products.map((p) => [p.id, p]));
        return finish(
          renderShop(store, context, {
            ...collection,
            products: collection.products.flatMap((p) => {
              const full = byId.get(p.id);
              return full ? [full] : [];
            }),
          }),
          context,
        );
      }
      if (path.startsWith("/products/")) {
        const handle = path.slice(10);
        if (!HANDLE.test(handle))
          return response(renderError(404, context), 404);
        const product = await data(client.product(handle, delivery));
        const available = await data(
          client.availabilities(
            product.variants.map((v) => v.id),
            delivery,
          ),
        );
        return finish(
          renderProduct(store, product, available, context),
          context,
        );
      }
      return response(renderError(404, context), 404);
    } catch (error) {
      const status = error.status || 502;
      return response(
        path.startsWith("/reai/")
          ? {
              error:
                status === 404
                  ? "Not found"
                  : "ReAI is temporarily unavailable",
            }
          : renderError(status, context),
        status,
        path.startsWith("/reai/"),
      );
    }
    function finish(html, context) {
      const result = response(request.method === "HEAD" ? null : applyPageMetadata(html, url, context));
      result.headers.set("X-Robots-Tag", pageMetadata(url, context).robots);
      result.headers.set("Content-Language", context.locale);
      if (url.searchParams.has("lang"))
        result.headers.set(
          "Set-Cookie",
          `reai-demo-lang=${context.locale.startsWith("en") ? "en" : "nb"}; Path=/; SameSite=Lax; Max-Age=31536000; ${url.protocol === "https:" ? "Secure; " : ""}HttpOnly`,
        );
      return result;
    }
}

async function readBoundedJson(request, limit) {
  const reader = request.body?.getReader();
  if (!reader) throw Object.assign(new Error("Empty body"), { status: 400 });
  const chunks = [];
  let length = 0;
  while (true) {
    const { done, value } = await reader.read();
    if (done) break;
    length += value.byteLength;
    if (length > limit) {
      await reader.cancel();
      throw Object.assign(new Error("Body too large"), { status: 413 });
    }
    chunks.push(value);
  }
  const bytes = new Uint8Array(length);
  let offset = 0;
  for (const chunk of chunks) {
    bytes.set(chunk, offset);
    offset += chunk.byteLength;
  }
  return JSON.parse(new TextDecoder().decode(bytes));
}
