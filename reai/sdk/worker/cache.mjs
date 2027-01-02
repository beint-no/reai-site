/**
 * Tenant-isolated Cloudflare `caches.default` helper for ReAI Site API storefronts.
 *
 * Guarantees:
 * - Every cache key is scoped by SHA-256([origin, apiBaseUrl, credential, version]) so
 *   Workers sharing *.workers.dev can never poison each other's cache entries.
 * - Supports ETag / If-None-Match revalidation, stale-while-revalidate (SWR), and stale-if-error.
 * - Always attaches `.catch()` to `ctx.waitUntil(...)` background refreshes.
 * - Explicitly refuses to cache live `/availability` or `/availabilities` keys.
 */

const CACHE_HOST = "https://reai-site-cache.invalid";
const DEFAULT_FRESH_SECONDS = 30;
const DEFAULT_STALE_SECONDS = 3600;
const DEFAULT_MEMORY_MS = 30_000;
const MAX_SCOPE_CACHE_ENTRIES = 128;
const MAX_MEMORY_ENTRIES = 32;

/** @type {Map<string, string>} */
const scopeCache = new Map();

/**
 * Derive an isolated hex namespace from store origin, API base URL, and credential.
 * Memoizes pure SHA-256 digests in a bounded in-memory map (Workers-safe, no I/O).
 * @param {{ origin: string, apiBaseUrl: string, credential: string, version?: string }} input
 * @returns {Promise<string>}
 */
export async function deriveCacheScope({ origin, apiBaseUrl, credential, version = "v1" }) {
  const material = `${version}\n${origin}\n${apiBaseUrl}\n${credential}`;
  const cached = scopeCache.get(material);
  if (cached) return cached;
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(material));
  const hex = Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, "0")).join("");
  if (scopeCache.size >= MAX_SCOPE_CACHE_ENTRIES) {
    scopeCache.clear();
  }
  scopeCache.set(material, hex);
  return hex;
}

/**
 * Create a tenant-isolated Cloudflare edge cache helper for Site API payloads.
 *
 * @param {{
 *   origin: string,
 *   apiBaseUrl: string,
 *   credential: string,
 *   cache?: Cache,
 *   version?: string,
 *   freshSeconds?: number,
 *   freshMs?: number,
 *   memoryMs?: number,
 *   swrMs?: number,
 *   staleSeconds?: number,
 *   retentionSeconds?: number,
 *   clone?: boolean,
 *   onRefreshError?: (error: unknown, key: string) => void,
 * }} options
 */
