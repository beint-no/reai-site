/**
 * Zero-dependency HTML, JSON-LD, and XML sitemap safety helpers for Cloudflare Workers.
 * Eliminates copy-pasted `escapeHtml` functions and prevents `</script>` JSON-LD XSS.
 */

const HTML_ESCAPE_TEST_RE = /[&<>"']/;
const HTML_ESCAPE_RE = /[&<>"']/g;
/** @type {Record<string, string>} */
const HTML_ESCAPE_MAP = {
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  '"': "&quot;",
  "'": "&#39;",
};

/** @param {string} ch */
function replaceHtmlChar(ch) {
  return HTML_ESCAPE_MAP[ch] ?? ch;
}

/**
 * Escape untrusted text for safe interpolation in HTML text nodes and quoted attributes.
 * @param {unknown} value
 * @returns {string}
 */
export function escapeHtml(value) {
  if (value === null || value === undefined) return "";
  const str = String(value);
  return HTML_ESCAPE_TEST_RE.test(str) ? str.replace(HTML_ESCAPE_RE, replaceHtmlChar) : str;
}

const RAW_HTML_BRAND = Symbol("reai.rawHtml");

/**
 * Mark an already-escaped HTML fragment so `html\`...\`` interpolates it verbatim.
 * Also works in a plain template string.
 * Never pass untrusted user/API input directly to `rawHtml()`.
 * @param {string} markup
 * @returns {{ [RAW_HTML_BRAND]: true, value: string, toString: () => string }}
 */
export function rawHtml(markup) {
  const value = String(markup ?? "");
  return { [RAW_HTML_BRAND]: true, value, toString: () => value };
}

/**
 * Auto-escaping HTML tagged template for server-rendered Cloudflare Workers.
 * Values are HTML-escaped by default; arrays are flattened; `null`, `undefined`, and `false` render empty.
 * Wrap trusted pre-rendered fragments with `rawHtml(...)`.
 * @param {TemplateStringsArray} strings
 * @param {...unknown} values
 * @returns {string}
 */
export function html(strings, ...values) {
  let out = "";
  for (let i = 0; i < strings.length; i++) {
    out += strings[i];
    if (i < values.length) out += renderHtmlValue(values[i]);
  }
  return out;
}

/** @param {unknown} value @returns {string} */
function renderHtmlValue(value) {
  if (value === null || value === undefined || value === false) return "";
  if (Array.isArray(value)) return value.map(renderHtmlValue).join("");
  if (typeof value === "object" && RAW_HTML_BRAND in value) {
    return /** @type {{ value: string }} */ (/** @type {unknown} */ (value)).value;
  }
  return escapeHtml(value);
}

/**
 * Serialize a JSON-LD object safely for embedding inside `<script type="application/ld+json">`.
 * Escapes `<`, `>`, `&`, U+2028, and U+2029 so product titles containing `</script>` can never inject HTML/JS.
 * @param {unknown} value
 * @returns {string}
 */
export function escapeJsonLd(value) {
  return (JSON.stringify(value) ?? "null")
    .replace(/</g, "\\u003c")
    .replace(/>/g, "\\u003e")
    .replace(/&/g, "\\u0026")
    .replace(/\u2028/g, "\\u2028")
    .replace(/\u2029/g, "\\u2029");
}

/**
 * Build a standards-compliant XML sitemap from absolute HTTPS URL entries, with optional hreflang alternates.
 * @param {Array<string | { loc: string, lastmod?: string, alternates?: ReadonlyArray<{ hreflang: string, href: string }> }>} entries
 * @returns {string}
 */
export function buildSitemapXml(entries) {
  const rows = [];
  let hasAlternates = false;
  for (const entry of entries) {
    const loc = typeof entry === "string" ? entry : entry.loc;
    if (!loc || !loc.startsWith("https://")) continue;
    const lastmod = typeof entry === "string" ? "" : entry.lastmod || "";
    const modTag = lastmod ? `<lastmod>${escapeHtml(lastmod)}</lastmod>` : "";
    let altTags = "";
    if (typeof entry !== "string" && Array.isArray(entry.alternates)) {
      for (const alt of entry.alternates) {
        if (!alt?.hreflang || !alt.href || !alt.href.startsWith("https://")) continue;
        hasAlternates = true;
        altTags += `<xhtml:link rel="alternate" hreflang="${escapeHtml(alt.hreflang)}" href="${escapeHtml(alt.href)}"/>`;
      }
    }
    rows.push(`  <url><loc>${escapeHtml(loc)}</loc>${modTag}${altTags}</url>`);
  }
  const xmlns = hasAlternates
    ? 'xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml"'
    : 'xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"';
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset ${xmlns}>\n${rows.join("\n")}\n</urlset>\n`;
}

/**
 * Build a standards-compliant XML sitemap index so large or multi-market stores can split sitemaps into small child files.
 * @param {Array<string | { loc: string, lastmod?: string }>} entries
 * @returns {string}
 */
export function buildSitemapIndexXml(entries) {
  const rows = [];
  for (const entry of entries) {
    const loc = typeof entry === "string" ? entry : entry.loc;
    if (!loc || !loc.startsWith("https://")) continue;
    const lastmod = typeof entry === "string" ? "" : entry.lastmod || "";
    const modTag = lastmod ? `<lastmod>${escapeHtml(lastmod)}</lastmod>` : "";
    rows.push(`  <sitemap><loc>${escapeHtml(loc)}</loc>${modTag}</sitemap>`);
  }
  return `<?xml version="1.0" encoding="UTF-8"?>\n<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${rows.join("\n")}\n</sitemapindex>\n`;
}

/**
 * Address of a link preview image (`og:image`) that every app can show. LinkedIn, Slack and others do not
 * show AVIF, so a ReAI product image is swapped for its JPEG version. Other addresses are returned as they are.
 * @param {string | null | undefined} url
 * @returns {string}
 */
export function shareImageUrl(url) {
  return String(url || "").replace(
    /^(https:\/\/[^/?#]+\/media\/product-images\/[^/?#]+)\/(?:\d+\/)?([^/?#]+)\.avif$/,
    "$1/jpeg/$2.jpg",
  );
}
