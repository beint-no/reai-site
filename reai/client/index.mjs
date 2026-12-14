// @ts-check

/** @typedef {import("./site-api.d.ts").components["schemas"]} SiteSchemas */
/** @typedef {import("./site-api.d.ts").paths} SiteApiPaths */
/** @typedef {{ market: string, locale: string }} DeliveryContext */
/** @typedef {{ baseUrl?: string, token: string, fetch?: typeof globalThis.fetch, timeoutMs?: number }} SiteApiClientOptions */

/** @typedef {{ cursor?: string | null, pageSize?: number }} CursorPage */

const DEFAULT_TIMEOUT_MS = 15_000;

/** @type {keyof SiteApiPaths} */
const SITE_PATH = "/site/v1/site";
/** @type {keyof SiteApiPaths} */
const STOREFRONT_PATH = "/site/v1/commerce/storefront";
/** @type {keyof SiteApiPaths} */
const CATALOG_PATH = "/site/v1/commerce/catalog";
/** @type {keyof SiteApiPaths} */
const PRODUCTS_PATH = "/site/v1/commerce/products";
/** @type {keyof SiteApiPaths} */
const PRODUCT_PATH = "/site/v1/commerce/products/{handle}";
/** @type {keyof SiteApiPaths} */
const COLLECTIONS_PATH = "/site/v1/commerce/collections";
/** @type {keyof SiteApiPaths} */
const COLLECTION_PATH = "/site/v1/commerce/collections/{handle}";
/** @type {keyof SiteApiPaths} */
const AVAILABILITIES_PATH = "/site/v1/commerce/availability";
/** @type {keyof SiteApiPaths} */
const AVAILABILITY_PATH = "/site/v1/commerce/availability/{variantId}";
/** @type {keyof SiteApiPaths} */
const CART_QUOTE_PATH = "/site/v1/commerce/cart-quote";
/** @type {keyof SiteApiPaths} */
const CHECKOUT_PATH = "/site/v1/commerce/checkout-sessions";
/** @type {keyof SiteApiPaths} */
const ANALYTICS_EVENTS_PATH = "/site/v1/analytics/events";

/** @type {keyof SiteApiPaths} */
const NEWSLETTER_PATH = "/site/v1/newsletter/subscriptions";
/** @type {keyof SiteApiPaths} */
const STOCK_SUBSCRIPTION_PATH = "/site/v1/commerce/stock-subscriptions";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_SESSIONS_PATH = "/site/v1/customer/sessions";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_LOGIN_LINKS_PATH = "/site/v1/customer/login-links";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_SESSION_LINK_PATH = "/site/v1/customer/sessions/link";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_SESSION_PATH = "/site/v1/customer/session";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_ORDERS_PATH = "/site/v1/customer/orders";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_GIFT_CARDS_PATH = "/site/v1/customer/gift-cards";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_GIFT_CARD_DELIVERIES_PATH = "/site/v1/customer/gift-card-deliveries";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_RETURNS_PATH = "/site/v1/customer/returns";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_RETURN_PATH = "/site/v1/customer/returns/{returnId}";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_RETURN_LABEL_PATH = "/site/v1/customer/returns/{returnId}/label";
/** @type {keyof SiteApiPaths} */
const CUSTOMER_RETURN_CUSTOMS_INVOICE_PATH = "/site/v1/customer/returns/{returnId}/customs-invoice";

/**
 * @param {string} template
 * @param {Record<string, string>} parameters
 */
function expandPath(template, parameters) {
  return Object.entries(parameters).reduce(
    (path, [name, value]) =>
      path.replace(`{${name}}`, encodeURIComponent(value)),
    template,
  );
}

/**
 * @template T
 */
export class SiteApiResponse {
  /**
   * @param {Response} response
   */
  constructor(response) {
    this.response = response;
  }

  /** @type {Response} */
  response;

  /** @returns {Promise<T>} */
  json() {
    return /** @type {Promise<T>} */ (this.response.json());
  }
}

