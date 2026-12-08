/**
 * Zero-dependency, selector-free Cloudflare Turnstile browser loader.
 * Accepts a DOM container element and callbacks directly so sites never need to fork this file.
 */

const TURNSTILE_SCRIPT_SRC = "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit";

/** @type {Promise<any> | null} */
let scriptLoadPromise = null;

/**
 * Lazily load Cloudflare's Turnstile script once per page.
 * @returns {Promise<any>}
 */
export function loadTurnstileApi() {
  const win = /** @type {any} */ (globalThis.window);
  if (win?.turnstile) return Promise.resolve(win.turnstile);
  if (scriptLoadPromise) return scriptLoadPromise;

  scriptLoadPromise = new Promise((resolve, reject) => {
    const doc = /** @type {any} */ (globalThis.document);
    if (!doc?.createElement) {
      scriptLoadPromise = null;
      reject(new Error("Turnstile requires a browser document"));
      return;
    }
    const script = doc.createElement("script");
    script.src = TURNSTILE_SCRIPT_SRC;
    script.async = true;
    script.defer = true;
    script.onload = () => {
      if (win?.turnstile) resolve(win.turnstile);
      else {
        scriptLoadPromise = null;
        reject(new Error("Turnstile API did not initialize"));
      }
    };
    script.onerror = () => {
      scriptLoadPromise = null;
      reject(new Error("Failed to load Cloudflare Turnstile script"));
    };
    doc.head.appendChild(script);
  });
  return scriptLoadPromise;
}

/**
 * Render an explicit Turnstile widget into a caller-provided container element.
 *
 * @param {{
 *   container: unknown,
 *   siteKey: string,
 *   action?: string,
 *   theme?: "auto" | "light" | "dark",
 *   onToken?: (token: string) => void,
 *   onExpire?: () => void,
 *   onError?: (code?: string) => void,
 * }} options
 * @returns {Promise<{ reset: () => void, remove: () => void, widgetId: string }>}
 */
export async function mountTurnstileWidget(options) {
  const api = await loadTurnstileApi();
  const widgetId = api.render(options.container, {
    sitekey: options.siteKey,
    action: options.action,
    theme: options.theme ?? "auto",
    callback: (/** @type {string} */ token) => options.onToken?.(token),
    "expired-callback": () => options.onExpire?.(),
    "error-callback": (/** @type {string} */ code) => options.onError?.(code),
  });
  return {
    widgetId,
    reset: () => api.reset(widgetId),
    remove: () => api.remove(widgetId),
  };
}
