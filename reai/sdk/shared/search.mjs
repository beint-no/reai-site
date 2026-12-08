/**
 * Zero-dependency, Norwegian/English-aware, typo-tolerant search primitives
 * for ReAI Cloudflare Workers and browsers (catalog products, pages, articles, directories).
 */

/**
 * Normalize free text for search matching: lowercase, strip combining diacritics,
 * preserve Nordic letters (æ, ø, å), and collapse non-alphanumeric separators.
 * @param {unknown} value
 * @returns {string}
 */
export function normalizeSearchText(value) {
  return String(value ?? "")
    .slice(0, 4096)
    .toLowerCase()
    .replaceAll("å", "\u0000")
    .normalize("NFKD")
    .replace(/\p{M}/gu, "")
    .replaceAll("\u0000", "å")
    .replace(/[^a-z0-9æøå]+/g, " ")
    .trim();
}

/**
 * Fold Nordic letters to ASCII equivalents so ASCII queries ("bla", "sorensen") match "blå", "sørensen".
 * @param {string} normalized
 * @returns {string}
 */
export function foldNordicAscii(normalized) {
  return normalized
    .replaceAll("æ", "ae")
    .replaceAll("ø", "o")
    .replaceAll("å", "a");
}

/**
 * Split a query string into bounded, unique normalized tokens.
 * @param {unknown} query
 * @param {number} [maxTokens=12]
 * @returns {string[]}
 */
export function tokenizeSearchQuery(query, maxTokens = 12) {
  const norm = normalizeSearchText(String(query ?? "").slice(0, 200));
  if (!norm) return [];
  const seen = new Set();
  /** @type {string[]} */
  const out = [];
  for (const token of norm.split(" ")) {
    if (!token || seen.has(token)) continue;
    seen.add(token);
    out.push(token);
    if (out.length >= maxTokens) break;
  }
  return out;
}

/**
 * Fast O(n) check whether two strings are within Damerau-Levenshtein distance 1
 * (single insertion, deletion, substitution, or adjacent transposition).
 * @param {string} a
 * @param {string} b
 * @returns {boolean}
 */
function withinEditDistanceOne(a, b) {
  const la = a.length;
  const lb = b.length;
  const diff = la - lb;
  if (diff > 1 || diff < -1) return false;
  if (a === b) return true;

  let i = 0;
  let j = 0;
  let edits = 0;
  while (i < la && j < lb) {
    if (a[i] === b[j]) {
      i++;
      j++;
      continue;
    }
    if (edits > 0) return false;
    edits = 1;
    if (la === lb) {
      // Adjacent transposition (e.g. "teh" vs "the") or substitution.
      if (i + 1 < la && a[i] === b[j + 1] && a[i + 1] === b[j]) {
        i += 2;
        j += 2;
      } else {
        i++;
        j++;
      }
    } else if (la > lb) {
      i++;
    } else {
      j++;
    }
  }
  return true;
}

/**
 * @typedef {{ text: string, weight?: number, exact?: boolean }} SearchField
 */

/**
 * Score a single normalized token against one preprocessed field.
 * @param {string} token
 * @param {string} foldedToken
 * @param {{ norm: string, folded: string, words: string[], foldedWords: string[], compact: string, foldedCompact: string, weight: number, exact: boolean }} field
 * @param {boolean} typoTolerance
 * @returns {number}
 */
function scoreTokenAgainstField(token, foldedToken, field, typoTolerance) {
  if (!field.norm) return 0;
  const w = field.weight;
  if (field.exact) {
    if (field.norm === token || field.compact === token) return w * 10;
    if (field.words.includes(token)) return w * 8;
    if (field.norm.startsWith(token) || field.compact.startsWith(token)) return w * 4;
    if (field.norm.includes(token) || field.compact.includes(token)) return w * 2;
    return 0;
  }

  for (const word of field.words) {
    if (word === token) return w * 4;
  }
  for (const word of field.words) {
    if (word.startsWith(token)) return w * 3;
  }
  if (field.norm.includes(token) || (token.length >= 3 && field.compact.includes(token))) {
    return w * 2;
  }
  if (foldedToken !== token || field.folded !== field.norm) {
    for (const word of field.foldedWords) {
      if (word === foldedToken) return w * 3;
      if (word.startsWith(foldedToken)) return w * 2.5;
    }
    if (field.folded.includes(foldedToken) || (foldedToken.length >= 3 && field.foldedCompact.includes(foldedToken))) {
      return w * 2;
    }
  }
  if (typoTolerance && token.length >= 4) {
    for (const word of field.words) {
      if (word.length >= 4 && withinEditDistanceOne(token, word)) {
        return w;
      }
    }
    if (foldedToken !== token || field.folded !== field.norm) {
      for (const word of field.foldedWords) {
        if (word.length >= 4 && withinEditDistanceOne(foldedToken, word)) {
          return w;
        }
      }
    }
  }
  return 0;
}

/**
 * Search any list of items with weighted fields, Norwegian/English folding,
 * compound-word matching, and 1-edit typo tolerance (AND semantics across tokens).
 *
 * @template T
 * @param {readonly T[]} items
 * @param {unknown} query
 * @param {{
 *   fields: (item: T) => readonly SearchField[],
 *   limit?: number,
 *   typoTolerance?: boolean,
 * }} options
 * @returns {{ items: T[], total: number, query: string, tokens: string[] }}
 */