export function createIsolatedSiteCache(options) {
  const freshMs = options.freshMs ?? (options.freshSeconds ?? DEFAULT_FRESH_SECONDS) * 1000;
  const memoryMs = Math.max(0, Math.min(freshMs, options.memoryMs ?? DEFAULT_MEMORY_MS));
  const staleSeconds = options.retentionSeconds ?? options.staleSeconds ?? DEFAULT_STALE_SECONDS;
  const retentionMs = staleSeconds * 1000;
  const swrWindowMs =
    options.swrMs === undefined ? retentionMs : Math.min(retentionMs, freshMs + options.swrMs);
  const shouldClone = options.clone === true;
  const onRefreshError = options.onRefreshError ?? ((err, key) => console.error(`Site cache refresh failed for ${key}`, err));
  /** @type {Promise<string> | null} */
  let scopePromise = null;
  /** @type {Map<string, Promise<unknown>>} */
  const inFlight = new Map();
  /** @type {Map<string, { data: unknown, etag: string | null, cachedAt: number }>} */
  const memCache = new Map();

  /** @param {string} key @param {{ data: unknown, etag: string | null, cachedAt: number }} entry */
  function setMem(key, entry) {
    if (memoryMs <= 0) return;
    if (memCache.size >= MAX_MEMORY_ENTRIES && !memCache.has(key)) {
      memCache.clear();
    }
    memCache.set(key, entry);
  }

  /**
   * @template T
   * @param {T} value
   * @returns {T}
   */
  function maybeClone(value) {
    return shouldClone ? structuredClone(value) : value;
  }

  function getScope() {
    if (!scopePromise) {
      scopePromise = deriveCacheScope({
        origin: options.origin,
        apiBaseUrl: options.apiBaseUrl,
        credential: options.credential,
        version: options.version ?? "v1",
      });
    }
    return scopePromise;
  }

  function getCache() {
    if (options.cache) return options.cache;
    const cacheStorage = /** @type {{ default?: Cache } | undefined} */ (
      /** @type {unknown} */ (typeof caches !== "undefined" ? caches : undefined)
    );
    return cacheStorage?.default ?? null;
  }

  /**
   * Fetch a cached JSON payload with ETag revalidation, SWR, and stale-if-error fallback.
   *
   * @template T
   * @param {string} key Logical cache key (e.g. "site" or "storefront/no-NOK/nb"). Must not contain "availability".
   * @param {(etag: string | null) => Promise<{ status: 200, data: T, etag?: string | null } | { status: 304, etag?: string | null }>} fetcher
   * @param {{ waitUntil?: (promise: Promise<unknown>) => void }} [ctx]
   * @returns {Promise<T>}
   */
  async function getOrFetch(key, fetcher, ctx) {
    if (/availabilit/i.test(key)) {
      throw new Error(`Refusing to cache live availability key "${key}" in caches.default`);
    }
    const now = Date.now();
    if (memoryMs > 0) {
      const memHit = memCache.get(key);
      if (memHit && now - memHit.cachedAt < memoryMs) {
        return maybeClone(/** @type {T} */ (memHit.data));
      }
    }
    const cache = getCache();
    const scope = await getScope();
    const cacheUrl = `${CACHE_HOST}/${scope}/${encodeURIComponent(key)}`;
    const cacheReq = new Request(cacheUrl, { method: "GET" });

    /** @type {{ data: T, etag: string | null, cachedAt: number } | null} */
    let cached = null;
    if (cache) {
      try {
        const hit = await cache.match(cacheReq);
        if (hit) {
          const parsed = await hit.json();
          if (parsed && typeof parsed.cachedAt === "number" && "data" in parsed) {
            cached = parsed;
          }
        }
      } catch {
        cached = null;
      }
    }

    const refresh = () => {
      const existing = inFlight.get(key);
      if (existing) {
        return /** @type {Promise<T>} */ (existing.then((val) => maybeClone(/** @type {T} */ (val))));
      }
      const promise = (async () => {
        const res = await fetcher(cached?.etag ?? null);
        if (res.status === 304 && !cached) {
          throw new Error(`Received HTTP 304 for "${key}" without a cached entry`);
        }
        /** @type {{ data: T, etag: string | null, cachedAt: number }} */
        const nextEntry =
          res.status === 304 && cached
            ? { data: cached.data, etag: res.etag ?? cached.etag, cachedAt: Date.now() }
            : {
                data: /** @type {{ status: 200, data: T }} */ (res).data,
                etag: res.etag ?? null,
                cachedAt: Date.now(),
              };
        setMem(key, nextEntry);
        if (cache) {
          const writeCache = async () => {
            try {
              const stored = new Response(JSON.stringify(nextEntry), {
                status: 200,
                headers: {
                  "Content-Type": "application/json; charset=utf-8",
                  "Cache-Control": `public, max-age=${staleSeconds}`,
                },
              });
              await cache.put(cacheReq, stored);
            } catch (err) {
              onRefreshError(err, key);
            }
          };
          if (ctx?.waitUntil) {
            ctx.waitUntil(writeCache());
          } else {
            await writeCache();
          }
        }
        return nextEntry.data;
      })().finally(() => {
        inFlight.delete(key);
      });
      inFlight.set(key, promise);
      return promise.then((val) => maybeClone(val));
    };

    if (cached) {
      const ageMs = now - cached.cachedAt;
      if (ageMs < freshMs) {
        setMem(key, cached);
        return maybeClone(cached.data);
      }
      if (ageMs <= swrWindowMs && ctx?.waitUntil) {
        ctx.waitUntil(
          refresh().catch((err) => {
            onRefreshError(err, key);
          }),
        );
        return maybeClone(cached.data);
      }
      try {
        return await refresh();
      } catch (err) {
        if (ageMs <= retentionMs) {
          onRefreshError(err, key);
          return maybeClone(cached.data);
        }
        throw err;
      }
    }

    return refresh();
  }

  return { getOrFetch, getScope };
}
