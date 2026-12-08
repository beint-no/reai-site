import {
  DEFAULT_STATIC_CSP,
  createReaiClients,
  createStaticSiteWorker,
  isSameOriginRequest,
  jsonResponse,
  readBoundedJson,
  unwrapSiteDelivery,
} from "../../../reai/sdk/index.mjs";

const CANONICAL_HOST = "";

export default createStaticSiteWorker({
  ...(CANONICAL_HOST ? { canonicalHost: CANONICAL_HOST } : {}),
  contentSecurityPolicy: DEFAULT_STATIC_CSP,
  async beforeRequest({ request, env, url }) {
    if (url.pathname === "/api/newsletter" && request.method === "POST") {
      if (!isSameOriginRequest(request, url)) {
        return jsonResponse({ error: "Invalid origin" }, { url, status: 403, cacheControl: "no-store" });
      }
      const { site } = createReaiClients(env);
      if (!site) {
        return jsonResponse({ error: "Newsletter is not configured" }, { url, status: 503, cacheControl: "no-store" });
      }
      const body = await readBoundedJson(request, 4096);
      const email = typeof body?.email === "string" ? body.email.trim() : "";
      if (!email) {
        return jsonResponse({ error: "Email is required" }, { url, status: 400, cacheControl: "no-store" });
      }
      await unwrapSiteDelivery(
        site.subscribeNewsletter({
          email,
          ...(typeof body?.name === "string" && body.name.trim() ? { name: body.name.trim() } : {}),
          ...(typeof body?.locale === "string" && body.locale.trim() ? { locale: body.locale.trim() } : {}),
          consent: true,
        }),
      );
      return jsonResponse({ accepted: true }, { url, status: 200, cacheControl: "no-store" });
    }
    return null;
  },
});
