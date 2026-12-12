import {
  DEFAULT_STATIC_CSP,
  createReaiClients,
  createStaticSiteWorker,
  isSameOriginRequest,
  jsonResponse,
  readBoundedJson,
  unwrapSiteDelivery,
  validateNewsletterPayload,
  verifyTurnstileToken,
} from "../../../reai/sdk/index.mjs";

const CANONICAL_HOST = "";

export default createStaticSiteWorker({
  ...(CANONICAL_HOST ? { canonicalHost: CANONICAL_HOST } : {}),
  contentSecurityPolicy: DEFAULT_STATIC_CSP,
  async beforeRequest({ request, env, url }) {
    if (url.pathname === "/api/newsletter" && request.method === "POST") {
      if (!isSameOriginRequest(request)) {
        return jsonResponse({ error: "Invalid origin" }, { url, status: 403, cacheControl: "no-store" });
      }
      if (env.NEWSLETTER_RATE_LIMIT?.limit) {
        const key = request.headers.get("CF-Connecting-IP") || "unknown";
        const { success } = await env.NEWSLETTER_RATE_LIMIT.limit({ key });
        if (!success) {
          return jsonResponse({ error: "Too many requests" }, { url, status: 429, cacheControl: "no-store" });
        }
      }
      const { site } = createReaiClients(env);
      if (!site) {
        return jsonResponse({ error: "Newsletter is not configured" }, { url, status: 503, cacheControl: "no-store" });
      }
      const body = await readBoundedJson(request, 4096);
      const payload = validateNewsletterPayload(body);
      if (!payload) {
        return jsonResponse(
          { error: "Valid email and explicit consent required" },
          { url, status: 400, cacheControl: "no-store" },
        );
      }
      if (env.TURNSTILE_SECRET_KEY) {
        const verified = await verifyTurnstileToken({
          token: body?.turnstileToken,
          secret: env.TURNSTILE_SECRET_KEY,
          remoteIp: request.headers.get("CF-Connecting-IP"),
          expectedHostname: url.hostname,
          expectedAction: "newsletter",
        });
        if (!verified.ok) {
          return jsonResponse({ error: "Signup verification failed" }, { url, status: 403, cacheControl: "no-store" });
        }
      }
      try {
        await unwrapSiteDelivery(
          site.subscribeNewsletter({
            ...payload,
            ...(env.TURNSTILE_SECRET_KEY ? { humanVerified: true } : {}),
          }),
        );
      } catch (error) {
        console.error("Newsletter subscription failed", error);
        return jsonResponse(
          { error: "Newsletter signup is temporarily unavailable" },
          { url, status: 503, cacheControl: "no-store" },
        );
      }
      return jsonResponse({ accepted: true }, { url, status: 200, cacheControl: "no-store" });
    }
    return null;
  },
});
