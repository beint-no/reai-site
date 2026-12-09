/**
 * Canonical ReAI Worker environment bindings and dual-API client factory.
 *
 * Every ReAI customer Worker shares one base URL (`REAI_API_BASE_URL`) and up to two
 * strictly separated server-only credential tiers:
 * - Site API (`ReaiSiteClient`, `REAI_SITE_CREDENTIAL`): public storefront catalog,
 *   collections, live availability, checkout initiation, newsletter, analytics.
 * - Public API (`ReaiPublicApiClient`, `REAI_API_TOKEN`, optional): privileged merchant backend
 *   operations (subscriptions, invoices, payment links, bookings, customers, orders).
 *   Only provisioned on Workers that opt in; never exposed to the browser or cached in
 *   shared edge caches.
 */

import { ReaiSiteClient } from "../../client/index.mjs";
import { ReaiPublicApiClient, createPublicApiClientFromEnv } from "./public-api.mjs";

const DEFAULT_API_BASE_URL = "https://app.reai.no";

/** Canonical environment variable & secret names aligned with ReAI's Worker bootstrap. */
export const REAI_ENV_BINDINGS = Object.freeze({
  apiBaseUrl: "REAI_API_BASE_URL",
  siteCredential: "REAI_SITE_CREDENTIAL",
  publicApiToken: "REAI_API_TOKEN",
  tenantId: "REAI_TENANT_ID",
});

/**
 * Resolve and validate the ReAI API base URL from Worker `env`.
 * @param {Record<string, unknown>} env
 * @param {{ baseUrlKey?: string, fallbackBaseUrlKeys?: string[], defaultBaseUrl?: string }} [options]
 * @returns {string}
 */
export function resolveReaiApiBaseUrl(env, options = {}) {
  const keys = [options.baseUrlKey ?? REAI_ENV_BINDINGS.apiBaseUrl, ...(options.fallbackBaseUrlKeys ?? [])];
  let raw = "";
  for (const key of keys) {
    const val = env?.[key];
    if (typeof val === "string" && val.trim() !== "") {
      raw = val.trim();
      break;
    }
  }
  const parsed = new URL(raw || options.defaultBaseUrl || DEFAULT_API_BASE_URL);
  if (parsed.protocol !== "https:" && parsed.hostname !== "localhost" && parsed.hostname !== "127.0.0.1") {
    throw new TypeError(`ReAI API base URL must use https:// (got ${parsed.origin})`);
  }
  return parsed.origin;
}

/**
 * Build a `ReaiSiteClient` from Worker `env` bindings (`REAI_API_BASE_URL` + `REAI_SITE_CREDENTIAL`).
 * When `optional` is true and no credential is configured, returns `null` instead of throwing.
 * @param {Record<string, unknown>} env
 * @param {{
 *   credentialKey?: string,
 *   fallbackCredentialKeys?: string[],
 *   baseUrlKey?: string,
 *   fallbackBaseUrlKeys?: string[],
 *   timeoutMs?: number,
 *   fetch?: typeof fetch,
 *   optional?: boolean,
 * }} [options]
 * @returns {ReaiSiteClient | null}
 */
export function createSiteApiClientFromEnv(env, options = {}) {
  const keys = [options.credentialKey ?? REAI_ENV_BINDINGS.siteCredential, ...(options.fallbackCredentialKeys ?? [])];
  let token = "";
  for (const key of keys) {
    const val = env?.[key];
    if (typeof val === "string" && val.trim() !== "") {
      token = val.trim();
      break;
    }
  }
  if (!token) {
    if (options.optional) return null;
    throw new TypeError(`Missing required ${keys[0]} binding for ReaiSiteClient`);
  }
  const baseUrl = resolveReaiApiBaseUrl(env, {
    ...(options.baseUrlKey ? { baseUrlKey: options.baseUrlKey } : {}),
    ...(options.fallbackBaseUrlKeys ? { fallbackBaseUrlKeys: options.fallbackBaseUrlKeys } : {}),
  });
  return new ReaiSiteClient({
    baseUrl,
    token,
    ...(options.timeoutMs !== undefined ? { timeoutMs: options.timeoutMs } : {}),
    ...(options.fetch ? { fetch: options.fetch } : {}),
  });
}

/**
 * Create both ReAI API clients from Worker `env` bindings using the canonical dual-API contract.
 * `site` is initialized when `REAI_SITE_CREDENTIAL` is configured; `publicApi` is strictly opt-in
 * and initialized only when `REAI_API_TOKEN` (or an explicit fallback key) is configured.
 *
 * @param {Record<string, unknown>} env
 * @param {{
 *   baseUrlKey?: string,
 *   fallbackBaseUrlKeys?: string[],
 *   siteCredentialKey?: string,
 *   fallbackSiteCredentialKeys?: string[],
 *   publicApiTokenKey?: string,
 *   fallbackPublicApiTokenKeys?: string[],
 *   tenantIdKey?: string,
 *   siteTimeoutMs?: number,
 *   publicApiTimeoutMs?: number,
 *   fetch?: typeof fetch,
 * }} [options]
 * @returns {{
 *   apiBaseUrl: string,
 *   site: ReaiSiteClient | null,
 *   publicApi: ReaiPublicApiClient | null,
 *   hasSiteApi: boolean,
 *   hasPublicApi: boolean,
 * }}
 */
export function createReaiClients(env, options = {}) {
  const apiBaseUrl = resolveReaiApiBaseUrl(env, {
    ...(options.baseUrlKey ? { baseUrlKey: options.baseUrlKey } : {}),
    ...(options.fallbackBaseUrlKeys ? { fallbackBaseUrlKeys: options.fallbackBaseUrlKeys } : {}),
  });
  const site = createSiteApiClientFromEnv(env, {
    optional: true,
    ...(options.baseUrlKey ? { baseUrlKey: options.baseUrlKey } : {}),
    ...(options.fallbackBaseUrlKeys ? { fallbackBaseUrlKeys: options.fallbackBaseUrlKeys } : {}),
    ...(options.siteCredentialKey ? { credentialKey: options.siteCredentialKey } : {}),
    ...(options.fallbackSiteCredentialKeys ? { fallbackCredentialKeys: options.fallbackSiteCredentialKeys } : {}),
    ...(options.siteTimeoutMs !== undefined ? { timeoutMs: options.siteTimeoutMs } : {}),
    ...(options.fetch ? { fetch: options.fetch } : {}),
  });
  const publicApi = createPublicApiClientFromEnv(env, {
    optional: true,
    ...(options.baseUrlKey ? { baseUrlKey: options.baseUrlKey } : {}),
    ...(options.fallbackBaseUrlKeys ? { fallbackBaseUrlKeys: options.fallbackBaseUrlKeys } : {}),
    ...(options.publicApiTokenKey ? { tokenKey: options.publicApiTokenKey } : {}),
    ...(options.fallbackPublicApiTokenKeys ? { fallbackTokenKeys: options.fallbackPublicApiTokenKeys } : {}),
    ...(options.tenantIdKey ? { tenantIdKey: options.tenantIdKey } : {}),
    ...(options.publicApiTimeoutMs !== undefined ? { timeoutMs: options.publicApiTimeoutMs } : {}),
    ...(options.fetch ? { fetch: options.fetch } : {}),
  });
  return {
    apiBaseUrl,
    site,
    publicApi,
    hasSiteApi: site !== null,
    hasPublicApi: publicApi !== null,
  };
}
