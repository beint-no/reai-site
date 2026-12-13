/**
 * Zero-dependency, selector-free browser analytics transport for ReAI storefronts.
 *
 * Design principles:
 * - Zero hardcoded DOM selectors or CSS class names so sites never need to fork this module.
 * - Respects privacy signals (Global Privacy Control, Do Not Track) and suppresses localhost / *.workers.dev previews.
 * - Captures standard UTM parameters, referrerHost, and optional campaign_recipient UUID on page views.
 * - Batches events (max 25), flushes on idle/visibilitychange/pagehide/add_to_cart, and retries 5xx once with stable UUIDs.
 * - Never blocks checkout (`checkoutAnalytics()` caps flush wait at 200ms).
 */

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const DEFAULT_KINDS = new Set(["page_view", "product_view", "add_to_cart", "remove_from_cart", "checkout_view"]);
/** @type {ReadonlyArray<readonly [string, string, number]>} */
const UTM_PARAM_FIELDS = [
  ["utm_source", "utmSource", 100],
  ["utm_medium", "utmMedium", 100],
  ["utm_campaign", "utmCampaign", 150],
  ["utm_id", "utmId", 100],
  ["utm_content", "utmContent", 150],
  ["utm_term", "utmTerm", 150],
];
const SESSION_TTL_MS = 30 * 60 * 1000;

/**
 * Extract safe referrer hostname (ignoring same-origin referrers).
 * @param {string} referrer
 * @param {string} currentHostname
 */
function extractReferrerHost(referrer, currentHostname) {
  if (!referrer) return undefined;
  try {
    const parsed = new URL(referrer);
    const refHost = parsed.hostname.toLowerCase();
    const curHost = currentHostname.toLowerCase();
    if (!refHost || refHost.replace(/^www\./, "") === curHost.replace(/^www\./, "")) return undefined;
    return refHost.slice(0, 253);
  } catch {
    return undefined;
  }
}

/**
 * Create a storefront analytics tracker instance.
 *
 * @param {{
 *   endpoint?: string,
 *   storageKey?: string,
 *   allowedKinds?: Iterable<string>,
 *   emailVisitTracking?: boolean,
 *   flushDelayMs?: number,
 *   checkoutFlushCapMs?: number,
 *   respectPreviewHosts?: boolean,
 *   fetch?: typeof fetch,
 *   getLocation?: () => { href: string, hostname: string, pathname: string },
 *   getNavigator?: () => { globalPrivacyControl?: boolean, doNotTrack?: string | null, onLine?: boolean },
 *   getDocument?: () => { readyState?: string, visibilityState?: string, referrer?: string },
 *   getStorage?: () => { getItem(k: string): string | null, setItem(k: string, v: string): void } | null,
 * }} [options]
 */