export class ReaiSiteClient {
  /**
   * @param {SiteApiClientOptions} options
   */
  constructor(options) {
    if (!options.token) throw new TypeError("token is required");
    const rawBase = (options.baseUrl || "https://app.reai.no").replace(/\/$/, "");
    const parsedBase = new URL(rawBase);
    if (
      parsedBase.protocol !== "https:" &&
      parsedBase.hostname !== "localhost" &&
      parsedBase.hostname !== "127.0.0.1"
    ) {
      throw new TypeError(`ReAI Site API baseUrl must use https:// (got ${parsedBase.origin})`);
    }
    this.#baseUrl = rawBase;
    this.#token = String(options.token).trim();
    if (!this.#token) throw new TypeError("token is required");
    const fetchImpl = options.fetch || globalThis.fetch.bind(globalThis);
    this.#fetch = (input, init) => fetchImpl(input, init);
    const timeoutMs = options.timeoutMs === undefined ? DEFAULT_TIMEOUT_MS : options.timeoutMs;
    if (timeoutMs !== 0 && (!Number.isFinite(timeoutMs) || timeoutMs < 0)) {
      throw new RangeError("timeoutMs must be a non-negative finite number");
    }
    this.#timeoutMs = timeoutMs;
  }

  /** @type {string} */
  #baseUrl;
  /** @type {string} */
  #token;
  /** @type {typeof globalThis.fetch} */
  #fetch;
  /** @type {number} */
  #timeoutMs;

  /**
   * @param {string} pathname
   * @param {object | undefined} [query]
   * @param {RequestInit} [init]
   */
  async #request(pathname, query, init = {}) {
    const url = new URL(pathname, this.#baseUrl);
    for (const [name, rawValue] of Object.entries(query || {})) {
      if (rawValue == null) continue;
      const values = Array.isArray(rawValue) ? rawValue : [rawValue];
      for (const value of values) url.searchParams.append(name, String(value));
    }
    const headers = new Headers(init.headers);
    if (!headers.has("Accept")) headers.set("Accept", "application/json");
    headers.set("Authorization", `Bearer ${this.#token}`);
    const signal =
      init.signal ??
      (this.#timeoutMs > 0 && typeof AbortSignal !== "undefined" && typeof AbortSignal.timeout === "function"
        ? AbortSignal.timeout(this.#timeoutMs)
        : undefined);
    return this.#fetch(
      url.href,
      signal
        ? { redirect: "manual", ...init, headers, signal }
        : { redirect: "manual", ...init, headers },
    );
  }

  /**
   * Get the authenticated site
   * GET /site/v1/site
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteDeliveryRes"]>>}
   */
  async site() {
    return new SiteApiResponse(await this.#request(SITE_PATH));
  }

  /**
   * Get the complete published storefront snapshot
   * GET /site/v1/commerce/storefront
   * On 304, use the cached representation instead of calling json().
   * @param {DeliveryContext} context
   * @param {string | null} [ifNoneMatch]
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteStorefrontRes"]>>}
   */
  async storefront(context, ifNoneMatch = null) {
    /** @type {SiteApiPaths["/site/v1/commerce/storefront"]["get"]["parameters"]["query"]} */
    const query = context;
    /** @type {NonNullable<SiteApiPaths["/site/v1/commerce/storefront"]["get"]["parameters"]["header"]>} */
    const operationHeaders = ifNoneMatch
      ? { "If-None-Match": ifNoneMatch }
      : {};
    const headers = new Headers();
    if (operationHeaders["If-None-Match"])
      headers.set("If-None-Match", operationHeaders["If-None-Match"]);
    return new SiteApiResponse(
      await this.#request(STOREFRONT_PATH, query, { headers }),
    );
  }

  /**
   * Get the published catalog
   * GET /site/v1/commerce/catalog
   * On 304, use the cached representation instead of calling json().
   * @param {DeliveryContext} context
   * @param {string | null} [ifNoneMatch]
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCatalogRes"]>>}
   */
  async catalog(context, ifNoneMatch = null) {
    /** @type {SiteApiPaths["/site/v1/commerce/catalog"]["get"]["parameters"]["query"]} */
    const query = context;
    /** @type {NonNullable<SiteApiPaths["/site/v1/commerce/catalog"]["get"]["parameters"]["header"]>} */
    const operationHeaders = ifNoneMatch
      ? { "If-None-Match": ifNoneMatch }
      : {};
    const headers = new Headers();
    if (operationHeaders["If-None-Match"])
      headers.set("If-None-Match", operationHeaders["If-None-Match"]);
    return new SiteApiResponse(
      await this.#request(CATALOG_PATH, query, { headers }),
    );
  }

  /**
   * List published products
   * GET /site/v1/commerce/products
   * On 304, use the cached representation instead of calling json().
   * @param {DeliveryContext} context
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCatalogRes"]>>}
   */
  async products(context) {
    /** @type {SiteApiPaths["/site/v1/commerce/products"]["get"]["parameters"]["query"]} */
    const query = context;
    return new SiteApiResponse(await this.#request(PRODUCTS_PATH, query));
  }

  /**
   * Get a published product
   * GET /site/v1/commerce/products/{handle}
   * On 304, use the cached representation instead of calling json().
   * @param {string} handle
   * @param {DeliveryContext} context
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteDeliveryProductDetailRes"]>>}
   */
  async product(handle, context) {
    /** @type {SiteApiPaths["/site/v1/commerce/products/{handle}"]["get"]["parameters"]["path"]} */
    const path = { handle };
    /** @type {SiteApiPaths["/site/v1/commerce/products/{handle}"]["get"]["parameters"]["query"]} */
    const query = context;
    return new SiteApiResponse(
      await this.#request(expandPath(PRODUCT_PATH, path), query),
    );
  }

  /**
   * List published collections
   * GET /site/v1/commerce/collections
   * On 304, use the cached representation instead of calling json().
   * @param {DeliveryContext} context
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteDeliveryCollectionsRes"]>>}
   */
  async collections(context) {
    /** @type {SiteApiPaths["/site/v1/commerce/collections"]["get"]["parameters"]["query"]} */
    const query = context;
    return new SiteApiResponse(await this.#request(COLLECTIONS_PATH, query));
  }

  /**
   * Get a published collection with ordered published products
   * GET /site/v1/commerce/collections/{handle}
   * On 304, use the cached representation instead of calling json().
   * @param {string} handle
   * @param {DeliveryContext} context
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteDeliveryCollectionDetailRes"]>>}
   */
  async collection(handle, context) {
    /** @type {SiteApiPaths["/site/v1/commerce/collections/{handle}"]["get"]["parameters"]["path"]} */
    const path = { handle };
    /** @type {SiteApiPaths["/site/v1/commerce/collections/{handle}"]["get"]["parameters"]["query"]} */
    const query = context;
    return new SiteApiResponse(
      await this.#request(expandPath(COLLECTION_PATH, path), query),
    );
  }

  /**
   * Get coarse availability for up to 100 published variants
   * GET /site/v1/commerce/availability
   * @param {string[]} variantIds
   * @param {DeliveryContext} context
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteAvailabilitiesRes"]>>}
   */
  async availabilities(variantIds, context) {
    /** @type {SiteApiPaths["/site/v1/commerce/availability"]["get"]["parameters"]["query"]} */
    const query = { ...context, variantId: variantIds };
    return new SiteApiResponse(await this.#request(AVAILABILITIES_PATH, query));
  }

  /**
   * Get coarse availability for a published variant
   * GET /site/v1/commerce/availability/{variantId}
   * @param {string} variantId
   * @param {DeliveryContext} context
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteAvailabilityRes"]>>}
   */
  async availability(variantId, context) {
    /** @type {SiteApiPaths["/site/v1/commerce/availability/{variantId}"]["get"]["parameters"]["path"]} */
    const path = { variantId };
    /** @type {SiteApiPaths["/site/v1/commerce/availability/{variantId}"]["get"]["parameters"]["query"]} */
    const query = context;
    return new SiteApiResponse(
      await this.#request(expandPath(AVAILABILITY_PATH, path), query),
    );
  }

  /**
   * Resume a merchant checkout
   * GET /site/v1/commerce/checkout-sessions/{id}
   * Server-side Site credential and opaque checkout ID required. Contains personal data: never cache or log the response. Hosted checkouts are deliberately excluded.
   * @param {string} id
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutDetailsDto"]>>}
   */
  async checkoutDetails(id) {
    return new SiteApiResponse(
      await this.#request(expandPath("/site/v1/commerce/checkout-sessions/{id}", { id })),
    );
  }

  /**
   * Save merchant checkout details
   * PATCH /site/v1/commerce/checkout-sessions/{id}
   * Requires — Editable checkout and current revision.
   * Effects — Persists submitted checkout details and selections. Applying a gift card does not spend its balance.
   * Retry — Read the latest checkout before retrying. Reconcile changes before submitting a new revision.
   * CHECKOUT_CHANGED → Reload the checkout and review the new revision.
   * Uses optimistic revision locking. Set complete for final contact/address validation. Submit code to apply an explicitly entered discount or gift card; whitespace is ignored and a matching gift card takes precedence. Do not combine code with discountCode or giftCardCode. Omitted fields preserve applied codes. Empty discountCode or giftCardCode removes that specific code. Gift cards are prepaid tender, not a discount; applying a code does not spend its balance. Changing the address clears delivery selection. Locked payments cannot be edited.
   * @param {string} id
   * @param {SiteSchemas["SiteCheckoutUpdateReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutDetailsDto"]>>}
   */
  async updateCheckout(id, body) {
    return new SiteApiResponse(
      await this.#request(expandPath("/site/v1/commerce/checkout-sessions/{id}", { id }), undefined, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    );
  }

  /**
   * Find delivery options and pickup points
   * POST /site/v1/commerce/checkout-sessions/{id}/delivery-options
   * Requires — Checkout ID and delivery address.
   * Effects — Looks up delivery options without saving a selection.
   * Retry — Repeat for a changed address. Save the chosen option with PATCH.
   * Read-only discovery for the supplied address. Returns localized service names/descriptions, carrier identity/logo, pickup label, location type and optional distance in meters. Pass an optionToken to fetch only its pickup points; filter name/address/postalCode/city locally without further carrier calls. Persist selection with PATCH and the current revision.
   * @param {string} id
   * @param {SiteSchemas["SiteCheckoutOptionsReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutDeliveryOptionsDto"]>>}
   */
  async checkoutDeliveryOptions(id, body) {
    return new SiteApiResponse(
      await this.#request(expandPath("/site/v1/commerce/checkout-sessions/{id}/delivery-options", { id }), undefined, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    );
  }

  /**
   * Prepare payment for a merchant checkout
   * POST /site/v1/commerce/checkout-sessions/{id}/prepare-payment
   * Requires — Complete, editable merchant checkout and current revision.
   * Effects — Prepares payment without charging the shopper or reserving stock.
   * Retry — Read the checkout before retrying. Use the returned payment URL to continue.
   * Payment redirect → Check checkout status to confirm the result.
   * Validates complete details and prepares an unpayable provider session. Returns a ReAI paymentUrl; no provider credentials or sessionData are delivered to the merchant. ReAI reserves stock and finalizes payment on the payment page.
   * @param {string} id
   * @param {SiteSchemas["SiteCheckoutPrepareReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutDetailsDto"]>>}
   */
  async prepareCheckoutPayment(id, body) {
    return new SiteApiResponse(
      await this.#request(expandPath("/site/v1/commerce/checkout-sessions/{id}/prepare-payment", { id }), undefined, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    );
  }

  /**
   * Create an immutable checkout snapshot
   * POST /site/v1/commerce/checkout-sessions
   * Requires — Trusted server, writable Site credential and a unique Idempotency-Key per checkout.
   * Effects — Creates a checkout snapshot without reserving stock or charging the shopper.
   * Retry — Reuse the same key and unchanged request after a timeout. Use a new key for a changed cart.
   * 409 INSUFFICIENT_STOCK → Review stockIssues and adjust the cart before creating a new checkout.
   * Call this from a trusted backend or Worker with a Site credential and Idempotency-Key. The request supplies the frozen checkout lines and optional returnUrl and delivery countryCode within the selected market. Keep the Site credential server-side; never send it to the browser. Open the returned checkoutUrl in the shopper's browser to complete contact, shipping, and payment. Submit bundle variant IDs and bundle counts without expanding components. Stock validation combines shared components across the whole cart and returns 409 INSUFFICIENT_STOCK with stockIssues when it cannot fit. Creating a session does not reserve stock; the components are atomically reserved when payment starts.
   * @param {SiteSchemas["SiteCheckoutSessionReq"]} body
   * @param {DeliveryContext} context
   * @param {string} idempotencyKey
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutSessionRes"]>>}
   */
  async createCheckoutSession(body, context, idempotencyKey) {
    /** @type {SiteApiPaths["/site/v1/commerce/checkout-sessions"]["post"]["parameters"]["query"]} */
    const query = context;
    /** @type {SiteApiPaths["/site/v1/commerce/checkout-sessions"]["post"]["parameters"]["header"]} */
    const operationHeaders = { "Idempotency-Key": idempotencyKey };
    const headers = new Headers({
      ...operationHeaders,
      "Content-Type": "application/json",
    });
    if (context?.locale) headers.set("Accept-Language", context.locale);
    return new SiteApiResponse(
      await this.#request(CHECKOUT_PATH, query, {
        method: "POST",
        headers,
        body: JSON.stringify(body),
      }),
    );
  }
  /**
   * Subscribe to the Site owner's newsletter
   * POST /site/v1/newsletter/subscriptions
   * Requires — Explicit newsletter consent and signup-enabled lists.
   * Effects — Updates email marketing consent and list preferences.
   * Retry — Repeating the same submission is idempotent.
   * Accepts an email and optional name with explicit newsletter consent, plus optional email marketing list handles (lists and removeLists) to record or update topic preferences for lists with website signup enabled. Reuses the tenant's customer consent records without changing existing customer details. Repeated submissions are idempotent; omitting lists leaves existing memberships unchanged. Returns the same receipt for new and existing contacts; ensures enrollment in the configured welcome flow at most once per email and store, including existing subscribers. Explicit welcomeDiscount=true selects the separately enabled welcome_discount flow instead, at most once per email and store even for existing subscribers. An unavailable offer or disallowed list rejects the request without saving consent. Does not create a discount. Double opt-in by default: unless the site sets humanVerified after its own server-side bot check, and the address or the site shows no sign of signup abuse (the address joined another store recently, its inbox is being flooded, or signups surge far above the site's normal), ReAI emails the address a confirmation link and records nothing else (including list changes) until it is confirmed. At most one confirmation per address and week is sent across all sites. The receipt is the same either way.
   * @param {SiteSchemas["SiteNewsletterSubscriptionReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteNewsletterSubscriptionRes"]>>}
   */
  async subscribeNewsletter(body) {
    return new SiteApiResponse(
      await this.#request(NEWSLETTER_PATH, undefined, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    );
  }
  /**
   * Request one back-in-stock email for a published variant
   * POST /site/v1/commerce/stock-subscriptions
   * Requires — Consent for one alert, an unavailable published variant and a configured back-in-stock flow.
   * Effects — Registers one stock notification without granting newsletter consent.
   * Retry — Identical waiting requests are deduplicated. Reconfirm consent after expiry.
   * Requires explicit consent for one notification. Only currently unavailable published variants qualify. Does not grant newsletter consent. Repeated waiting requests are idempotent. Requests expire after 180 days. Requires the configured back-in-stock flow.
   * @param {SiteSchemas["SiteStockSubscriptionReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteStockSubscriptionRes"]>>}
   */
  async subscribeStock(body) {
    return new SiteApiResponse(
      await this.#request(STOCK_SUBSCRIPTION_PATH, undefined, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    );
  }

  /**
   * Quote a cart with current prices and stock
   * POST /site/v1/commerce/cart-quote
   * Requires — Published variants and quantities. Leave price calculation to ReAI.
   * Effects — Returns current prices and validates stock without creating a checkout or reserving inventory.
   * Retry — Repeat to refresh prices and availability.
   * Read-only. Uses checkout pricing and validates the complete requested stock demand. Discounts require an explicit checkout code; no promotion is selected automatically. Returns product totals before shipping. Creates no checkout, customer, order, payment, reservation or tracking event. Works with read-only preview credentials. Never accepts browser prices or discount amounts.
   * @param {SiteSchemas["SiteCartQuoteReq"]} body
   * @param {DeliveryContext} [context]
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCartQuoteDto"]>>}
   */
  async cartQuote(body, context) {
    /** @type {SiteApiPaths["/site/v1/commerce/cart-quote"]["post"]["parameters"]["query"]} */
    const query = context;
    return new SiteApiResponse(
      await this.#request(CART_QUOTE_PATH, query, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    );
  }

  /**
   * Record anonymous storefront events
   * POST /site/v1/analytics/events
   * Requires — Up to 25 anonymous events with stable UUIDs. Exclude personal data.
   * Effects — Records analytics. Live batches can attribute campaign visits and enable direct campaign links.
   * Retry — Resend the same event UUIDs to deduplicate within the Site.
   * Up to 25 events per batch, deduplicated by Site and event UUID. No email, address, click IDs, arbitrary properties or raw URL query strings. Server receipt time is authoritative. Browser events are untrusted funnel signals; checkout/order counts come from ReAI sessions. Never send personal data. Raw events retained 180 days. A page_view may include standard UTM parameters (utmSource, utmMedium, utmCampaign, utmId, utmContent, utmTerm) and an external referrerHost (domain only, no path/query) for aggregate traffic-source reporting, as well as campaignRecipient (the opaque UUID from an email link) to record the original recipient’s first landing visit within this tenant. emailVisitTracking=true advertises client support and automatically enables direct campaign links after a live batch. Preview/unknown origins do not record email clicks or enable this capability.
   * HTTP 204 has no response body. Check response.status without calling json().
   * @param {SiteSchemas["SiteAnalyticsBatchDto"]} body
   * @returns {Promise<SiteApiResponse<void>>}
   */
  async recordAnalyticsEvents(body) {
    return new SiteApiResponse(
      await this.#request(ANALYTICS_EVENTS_PATH, undefined, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    );
  }

  /**
   * Record anonymous storefront events
   * POST /site/v1/analytics/events
   * Requires — Up to 25 anonymous events with stable UUIDs. Exclude personal data.
   * Effects — Records analytics. Live batches can attribute campaign visits and enable direct campaign links.
   * Retry — Resend the same event UUIDs to deduplicate within the Site.
   * Up to 25 events per batch, deduplicated by Site and event UUID. No email, address, click IDs, arbitrary properties or raw URL query strings. Server receipt time is authoritative. Browser events are untrusted funnel signals; checkout/order counts come from ReAI sessions. Never send personal data. Raw events retained 180 days. A page_view may include standard UTM parameters (utmSource, utmMedium, utmCampaign, utmId, utmContent, utmTerm) and an external referrerHost (domain only, no path/query) for aggregate traffic-source reporting, as well as campaignRecipient (the opaque UUID from an email link) to record the original recipient’s first landing visit within this tenant. emailVisitTracking=true advertises client support and automatically enables direct campaign links after a live batch. Preview/unknown origins do not record email clicks or enable this capability.
   * HTTP 204 has no response body. Check response.status without calling json().
   * @param {SiteSchemas["SiteAnalyticsBatchDto"]} body
   * @returns {Promise<SiteApiResponse<void>>}
   */
  analyticsEvents(body) {
    return this.recordAnalyticsEvents(body);
  }

  /**
   * Quote a cart with current prices and stock
   * POST /site/v1/commerce/cart-quote
   * Requires — Published variants and quantities. Leave price calculation to ReAI.
   * Effects — Returns current prices and validates stock without creating a checkout or reserving inventory.
   * Retry — Repeat to refresh prices and availability.
   * Read-only. Uses checkout pricing and validates the complete requested stock demand. Discounts require an explicit checkout code; no promotion is selected automatically. Returns product totals before shipping. Creates no checkout, customer, order, payment, reservation or tracking event. Works with read-only preview credentials. Never accepts browser prices or discount amounts.
   * @param {SiteSchemas["SiteCartQuoteReq"]} body
   * @param {DeliveryContext} [context]
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCartQuoteDto"]>>}
   */
  quoteCart(body, context) {
    return this.cartQuote(body, context);
  }

  /**
   * Get checkout status
   * GET /site/v1/commerce/checkout-sessions/{id}/status
   * Works for hosted and merchant checkouts and contains no personal data. ReAI sends no webhooks, so poll this from the trusted backend, also when the shopper never returns to returnUrl. phase is details, payment, processing, complete, expired or failed. When complete, orderNumber is the ReAI order and payment is paid (charged, or covered by a gift card) or invoice (business purchase the store invoices later).
   * @param {string} id
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutStatusDto"]>>}
   */
  async checkoutSessionStatus(id) {
    return new SiteApiResponse(
      await this.#request(expandPath("/site/v1/commerce/checkout-sessions/{id}/status", { id })),
    );
  }

  /**
   * Read published product reviews
   * GET /site/v1/commerce/products/{handle}/reviews
   * Newest first. Total and averageRating cover all published ratings. An unrated product has a null average. Pass nextCursor for older reviews or previousCursor for newer ones as cursor with the same product and pageSize. Stop when absent.
   * @param {string} handle
   * @param {CursorPage} [page]
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteProductReviewPage"]>>}
   */
  async productReviews(handle, page = {}) {
    const path = `${expandPath(PRODUCT_PATH, { handle })}/reviews`;
    return new SiteApiResponse(
      await this.#request(path, { cursor: page.cursor, pageSize: page.pageSize }),
    );
  }

  /**
   * Submit a product review for moderation
   * POST /site/v1/commerce/products/{handle}/reviews
   * Requires — Live Site credential and an abuse-protected review form.
   * Effects — Stores an unverified review pending moderation.
   * Retry — Avoid automatic retries that could submit duplicate reviews.
   * Live credentials only. New reviews are pending and unverified. Protect shopper-facing forms against abuse.
   * HTTP 202 has no response body. Check response.status without calling json().
   * @param {string} handle
   * @param {SiteSchemas["SiteProductReviewSubmission"]} review
   * @returns {Promise<SiteApiResponse<void>>}
   */
  async submitReview(handle, review) {
    const path = `${expandPath(PRODUCT_PATH, { handle })}/reviews`;
    return new SiteApiResponse(
      await this.#request(path, undefined, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(review),
      }),
    );
  }

  /**
   * Change the delivery country
   * POST /site/v1/commerce/checkout-sessions/{id}/change-country
   * Requires — Current revision, supported destination and Idempotency-Key.
   * Effects — Updates the checkout. Crossing markets replaces the draft and resets shipping and discounts.
   * Retry — Keep the same key for the same change. Reload on revision conflict and use the returned checkout ID.
   * Uses configured countries and currency prices. For a different market, creates a fresh quote and retires the previous draft atomically. Idempotency-Key is required. Contact/address are retained; shipping and discounts must be selected again.
   * @param {string} id
   * @param {SiteSchemas["SiteCheckoutCountryReq"]} body
   * @param {string} idempotencyKey
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutDetailsDto"]>>}
   */
  async changeCheckoutCountry(id, body, idempotencyKey) {
    return new SiteApiResponse(
      await this.#request(expandPath("/site/v1/commerce/checkout-sessions/{id}/change-country", { id }), undefined, {
        method: "POST",
        headers: { "Content-Type": "application/json", "Idempotency-Key": idempotencyKey },
        body: JSON.stringify(body),
      }),
    );
  }

  /**
   * Suggest a Norwegian delivery address
   * GET /site/v1/commerce/checkout-sessions/{id}/address-suggestions
   * Optional autocomplete with a minimum of three characters. Returns streetAddress, postalCode and city. Country must belong to this checkout market; other supported countries return an empty list and use manual entry. Provider credentials remain server-side. Never cache or log address queries.
   * @param {string} id
   * @param {string} query
   * @param {string} countryCode
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCheckoutAddressDto"][]>>}
   */
  async checkoutAddressSuggestions(id, query, countryCode) {
    return new SiteApiResponse(
      await this.#request(expandPath("/site/v1/commerce/checkout-sessions/{id}/address-suggestions", { id }), {
        query,
        countryCode,
      }),
    );
  }

  /** @param {string} checkoutUrl @param {string} code */
  async applyHostedCheckoutDiscount(checkoutUrl, code) {
    const url = new URL(checkoutUrl);
    if (url.origin !== new URL(this.#baseUrl).origin || !/^\/checkout\/session\/[a-f0-9]{32}$/.test(url.pathname) || url.search || url.hash) {
      throw new TypeError("Invalid hosted checkout URL");
    }
    /** @type {RequestInit} */
    const requestInit = {
      method: "POST",
      redirect: "manual",
      headers: { "Content-Type": "application/x-www-form-urlencoded", Accept: "text/html" },
      body: new URLSearchParams({ code }).toString(),
    };
    if (this.#timeoutMs > 0) requestInit.signal = AbortSignal.timeout(this.#timeoutMs);
    return this.#fetch(`${url.href}/discount`, requestInit);
  }

  /**
   * Sign in a customer with email and order number
   * POST /site/v1/customer/sessions
   * Requires — Email matching the supplied order number.
   * Effects — Issues a customer session token for the storefront.
   * Retry — Another successful sign-in can issue another session. Keep the token in an HttpOnly cookie.
   * Verifies that the email matches an existing non-draft order with the supplied order number and creates a customer session token. Store the returned token in an HttpOnly cookie on the storefront Worker and forward it in X-Customer-Session.
   * @param {SiteSchemas["SiteCustomerSessionOrderReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerSessionRes"]>>}
   */
  async createCustomerSession(body) {
    return new SiteApiResponse(await this.#request(CUSTOMER_SESSIONS_PATH, undefined, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }));
  }

  /**
   * Email a one-time customer sign-in link
   * POST /site/v1/customer/login-links
   * Requires — Shopper requested sign-in. Use a return URL on the registered site.
   * Effects — May send a single-use sign-in link by email.
   * Retry — Avoid automatic resends. An accepted response does not confirm delivery or an existing account.
   * Fallback login when a customer does not have an order number handy. Always returns accepted=true without revealing whether the email exists. Appends ?token=... to returnUrl on the site's registered domain.
   * @param {SiteSchemas["SiteCustomerLoginLinkReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerLoginLinkRes"]>>}
   */
  async requestCustomerLoginLink(body) {
    return new SiteApiResponse(await this.#request(CUSTOMER_LOGIN_LINKS_PATH, undefined, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }));
  }

  /**
   * Exchange a one-time email sign-in link token for a customer session
   * POST /site/v1/customer/sessions/link
   * Requires — Unused, valid login token.
   * Effects — Consumes the link and issues a customer session token.
   * Retry — Do not replay a consumed link. Request a fresh link if the session was lost.
   * Atomically consumes a single-use login link token and returns a customer session token.
   * @param {SiteSchemas["SiteCustomerSessionLinkReq"]} body
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerSessionRes"]>>}
   */
  async createCustomerSessionFromLink(body) {
    return new SiteApiResponse(await this.#request(CUSTOMER_SESSION_LINK_PATH, undefined, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }));
  }

  /**
   * Get the signed-in customer profile
   * GET /site/v1/customer/session
   * @param {string} sessionToken
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerIdentityRes"]>>}
   */
  async customerSession(sessionToken) {
    return new SiteApiResponse(await this.#request(CUSTOMER_SESSION_PATH, undefined, {
      headers: { "X-Customer-Session": sessionToken },
    }));
  }

  /**
   * Sign out the current customer session
   * DELETE /site/v1/customer/session
   * Requires — Forward the current session in X-Customer-Session.
   * Effects — Revokes the supplied session. Clear the storefront cookie too.
   * Retry — Repeating logout for an inactive session is safe.
   * @param {string} sessionToken
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerLogoutRes"]>>}
   */
  async deleteCustomerSession(sessionToken) {
    return new SiteApiResponse(await this.#request(CUSTOMER_SESSION_PATH, undefined, {
      method: "DELETE",
      headers: { "X-Customer-Session": sessionToken },
    }));
  }

  /**
   * List the signed-in customer's orders
   * GET /site/v1/customer/orders
   * Returns the customer's non-draft orders with returnable quantities, published variant handles for exchanges, outbound tracking, and submitted returns with live lifecycle status, refund/store-credit outcomes, and replacement order tracking.
   * @param {string} sessionToken
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerOrdersRes"]>>}
   */
  async customerOrders(sessionToken) {
    return new SiteApiResponse(await this.#request(CUSTOMER_ORDERS_PATH, undefined, {
      headers: { "X-Customer-Session": sessionToken },
    }));
  }

  /**
   * List gift cards bought by the signed-in customer
   * GET /site/v1/customer/gift-cards
   * Requires a session created through a one-time email link. Send the verified session in X-Customer-Session. Lists cards issued from paid checkouts on this Site matching the verified buyer email, newest first. Codes can spend the balance. Keep responses private. Pass nextCursor unchanged as cursor with the same session and pageSize until absent.
   * @param {string} sessionToken
   * @param {CursorPage} [page]
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerGiftCardPageDto"]>>}
   */
  async customerGiftCards(sessionToken, page = {}) {
    return new SiteApiResponse(await this.#request(CUSTOMER_GIFT_CARDS_PATH, { cursor: page.cursor, pageSize: page.pageSize }, {
      headers: { "X-Customer-Session": sessionToken },
    }));
  }

  /**
   * Email a purchased gift card to a recipient
   * POST /site/v1/customer/gift-card-deliveries
   * Requires — Live credential and an email-link session for the buyer of an active card.
   * Effects — Queues a recipient email with the redeemable code. The buyer keeps access.
   * Retry — Repeat only with the same card and recipient. This does not queue another email.
   * Requires a session created through a one-time email link. Send the verified session in X-Customer-Session. Queues one email per active purchased card, with optional names and a personal message. Repeating the same code and recipient returns 202 without queuing again. The buyer retains access to the same redeemable code.
   * HTTP 202 has no response body. Check response.status without calling json().
   * @param {string} sessionToken
   * @param {SiteSchemas["SiteCustomerGiftCardDeliveryDto"]} body
   * @returns {Promise<SiteApiResponse<void>>}
   */
  async emailCustomerGiftCard(sessionToken, body) {
    return new SiteApiResponse(await this.#request(CUSTOMER_GIFT_CARD_DELIVERIES_PATH, undefined, {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Customer-Session": sessionToken },
      body: JSON.stringify(body),
    }));
  }

  /**
   * Submit a return, exchange, or mixed return/exchange request for an order
   * POST /site/v1/customer/returns
   * Requires — Signed-in owner, eligible order items and Idempotency-Key.
   * Effects — Creates a return request. Can book a carrier label and send confirmation emails.
   * Retry — Reuse the key and identical payload for the same request. Never rotate keys to retry an uncertain booking.
   * Idempotent by Idempotency-Key. Supports per-item resolutions (REFUND, EXCHANGE, STORE_CREDIT) in a single parcel, automatically books a carrier return label/QR code when configured in tenant shipping settings, and sends confirmation emails.
   * @param {string} sessionToken
   * @param {SiteSchemas["SiteCustomerReturnCreateReq"]} body
   * @param {string} idempotencyKey
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerReturnRes"]>>}
   */
  async createCustomerReturn(sessionToken, body, idempotencyKey) {
    return new SiteApiResponse(await this.#request(CUSTOMER_RETURNS_PATH, undefined, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Customer-Session": sessionToken,
        "Idempotency-Key": idempotencyKey,
      },
      body: JSON.stringify(body),
    }));
  }

  /**
   * Cancel an unused customer return request
   * DELETE /site/v1/customer/returns/{returnId}
   * Requires — Signed-in owner and a return still in REQUESTED status.
   * Effects — Cancels the request and releases the quantities for a corrected return.
   * Retry — Check order and return status before retrying or creating a replacement.
   * Cancels a return request while its status is still REQUESTED (before carrier scan or warehouse receipt), freeing the item quantities so the customer can submit a corrected request.
   * @param {string} sessionToken
   * @param {string} returnId
   * @returns {Promise<SiteApiResponse<SiteSchemas["SiteCustomerReturnRes"]>>}
   */
  async cancelCustomerReturn(sessionToken, returnId) {
    return new SiteApiResponse(await this.#request(
      expandPath(CUSTOMER_RETURN_PATH, { returnId }),
      undefined,
      {
        method: "DELETE",
        headers: { "X-Customer-Session": sessionToken },
      },
    ));
  }

  /**
   * Download the PDF return label or QR return sheet for a customer return
   * GET /site/v1/customer/returns/{returnId}/label
   * Streams the PDF return label or printable QR return sheet for a return belonging to the signed-in customer.
   * Read PDF bytes with response.arrayBuffer().
   * @param {string} sessionToken
   * @param {string} returnId
   * @param {string} [locale]
   * @returns {Promise<SiteApiResponse<never>>}
   */
  async customerReturnLabel(sessionToken, returnId, locale) {
    return new SiteApiResponse(await this.#request(
      expandPath(CUSTOMER_RETURN_LABEL_PATH, { returnId }),
      locale ? { locale } : undefined,
      {
        headers: {
          Accept: "application/pdf",
          "X-Customer-Session": sessionToken,
        },
      },
    ));
  }

  /**
   * Download the PDF return customs invoice for an international customer return
   * GET /site/v1/customer/returns/{returnId}/customs-invoice
   * Streams the PDF commercial/return customs invoice for an international return shipment belonging to the signed-in customer.
   * Read PDF bytes with response.arrayBuffer().
   * @param {string} sessionToken
   * @param {string} returnId
   * @returns {Promise<SiteApiResponse<never>>}
   */
  async customerReturnCustomsInvoice(sessionToken, returnId) {
    return new SiteApiResponse(await this.#request(
      expandPath(CUSTOMER_RETURN_CUSTOMS_INVOICE_PATH, { returnId }),
      undefined,
      {
        headers: {
          Accept: "application/pdf",
          "X-Customer-Session": sessionToken,
        },
      },
    ));
  }
}
