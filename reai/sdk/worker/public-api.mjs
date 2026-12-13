/**
 * Zero-dependency Cloudflare Workers & Node client for the ReAI Public API (`/api/*`).
 *
 * Use this for backend integrations running inside a site's Cloudflare Worker
 * (for example membership portals, customer accounts, subscriptions, bookings, or invoices),
 * keeping the ReAI API bearer token strictly server-side in Worker secrets.
 *
 * Security & correctness guarantees:
 * - Always sends `redirect: "manual"` so Bearer tokens are never forwarded across unexpected redirects.
 * - Enforces relative `/api/*` paths so callers cannot escape the configured ReAI API origin.
 * - Supports optional `X-Tenant-Id` header for multi-tenant tokens.
 * - Provides `paginate()` matching ReAI's `{ items, hasNext, totalItems }` pagination contract.
 *
 * AgentsAPI specification: https://app.reai.no/agentsapi/public
 */

import { SDK_VERSION } from "../version.mjs";

const DEFAULT_BASE_URL = "https://app.reai.no";
const DEFAULT_TIMEOUT_MS = 10_000;
const SAFE_RETRY_METHODS = new Set(["GET", "HEAD", "OPTIONS"]);

export class ReaiPublicApiError extends Error {
  /**
   * @param {string} message
   * @param {{ status: number, method: string, path: string, body?: unknown, requestId?: string | null }} info
   */
  constructor(message, info) {
    super(message);
    this.name = "ReaiPublicApiError";
    this.status = info.status;
    this.method = info.method;
    this.path = info.path;
    this.body = info.body;
    this.requestId = info.requestId ?? null;
  }
}

/**
 * Normalize and validate an API path so callers cannot accidentally escape the configured API origin.
 * @param {string} path
 */
function normalizeApiPath(path) {
  if (typeof path !== "string" || path.trim() === "") {
    throw new TypeError("ReaiPublicApiClient path must be a non-empty string");
  }
  const trimmed = path.trim();
  if (/^https?:\/\//i.test(trimmed) || trimmed.startsWith("//") || trimmed.includes("\\")) {
    throw new TypeError(`ReaiPublicApiClient requires a relative /api/... path, got "${trimmed}"`);
  }
  const normalized = trimmed.startsWith("/") ? trimmed : `/${trimmed}`;
  if (!normalized.startsWith("/api/") && normalized !== "/api") {
    throw new TypeError(`ReaiPublicApiClient only targets ReAI Public API (/api/*) endpoints, got "${normalized}"`);
  }
  return normalized;
}

/**
 * Append non-nullish query parameters to a URL.
 * @param {URL} url
 * @param {Record<string, string | number | boolean | null | undefined | Array<string | number | boolean>> | undefined} query
 */
function appendQuery(url, query) {
  if (!query) return;
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null) continue;
    if (Array.isArray(value)) {
      for (const item of value) {
        if (item !== undefined && item !== null) url.searchParams.append(key, String(item));
      }
    } else {
      url.searchParams.set(key, String(value));
    }
  }
}

/**
 * Constant-time byte comparison to avoid timing leaks on webhook signatures.
 * @param {Uint8Array} a
 * @param {Uint8Array} b
 */
function timingSafeEqualBytes(a, b) {
  if (a.length !== b.length) return false;
  let diff = 0;
  for (let i = 0; i < a.length; i++) {
    diff |= /** @type {number} */ (a[i]) ^ /** @type {number} */ (b[i]);
  }
  return diff === 0;
}

/**
 * Constant-time comparison for bearer tokens, session secrets, or raw byte digests.
 * @param {string | Uint8Array} a
 * @param {string | Uint8Array} b
 * @returns {boolean}
 */
export function timingSafeEqual(a, b) {
  const enc = new TextEncoder();
  const ab = typeof a === "string" ? enc.encode(a) : a;
  const bb = typeof b === "string" ? enc.encode(b) : b;
  return timingSafeEqualBytes(ab, bb);
}