export function createStorefrontAnalytics(options = {}) {
  const endpoint = options.endpoint ?? "/reai/analytics/events";
  const storageKey = options.storageKey ?? "reai-analytics-session";
  const allowedKinds = options.allowedKinds ? new Set(options.allowedKinds) : DEFAULT_KINDS;
  const emailVisitTracking = options.emailVisitTracking ?? true;
  const flushDelayMs = options.flushDelayMs ?? 5000;
  const checkoutFlushCapMs = options.checkoutFlushCapMs ?? 200;
  const respectPreviewHosts = options.respectPreviewHosts ?? true;
  const fetchImpl = options.fetch ?? ((/** @type {any} */ input, /** @type {any} */ init) => globalThis.fetch(input, init));
  const getLoc = options.getLocation ?? (() => globalThis.location);
  const getNav = options.getNavigator ?? (() => /** @type {any} */ (/** @type {any} */ (globalThis).navigator ?? {}));
  const getDoc = options.getDocument ?? (() => /** @type {any} */ (globalThis.document ?? {}));
  const getStore = options.getStorage ?? (() => {
    try {
      return globalThis.sessionStorage ?? null;
    } catch {
      return null;
    }
  });

  /** @type {string | undefined} */
  let session;
  /** @type {ReturnType<typeof setTimeout> | undefined} */
  let timer;
  /** @type {Promise<boolean> | undefined} */
  let inFlight;
  /** @type {Array<{ event: Record<string, unknown>, attempts: number }>} */
  const queue = [];

  function isEnabled() {
    const loc = getLoc();
    const nav = getNav();
    const host = (loc?.hostname || "").toLowerCase();
    if (respectPreviewHosts) {
      if (host === "localhost" || host === "127.0.0.1" || host === "[::1]" || host.endsWith(".workers.dev")) {
        return false;
      }
    }
    if (nav?.globalPrivacyControl === true || nav?.doNotTrack === "1") {
      return false;
    }
    return true;
  }

  function getSessionId() {
    const now = Date.now();
    if (session) {
      try {
        getStore()?.setItem(storageKey, JSON.stringify({ id: session, at: now }));
      } catch {
        // Storage is optional; tracking must never interrupt shopping.
      }
      return session;
    }
    session = crypto.randomUUID();
    try {
      const store = getStore();
      if (store) {
        const saved = JSON.parse(store.getItem(storageKey) || "null");
        if (saved && UUID_RE.test(saved.id) && now - saved.at < SESSION_TTL_MS && saved.at <= now) {
          session = saved.id;
        }
        store.setItem(storageKey, JSON.stringify({ id: session, at: now }));
      }
    } catch {
      // Storage is optional; tracking must never interrupt shopping.
    }
    return session;
  }

  /** @param {number} [delay] */
  function schedule(delay = flushDelayMs) {
    const doc = getDoc();
    const nav = getNav();
    if (timer || inFlight || !queue.length) return;
    if (doc?.readyState && doc.readyState !== "complete") return;
    if (doc?.visibilityState === "hidden") return;
    if (nav?.onLine === false) return;
    timer = setTimeout(() => {
      timer = undefined;
      const ric = /** @type {any} */ (globalThis).requestIdleCallback;
      if (typeof ric === "function") {
        ric(() => {
          void flush();
        }, { timeout: 2000 });
      } else {
        void flush();
      }
    }, delay);
  }

  /** @returns {Promise<boolean>} */
  function flush() {
    if (timer !== undefined) clearTimeout(timer);
    timer = undefined;
    if (!isEnabled()) {
      queue.length = 0;
      return Promise.resolve(false);
    }
    if (inFlight) return inFlight;
    if (!queue.length) return Promise.resolve(true);
    if (getNav()?.onLine === false) return Promise.resolve(false);

    const batch = queue.splice(0, 25);
    for (const item of batch) item.attempts++;

    inFlight = (async () => {
      let retry = false;
      try {
        const response = await fetchImpl(
          endpoint,
          /** @type {any} */ ({
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              events: batch.map((item) => item.event),
              emailVisitTracking,
            }),
            keepalive: true,
          }),
        );
        retry = response.status >= 500;
        return response.ok;
      } catch {
        retry = true;
        return false;
      } finally {
        inFlight = undefined;
        if (retry && isEnabled()) {
          queue.unshift(...batch.filter((item) => item.attempts < 2));
        }
        queue.splice(25);
        schedule(retry ? 15_000 : flushDelayMs);
      }
    })();
    return inFlight;
  }

  /**
   * Queue a validated storefront analytics event.
   * @param {string} kind
   * @param {{ productId?: string, variantId?: string, quantity?: number, metadata?: Record<string, string | number | boolean> }} [details]
   * @returns {string | undefined}
   */
  function track(kind, details = {}) {
    try {
      if (!isEnabled() || !allowedKinds.has(kind)) return undefined;
      const loc = getLoc();
      /** @type {Record<string, unknown>} */
      const event = {
        id: crypto.randomUUID(),
        sessionId: getSessionId(),
        kind,
        path: loc?.pathname || "/",
      };
      if (kind === "page_view" && loc?.href) {
        const parsed = new URL(loc.href);
        const recipient = parsed.searchParams.get("campaign_recipient");
        if (recipient && UUID_RE.test(recipient)) {
          event["campaignRecipient"] = recipient;
        }
        for (const [param, field, maxLen] of UTM_PARAM_FIELDS) {
          const val = parsed.searchParams.get(param);
          if (val) event[field] = val.trim().slice(0, maxLen);
        }
        const refHost = extractReferrerHost(getDoc()?.referrer || "", loc.hostname || "");
        if (refHost) event["referrerHost"] = refHost;
      }
      if (details.productId && UUID_RE.test(details.productId)) event["productId"] = details.productId;
      if (details.variantId && UUID_RE.test(details.variantId)) event["variantId"] = details.variantId;
      if (typeof details.quantity === "number" && Number.isFinite(details.quantity)) {
        event["quantity"] = Math.min(100, Math.max(1, Math.trunc(details.quantity)));
      }
      if (details.metadata && typeof details.metadata === "object") {
        event["metadata"] = details.metadata;
      }
      queue.push({ event, attempts: 0 });
      queue.splice(25);
      if (kind === "add_to_cart") void flush();
      else schedule();
      return /** @type {string} */ (event["id"]);
    } catch {
      return undefined;
    }
  }

  /**
   * Flush queued events with a strict 200ms cap before redirecting to hosted checkout.
   * @returns {Promise<{ analyticsSessionId?: string }>}
   */
  async function checkoutAnalytics() {
    try {
      if (!isEnabled()) return {};
      const acknowledged = await Promise.race([
        flush().then((ok) => (ok && queue.length ? flush() : ok)),
        new Promise((resolve) => setTimeout(() => resolve(false), checkoutFlushCapMs)),
      ]);
      const sessionId = acknowledged && !queue.length && isEnabled() ? getSessionId() : undefined;
      return sessionId ? { analyticsSessionId: sessionId } : {};
    } catch {
      return {};
    }
  }

  /**
   * Attach standard browser lifecycle listeners (`load`, `online`, `visibilitychange`, `pagehide`)
   * and optionally record the initial `page_view`. Returns a cleanup function.
   * @param {{ autoPageView?: boolean }} [initOptions]
   */
  function attachLifecycle(initOptions = {}) {
    if (initOptions.autoPageView ?? true) {
      track("page_view");
    }
    const win = /** @type {any} */ (globalThis.window);
    const doc = /** @type {any} */ (globalThis.document);
    const onLoad = () => schedule();
    const onOnline = () => schedule();
    const onVisibility = () => {
      if (doc?.visibilityState === "hidden") void flush();
      else schedule();
    };
    const onPageHide = () => {
      void flush();
    };
    win?.addEventListener?.("load", onLoad, { once: true });
    win?.addEventListener?.("online", onOnline);
    doc?.addEventListener?.("visibilitychange", onVisibility);
    win?.addEventListener?.("pagehide", onPageHide);
    return () => {
      if (timer !== undefined) clearTimeout(timer);
      win?.removeEventListener?.("load", onLoad);
      win?.removeEventListener?.("online", onOnline);
      doc?.removeEventListener?.("visibilitychange", onVisibility);
      win?.removeEventListener?.("pagehide", onPageHide);
    };
  }

  return { track, flush, checkoutAnalytics, attachLifecycle, isEnabled };
}
