/**
 * Multi-market and locale-prefix routing helpers for international ReAI storefronts.
 * Zero external dependencies.
 */

/** @typedef {{ handle: string, domain?: string | null, countries?: string[], default?: boolean, locales?: string[], defaultLocale?: string }} SiteMarket */

function hostMatchesDomain(host, domain) {
  if (!host || !domain) return false;
  const candidate = String(host).trim().toLowerCase();
  const target = String(domain).trim().toLowerCase();
  if (!candidate || !target) return false;
  return candidate === target || (!target.startsWith("www.") && candidate === `www.${target}`);
}

/**
 * Validate and normalize a locale URL path prefix (e.g. "" or "/nb").
 * @param {string} [pathPrefix=""]
 * @returns {string}
 */
export function normalizePathPrefix(pathPrefix = "") {
  const value = String(pathPrefix).trim();
  if (!value || value === "/") return "";
  if (
    !value.startsWith("/") ||
    value.endsWith("/") ||
    value.includes("//") ||
    value.includes("?") ||
    value.includes("#")
  ) {
    throw new TypeError(`Invalid pathPrefix: ${pathPrefix}`);
  }
  return value;
}

/**
 * Strip a normalized locale prefix from a URL pathname.
 * Returns null when the pathname does not match the prefix.
 * @param {string} pathname
 * @param {string} pathPrefix
 * @returns {string | null}
 */
export function stripPathPrefix(pathname, pathPrefix) {
  if (!pathPrefix) return pathname;
  if (pathname === pathPrefix) return "/";
  if (!pathname.startsWith(`${pathPrefix}/`)) return null;
  return pathname.slice(pathPrefix.length);
}

/**
 * Select the best enabled market from explicit request, request hostname (`market.domain`),
 * saved cookie, geo country, or default.
 * Country selects an enabled market; currency alone never identifies a destination or price list.
 * @template {SiteMarket} T
 * @param {T[]} markets
 * @param {{ requested?: string | null | undefined, host?: string | null | undefined, saved?: string | undefined, country?: string | null | undefined }} [context]
 * @returns {T | undefined}
 */
export function selectMarket(markets, { requested, host, saved, country } = {}) {
  return (
    markets.find((market) => market.handle === requested) ||
    markets.find((market) => hostMatchesDomain(host, market.domain)) ||
    markets.find((market) => market.handle === saved) ||
    markets.find((market) => Boolean(country && market.countries?.includes(country))) ||
    markets.find((market) => market.default) ||
    markets[0]
  );
}

/**
 * Select both market and validated ISO delivery country for a storefront request.
 * @template {SiteMarket} T
 * @param {T[]} markets
 * @param {{ requested?: string | null | undefined, host?: string | null | undefined, saved?: string | undefined, savedCountry?: string | undefined, country?: string | null | undefined }} [context]
 * @returns {{ market: T, country: string } | undefined}
 */
export function selectDestination(markets, { requested, host, saved, savedCountry, country } = {}) {
  const market = selectMarket(markets, { requested, host, saved, country });
  if (!market) return undefined;
  const countries = market.countries?.length ? market.countries : ["NO"];
  const selectedCountry =
    (market.handle === saved && countries.includes(savedCountry || "") && savedCountry) ||
    (countries.includes(country || "") && country) ||
    countries[0] ||
    "NO";
  return { market, country: selectedCountry };
}
