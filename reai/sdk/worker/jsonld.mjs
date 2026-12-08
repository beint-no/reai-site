/**
 * Typed, XSS-safe schema.org JSON-LD builders for ReAI Sites & Storefronts.
 *
 * All script tags are serialized via `escapeJsonLd` so untrusted product titles,
 * descriptions, or SKUs containing `</script>` can never break out of the script element.
 */

import { escapeJsonLd, rawHtml } from "./html.mjs";

/**
 * Filter an array or single value to valid `https://` URLs.
 * @param {unknown} value
 * @returns {string[]}
 */
function httpsUrls(value) {
  const list = Array.isArray(value) ? value : value ? [value] : [];
  /** @type {string[]} */
  const out = [];
  for (const item of list) {
    const raw = typeof item === "string" ? item : item && typeof item === "object" && "url" in item ? item.url : null;
    if (typeof raw !== "string") continue;
    try {
      const parsed = new URL(raw);
      if (parsed.protocol === "https:") out.push(parsed.href);
    } catch {
      // Ignore malformed URLs.
    }
  }
  return out;
}

/**
 * Render any schema.org JSON-LD payload as a trusted `<script type="application/ld+json">`
 * fragment compatible with `html\`...\`` (via `rawHtml`).
 *
 * @param {Record<string, unknown>} data
 */
export function renderJsonLdScript(data) {
  return rawHtml(`<script type="application/ld+json">${escapeJsonLd(data)}</script>`);
}

/**
 * Build a schema.org `Organization` JSON-LD object.
 *
 * @param {{
 *   name: string,
 *   url: string,
 *   logo?: string,
 *   sameAs?: string[],
 *   email?: string,
 *   telephone?: string,
 * }} input
 * @returns {Record<string, unknown>}
 */
export function buildOrganizationJsonLd(input) {
  /** @type {Record<string, unknown>} */
  const doc = {
    "@context": "https://schema.org",
    "@type": "Organization",
    name: input.name,
    url: input.url,
  };
  const logos = httpsUrls(input.logo);
  if (logos[0]) doc["logo"] = logos[0];
  const sameAs = httpsUrls(input.sameAs);
  if (sameAs.length > 0) doc["sameAs"] = sameAs;
  if (input.email) doc["email"] = input.email;
  if (input.telephone) doc["telephone"] = input.telephone;
  return doc;
}

/**
 * Build a schema.org `BreadcrumbList` JSON-LD object.
 *
 * @param {Array<{ name: string, url?: string }>} items
 * @returns {Record<string, unknown>}
 */
export function buildBreadcrumbJsonLd(items) {
  return {
    "@context": "https://schema.org",
    "@type": "BreadcrumbList",
    itemListElement: items.map((item, index) => {
      /** @type {Record<string, unknown>} */
      const entry = {
        "@type": "ListItem",
        position: index + 1,
        name: item.name,
      };
      if (item.url) entry["item"] = item.url;
      return entry;
    }),
  };
}

/**
 * Build a schema.org `Product` JSON-LD object from a ReAI Site API product (or plain product fields).
 *
 * Supports single-variant `Offer` and multi-variant `AggregateOffer` automatically.
 *
 * @param {{
 *   product: {
 *     title?: string,
 *     name?: string,
 *     description?: string | null,
 *     sku?: string | null,
 *     brand?: string | { name: string } | null,
 *     images?: Array<string | { url?: string | null }>,
 *     variants?: Array<{
 *       id?: string,
 *       sku?: string | null,
 *       price?: number | string | null,
 *       outOfStock?: boolean,
 *     }>,
 *   },
 *   url: string,
 *   currency?: string,
 *   site?: { name?: string, currency?: string } | null,
 *   brandName?: string,
 *   inStock?: boolean,
 * }} input
 * @returns {Record<string, unknown>}
 */
export function buildProductJsonLd(input) {
  const { product, url, site } = input;
  const currency = input.currency || site?.currency || "NOK";
  const name = product.title || product.name || "";
  /** @type {Record<string, unknown>} */
  const doc = {
    "@context": "https://schema.org",
    "@type": "Product",
    name,
    url,
  };

  if (product.description) {
    doc["description"] = product.description;
  }

  const images = httpsUrls(product.images);
  if (images.length === 1) {
    doc["image"] = images[0];
  } else if (images.length > 1) {
    doc["image"] = images;
  }

  const brandName =
    input.brandName ||
    (typeof product.brand === "string" ? product.brand : product.brand?.name) ||
    site?.name;
  if (brandName) {
    doc["brand"] = { "@type": "Brand", name: brandName };
  }

  const variants = Array.isArray(product.variants) ? product.variants : [];
  const sku = product.sku || variants.find((v) => typeof v.sku === "string" && v.sku)?.sku;
  if (sku) {
    doc["sku"] = sku;
  }

  const numericPrices = variants
    .map((v) => Number(v.price))
    .filter((n) => Number.isFinite(n) && n >= 0);

  if (numericPrices.length > 0) {
    const anyInStock =
      typeof input.inStock === "boolean"
        ? input.inStock
        : variants.some((v) => v.outOfStock !== true);
    const availability = anyInStock
      ? "https://schema.org/InStock"
      : "https://schema.org/OutOfStock";

    const lowPrice = Math.min(...numericPrices);
    const highPrice = Math.max(...numericPrices);

    if (variants.length > 1 && lowPrice !== highPrice) {
      doc["offers"] = {
        "@type": "AggregateOffer",
        priceCurrency: currency,
        lowPrice: lowPrice.toFixed(2),
        highPrice: highPrice.toFixed(2),
        offerCount: variants.length,
        availability,
        url,
      };
    } else {
      doc["offers"] = {
        "@type": "Offer",
        priceCurrency: currency,
        price: lowPrice.toFixed(2),
        availability,
        url,
      };
    }
  }

  return doc;
}
