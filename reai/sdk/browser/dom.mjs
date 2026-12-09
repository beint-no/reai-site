/**
 * Tiny, zero-dependency, XSS-safe DOM builders for ReAI storefront browser scripts.
 * Replaces legacy `innerHTML` string concatenation with real DOM nodes and `replaceChildren()`.
 */

const URL_ATTRS = new Set(["href", "src", "action", "formaction"]);
const CONTROL_AND_SPACE_RE = /[\u0000-\u0020]+/g;
const UNSAFE_URI_RE =
  /^(?:javascript|vbscript):|^data:(?:text\/html|image\/svg\+xml|(?:text|application)\/javascript)\b/i;

/**
 * Append nested children (strings, numbers, DOM Nodes, or arrays) to a parent node safely.
 * Strings and numbers are always inserted as text nodes (never parsed as HTML).
 *
 * @param {any} parent
 * @param {any} doc
 * @param {any} child
 */
function appendChildSafe(parent, doc, child) {
  if (child === null || child === undefined || child === false || child === true) {
    return;
  }
  if (Array.isArray(child)) {
    for (const item of child) appendChildSafe(parent, doc, item);
    return;
  }
  if (typeof child === "string" || typeof child === "number") {
    parent.appendChild(doc.createTextNode(String(child)));
    return;
  }
  parent.appendChild(child);
}

/**
 * Create a DOM element without touching `innerHTML`.
 * Supports `class` / `className`, `dataset`, `style` objects, `on*` event listeners,
 * boolean attributes, `aria-*` / `data-*`, and blocks unsafe `javascript:` URLs.
 *
 * @param {string} tag
 * @param {Record<string, any> | null} [props]
 * @param {...any} children
 * @returns {any}
 */
export function el(tag, props = null, ...children) {
  const doc = /** @type {any} */ (globalThis.document);
  if (!doc?.createElement) {
    throw new Error("el() requires a browser document");
  }
  const node = doc.createElement(tag);
  if (props) {
    for (const [key, value] of Object.entries(props)) {
      if (value === null || value === undefined || value === false) continue;
      if (key === "class" || key === "className") {
        node.className = String(value);
      } else if (key === "dataset" && typeof value === "object") {
        for (const [dataKey, dataVal] of Object.entries(value)) {
          if (dataVal !== null && dataVal !== undefined) {
            node.dataset[dataKey] = String(dataVal);
          }
        }
      } else if (key === "style" && typeof value === "object") {
        Object.assign(node.style, value);
      } else if (key.startsWith("on") && typeof value === "function") {
        node.addEventListener(key.slice(2).toLowerCase(), value);
      } else if (value === true) {
        node.setAttribute(key, "");
      } else {
        const str = String(value);
        if (
          URL_ATTRS.has(key.toLowerCase()) &&
          UNSAFE_URI_RE.test(str.replace(CONTROL_AND_SPACE_RE, ""))
        ) {
          throw new Error(`Refusing unsafe URL for attribute "${key}"`);
        }
        node.setAttribute(key, str);
      }
    }
  }
  for (const child of children) {
    appendChildSafe(node, doc, child);
  }
  return node;
}

/**
 * Replace all children of `parent` with the provided DOM nodes / text safely.
 *
 * @param {any} parent
 * @param {...any} children
 */
export function mount(parent, ...children) {
  const doc = /** @type {any} */ (globalThis.document);
  if (!doc?.createDocumentFragment) {
    throw new Error("mount() requires a browser document");
  }
  const fragment = doc.createDocumentFragment();
  for (const child of children) {
    appendChildSafe(fragment, doc, child);
  }
  parent.replaceChildren(fragment);
}

/**
 * Clear all children of `parent` without assigning `innerHTML = ""`.
 *
 * @param {any} parent
 */
export function clear(parent) {
  parent.replaceChildren();
}