/**
 * Verify an HMAC-SHA256 webhook signature using Web Crypto (works natively in Cloudflare Workers & Node 26+).
 * @param {{ payload: string | Uint8Array, secret: string, signatureHex: string }} options
 * @returns {Promise<boolean>}
 */
export async function verifyWebhookHmac({ payload, secret, signatureHex }) {
  if (!secret || !signatureHex) return false;
  const cleanHex = signatureHex.trim().replace(/^sha256=/i, "").toLowerCase();
  if (!/^[0-9a-f]{64}$/.test(cleanHex)) return false;

  const enc = new TextEncoder();
  const key = await crypto.subtle.importKey(
    "raw",
    enc.encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const data = typeof payload === "string" ? enc.encode(payload) : payload;
  const mac = new Uint8Array(await crypto.subtle.sign("HMAC", key, /** @type {BufferSource} */ (data)));
  const expected = new Uint8Array(32);
  for (let i = 0; i < 32; i++) {
    expected[i] = Number.parseInt(cleanHex.slice(i * 2, i * 2 + 2), 16);
  }
  return timingSafeEqualBytes(mac, expected);
}

/**
 * @typedef {{
 *   token: string,
 *   baseUrl?: string,
 *   tenantId?: string | number,
 *   timeoutMs?: number,
 *   maxRetries?: number,
 *   fetch?: typeof fetch,
 *   userAgent?: string,
 * }} ReaiPublicApiClientOptions
 *
 * @typedef {{
 *   query?: Record<string, string | number | boolean | null | undefined | Array<string | number | boolean>>,
 *   body?: unknown,
 *   headers?: Record<string, string>,
 *   tenantId?: string | number,
 *   idempotencyKey?: string,
 *   timeoutMs?: number,
 *   signal?: AbortSignal,
 *   retries?: number,
 * }} ReaiPublicApiRequestOptions
 */

export class ReaiPublicApiClient {
  #baseUrl;
  #token;
  #tenantId;
  #timeoutMs;
  #maxRetries;
  #fetch;
  #userAgent;

  /** @param {ReaiPublicApiClientOptions} options */
  constructor(options) {
    if (!options || typeof options.token !== "string" || options.token.trim() === "") {
      throw new TypeError("ReaiPublicApiClient requires a non-empty bearer token");
    }
    const rawBase = (options.baseUrl || DEFAULT_BASE_URL).trim().replace(/\/+$/, "");
    const parsed = new URL(rawBase);
    if (
      parsed.protocol !== "https:" &&
      parsed.hostname !== "localhost" &&
      parsed.hostname !== "127.0.0.1" &&
      parsed.hostname !== "[::1]"
    ) {
      throw new TypeError(`ReaiPublicApiClient baseUrl must use https:// (got ${parsed.origin})`);
    }
    this.#baseUrl = parsed.origin;
    this.#token = options.token.trim();
    this.#tenantId = options.tenantId !== undefined ? String(options.tenantId).trim() : "";
    this.#timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS;
    this.#maxRetries = Math.max(0, Math.min(3, options.maxRetries ?? 1));
    this.#fetch = options.fetch ?? globalThis.fetch.bind(globalThis);
    this.#userAgent = options.userAgent || `reai-site-sdk/${SDK_VERSION}`;
  }

  get baseUrl() {
    return this.#baseUrl;
  }

  /**
   * Perform an authenticated request against `/api/*`.
   * @template [T=unknown]
   * @param {string} method
   * @param {string} path
   * @param {ReaiPublicApiRequestOptions} [options]
   * @returns {Promise<T>}
   */
  async request(method, path, options = {}) {
    const upperMethod = method.toUpperCase();
    const apiPath = normalizeApiPath(path);
    const url = new URL(apiPath, this.#baseUrl);
    if (url.origin !== this.#baseUrl || (url.pathname !== "/api" && !url.pathname.startsWith("/api/"))) {
      throw new TypeError(`ReaiPublicApiClient resolved path escaped /api/* boundary: "${path}"`);
    }
    appendQuery(url, options.query);

    const headers = new Headers({
      Accept: "application/json",
      Authorization: `Bearer ${this.#token}`,
      "User-Agent": this.#userAgent,
    });
    const tenantId = options.tenantId !== undefined ? String(options.tenantId).trim() : this.#tenantId;
    if (tenantId) {
      headers.set("X-Tenant-Id", tenantId);
    }
    if (options.idempotencyKey) {
      headers.set("Idempotency-Key", options.idempotencyKey);
    }
    if (options.headers) {
      for (const [k, v] of Object.entries(options.headers)) {
        headers.set(k, v);
      }
    }

    /** @type {string | undefined} */
    let encodedBody;
    if (options.body !== undefined) {
      headers.set("Content-Type", "application/json");
      encodedBody = JSON.stringify(options.body);
    }

    const canRetry = SAFE_RETRY_METHODS.has(upperMethod) || Boolean(options.idempotencyKey);
    const maxAttempts = canRetry ? 1 + (options.retries ?? this.#maxRetries) : 1;
    const timeoutMs = options.timeoutMs ?? this.#timeoutMs;

    for (let attempt = 1; attempt <= maxAttempts; attempt++) {
      const timeoutSignal = AbortSignal.timeout(timeoutMs);
      const signal = options.signal ? AbortSignal.any([options.signal, timeoutSignal]) : timeoutSignal;

      /** @type {Response} */
      let response;
      try {
        response = await this.#fetch(url.toString(), {
          method: upperMethod,
          headers,
          body: encodedBody,
          redirect: "manual",
          signal,
        });
      } catch (err) {
        if (attempt < maxAttempts && !options.signal?.aborted) {
          await new Promise((resolve) => setTimeout(resolve, 150 * attempt));
          continue;
        }
        throw err;
      }

      if ((response.status === 429 || response.status >= 500) && attempt < maxAttempts) {
        let retryDelayMs = 150 * attempt;
        if (response.status === 429) {
          const retryAfter = Number(response.headers.get("Retry-After"));
          if (Number.isFinite(retryAfter) && retryAfter > 0) {
            retryDelayMs = Math.min(5000, retryAfter * 1000);
          }
        }
        await response.body?.cancel().catch(() => undefined);
        await new Promise((resolve) => setTimeout(resolve, retryDelayMs));
        continue;
      }

      if (response.status === 204) {
        return /** @type {T} */ (undefined);
      }

      const contentType = response.headers.get("content-type") || "";
      const isJson = contentType.includes("application/json") || contentType.includes("+json");
      const parsedBody = isJson
        ? await response.json().catch(() => null)
        : await response.text().catch(() => "");

      if (!response.ok) {
        throw new ReaiPublicApiError(
          `ReAI Public API ${upperMethod} ${apiPath} failed with HTTP ${response.status}`,
          {
            status: response.status,
            method: upperMethod,
            path: apiPath,
            body: parsedBody,
            requestId: response.headers.get("x-request-id"),
          },
        );
      }

      return /** @type {T} */ (parsedBody);
    }

    throw new Error(`ReAI Public API ${upperMethod} ${apiPath} exhausted retries`);
  }

  /**
   * Async generator over ReAI's paginated `{ items, hasNext, totalItems }` list endpoints.
   *
   * @template [T=unknown]
   * @param {string} path
   * @param {{
   *   query?: Record<string, string | number | boolean | null | undefined | Array<string | number | boolean>>,
   *   pageSize?: number,
   *   startPage?: number,
   *   maxPages?: number,
   *   tenantId?: string | number,
   *   timeoutMs?: number,
   *   signal?: AbortSignal,
   * }} [options]
   * @returns {AsyncGenerator<T, void, void>}
   */
  async *paginate(path, options = {}) {
    const pageSize = Math.max(1, Math.min(200, options.pageSize ?? 50));
    const startPage = Math.max(1, options.startPage ?? 1);
    const maxPages = Math.max(1, options.maxPages ?? 50);

    for (let offset = 0; offset < maxPages; offset++) {
      const page = startPage + offset;
      /** @type {ReaiPublicApiRequestOptions} */
      const reqOpts = {
        query: { ...options.query, page, pageSize },
      };
      if (options.tenantId !== undefined) reqOpts.tenantId = options.tenantId;
      if (options.timeoutMs !== undefined) reqOpts.timeoutMs = options.timeoutMs;
      if (options.signal !== undefined) reqOpts.signal = options.signal;

      const res = /** @type {{ items?: T[], hasNext?: boolean }} */ (await this.get(path, reqOpts));
      const items = Array.isArray(res?.items) ? res.items : [];
      for (const item of items) {
        yield item;
      }
      if (!res?.hasNext || items.length === 0) {
        break;
      }
    }
  }

  /**
   * @template [T=unknown]
   * @param {string} path
   * @param {ReaiPublicApiRequestOptions} [options]
   */
  get(path, options) {
    return this.request("GET", path, options);
  }

  /**
   * @template [T=unknown]
   * @param {string} path
   * @param {unknown} body
   * @param {ReaiPublicApiRequestOptions} [options]
   */
  post(path, body, options = {}) {
    return this.request("POST", path, { ...options, body });
  }

  /**
   * @template [T=unknown]
   * @param {string} path
   * @param {unknown} body
   * @param {ReaiPublicApiRequestOptions} [options]
   */
  put(path, body, options = {}) {
    return this.request("PUT", path, { ...options, body });
  }

  /**
   * @template [T=unknown]
   * @param {string} path
   * @param {unknown} body
   * @param {ReaiPublicApiRequestOptions} [options]
   */
  patch(path, body, options = {}) {
    return this.request("PATCH", path, { ...options, body });
  }

  /**
   * @template [T=unknown]
   * @param {string} path
   * @param {ReaiPublicApiRequestOptions} [options]
   */
  delete(path, options) {
    return this.request("DELETE", path, options);
  }
}

/**
 * Build a ReaiPublicApiClient directly from Cloudflare Worker `env` bindings.
 * When `optional` is true and no token is present, returns `null` instead of throwing.
 * @param {Record<string, unknown>} env
 * @param {{
 *   tokenKey?: string,
 *   fallbackTokenKeys?: string[],
 *   baseUrlKey?: string,
 *   fallbackBaseUrlKeys?: string[],
 *   tenantIdKey?: string,
 *   fetch?: typeof fetch,
 *   timeoutMs?: number,
 *   optional?: boolean,
 * }} [options]
 * @returns {ReaiPublicApiClient | null}
 */
export function createPublicApiClientFromEnv(env, options = {}) {
  const tokenKeys = [options.tokenKey ?? "REAI_API_TOKEN", ...(options.fallbackTokenKeys ?? [])];
  const baseUrlKeys = [options.baseUrlKey ?? "REAI_API_BASE_URL", ...(options.fallbackBaseUrlKeys ?? [])];
  const tenantIdKey = options.tenantIdKey ?? "REAI_TENANT_ID";
  let token = "";
  for (const key of tokenKeys) {
    const val = env?.[key];
    if (typeof val === "string" && val.trim() !== "") {
      token = val.trim();
      break;
    }
  }
  if (!token && options.optional) {
    return null;
  }
  let baseUrl = DEFAULT_BASE_URL;
  for (const key of baseUrlKeys) {
    const val = env?.[key];
    if (typeof val === "string" && val.trim() !== "") {
      baseUrl = val.trim();
      break;
    }
  }
  const rawTenant = env?.[tenantIdKey];
  /** @type {ReaiPublicApiClientOptions} */
  const clientOpts = { token, baseUrl };
  if (typeof rawTenant === "string" || typeof rawTenant === "number") {
    clientOpts.tenantId = rawTenant;
  }
  if (options.fetch) clientOpts.fetch = options.fetch;
  if (options.timeoutMs !== undefined) clientOpts.timeoutMs = options.timeoutMs;
  return new ReaiPublicApiClient(clientOpts);
}