export function searchItems(items, query, options) {
  const rawQuery = String(query ?? "").trim().slice(0, 200);
  const tokens = tokenizeSearchQuery(rawQuery);
  const limit =
    typeof options.limit === "number" && options.limit > 0
      ? Math.floor(options.limit)
      : items.length;
  const typoTolerance = options.typoTolerance !== false;

  if (!tokens.length) {
    return { items: [], total: 0, query: rawQuery, tokens };
  }

  const foldedTokens = tokens.map(foldNordicAscii);
  /** @type {Array<{ item: T, score: number, index: number }>} */
  const scored = [];

  for (let index = 0; index < items.length; index++) {
    const item = items[index];
    if (item === undefined) continue;
    const rawFields = options.fields(item) || [];
    const prepared = [];
    for (const f of rawFields) {
      if (!f || !f.text) continue;
      const norm = normalizeSearchText(f.text);
      if (!norm) continue;
      const folded = foldNordicAscii(norm);
      prepared.push({
        norm,
        folded,
        words: norm.split(" "),
        foldedWords: folded.split(" "),
        compact: norm.replaceAll(" ", ""),
        foldedCompact: folded.replaceAll(" ", ""),
        weight: typeof f.weight === "number" && f.weight > 0 ? f.weight : 1,
        exact: Boolean(f.exact),
      });
    }
    if (!prepared.length) continue;

    let totalScore = 0;
    let allMatched = true;
    for (let t = 0; t < tokens.length; t++) {
      const token = /** @type {string} */ (tokens[t]);
      const foldedToken = /** @type {string} */ (foldedTokens[t]);
      let best = 0;
      for (const field of prepared) {
        const s = scoreTokenAgainstField(token, foldedToken, field, typoTolerance);
        if (s > best) best = s;
      }
      if (best <= 0) {
        allMatched = false;
        break;
      }
      totalScore += best;
    }

    if (allMatched) {
      // Bonus when the full normalized query appears verbatim in a high-weight field.
      const fullNorm = tokens.join(" ");
      for (const field of prepared) {
        if (field.exact && field.norm === fullNorm) {
          totalScore += field.weight * 12;
          break;
        }
        if (field.weight >= 8 && field.norm.includes(fullNorm)) {
          totalScore += field.weight * 2;
          break;
        }
      }
      scored.push({ item, score: totalScore, index });
    }
  }

  scored.sort((a, b) => b.score - a.score || a.index - b.index);
  return {
    items: scored.slice(0, limit).map((entry) => entry.item),
    total: scored.length,
    query: rawQuery,
    tokens,
  };
}

/**
 * Strip simple HTML tags from rich product descriptions before indexing.
 * @param {unknown} html
 * @returns {string}
 */
function stripHtml(html) {
  return String(html ?? "").replace(/<[^>]*>/g, " ");
}

/**
 * Search ReAI Site API catalog products by SKU/barcode, title, brand, variant options,
 * collections/category/tags, handle, and description.
 *
 * @template {{
 *   title?: string,
 *   handle?: string,
 *   brand?: string,
 *   vendor?: string,
 *   category?: string,
 *   productType?: string,
 *   tags?: readonly string[],
 *   description?: string,
 *   descriptionHtml?: string,
 *   variants?: readonly {
 *     sku?: string,
 *     barcode?: string,
 *     title?: string,
 *     options?: readonly { name?: string, value?: string }[],
 *   }[],
 * }} P
 * @param {readonly P[]} products
 * @param {unknown} query
 * @param {{
 *   collections?: readonly { title?: string, handle?: string, products?: readonly { id?: string }[] }[],
 *   limit?: number,
 *   typoTolerance?: boolean,
 * }} [options]
 * @returns {{ items: P[], total: number, query: string, tokens: string[] }}
 */
export function searchCatalog(products, query, options = {}) {
  /** @type {Map<string, string[]>} */
  const collectionsByProductId = new Map();
  if (Array.isArray(options.collections)) {
    for (const col of options.collections) {
      if (!col?.title || !Array.isArray(col.products)) continue;
      for (const ref of col.products) {
        if (!ref?.id) continue;
        const list = collectionsByProductId.get(ref.id) || [];
        list.push(col.title);
        collectionsByProductId.set(ref.id, list);
      }
    }
  }

  return searchItems(products, query, {
    ...(options.limit !== undefined ? { limit: options.limit } : {}),
    ...(options.typoTolerance !== undefined ? { typoTolerance: options.typoTolerance } : {}),
    fields: (product) => {
      const variants = Array.isArray(product.variants) ? product.variants : [];
      const skus = variants
        .flatMap((v) => [v?.sku, v?.barcode])
        .filter(Boolean)
        .join(" ");
      const variantValues = variants
        .flatMap((v) => [
          v?.title,
          ...(Array.isArray(v?.options) ? v.options.map((o) => o?.value) : []),
        ])
        .filter(Boolean)
        .join(" ");
      const productId = /** @type {{ id?: string }} */ (product).id;
      const collectionTitles = productId ? (collectionsByProductId.get(productId) || []).join(" ") : "";
      const taxonomy = [
        product.category,
        product.productType,
        collectionTitles,
        ...(Array.isArray(product.tags) ? product.tags : []),
      ]
        .filter(Boolean)
        .join(" ");
      const description = product.description || stripHtml(product.descriptionHtml);

      /** @type {SearchField[]} */
      const out = [];
      if (skus) out.push({ text: skus, weight: 12, exact: true });
      if (product.title) out.push({ text: product.title, weight: 10 });
      if (product.brand || product.vendor) {
        out.push({ text: [product.brand, product.vendor].filter(Boolean).join(" "), weight: 6 });
      }
      if (variantValues) out.push({ text: variantValues, weight: 5 });
      if (taxonomy) out.push({ text: taxonomy, weight: 4 });
      if (product.handle) out.push({ text: product.handle, weight: 3 });
      if (description) out.push({ text: description, weight: 1 });
      return out;
    },
  });
}
