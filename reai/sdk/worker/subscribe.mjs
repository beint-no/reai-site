/**
 * Newsletter and back-in-stock signup body parsing and validation helpers for Cloudflare Workers.
 * Supports both JSON and `application/x-www-form-urlencoded` submissions with strict bounds.
 */

const UUID_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const LIST_HANDLE_RE = /^[a-z0-9]+([_-][a-z0-9]+)*$/;

/**
 * Validate and normalize email marketing list handles.
 * Returns `null` when invalid or exceeding `maxHandles`.
 * @param {unknown} raw
 * @param {number} [maxHandles=50]
 * @returns {string[] | null}
 */
export function parseListHandles(raw, maxHandles = 50) {
  if (raw == null) return [];
  if (!Array.isArray(raw) || raw.length > maxHandles) return null;
  /** @type {Set<string>} */
  const seen = new Set();
  for (const entry of raw) {
    if (typeof entry !== "string") return null;
    const handle = entry.trim().toLowerCase();
    if (!handle || handle.length > 64 || !LIST_HANDLE_RE.test(handle)) return null;
    seen.add(handle);
  }
  return [...seen];
}

/**
 * Stream-read a request body as UTF-8 while enforcing a strict byte limit.
 * Returns `null` when the body exceeds `maxBytes`.
 * @param {Request} request
 * @param {number} maxBytes
 * @returns {Promise<string | null>}
 */
export async function readBoundedText(request, maxBytes) {
  const reader = request.body?.getReader();
  if (!reader) return "";
  const decoder = new TextDecoder();
  let text = "";
  let bytes = 0;
  while (true) {
    const { done, value } = await reader.read();
    if (done) break;
    bytes += value.byteLength;
    if (bytes > maxBytes) {
      await reader.cancel();
      return null;
    }
    text += decoder.decode(value, { stream: true });
  }
  return text + decoder.decode();
}

/**
 * Read and parse a bounded newsletter or back-in-stock signup request body
 * (either `application/x-www-form-urlencoded` or JSON).
 * @param {Request} request
 * @param {number} [maxBytes=4096]
 * @returns {Promise<
 *   | { ok: true, formPost: boolean, body: Record<string, any>, turnstileToken: unknown }
 *   | { ok: false, error: "too_large" | "invalid_form" | "invalid_json", formPost: boolean }
 * >}
 */
export async function parseSubscribeBody(request, maxBytes = 4096) {
  const formPost = Boolean(
    request.headers.get("Content-Type")?.includes("application/x-www-form-urlencoded"),
  );
  /** @type {string | null} */
  let text;
  try {
    text = await readBoundedText(request, maxBytes);
  } catch {
    return { ok: false, error: "invalid_json", formPost };
  }
  if (text === null) {
    return { ok: false, error: "too_large", formPost };
  }
  if (formPost) {
    const form = new URLSearchParams(text);
    /** @type {Record<string, any>} */
    const body = Object.fromEntries(form);
    body["consent"] = body["consent"] === "true" || body["consent"] === "on";
    if (body["welcomeDiscount"] != null) {
      if (body["welcomeDiscount"] !== "true" && body["welcomeDiscount"] !== "false") {
        return { ok: false, error: "invalid_form", formPost: true };
      }
      body["welcomeDiscount"] = body["welcomeDiscount"] === "true";
    }
    const formLists = form
      .getAll("lists")
      .flatMap((value) => value.split(","))
      .map((value) => value.trim())
      .filter(Boolean);
    const formRemoveLists = form
      .getAll("removeLists")
      .flatMap((value) => value.split(","))
      .map((value) => value.trim())
      .filter(Boolean);
    body["lists"] = formLists.length ? formLists : undefined;
    body["removeLists"] = formRemoveLists.length ? formRemoveLists : undefined;
    return { ok: true, formPost: true, body, turnstileToken: body["cf-turnstile-response"] };
  }
  try {
    const parsed = JSON.parse(text);
    const body = parsed && typeof parsed === "object" ? parsed : {};
    return { ok: true, formPost: false, body, turnstileToken: body.turnstileToken };
  } catch {
    return { ok: false, error: "invalid_json", formPost: false };
  }
}

/**
 * Validate email, explicit consent (`true`), and optional name (`<= 75` chars).
 * Returns `{ email, name? }` or `null` when invalid.
 * @param {any} body
 * @returns {{ email: string, name?: string } | null}
 */
export function validateSubscribeIdentity(body) {
  if (!body || typeof body !== "object") return null;
  const email = typeof body.email === "string" ? body.email.trim() : "";
  const name = typeof body.name === "string" ? body.name.trim() : body.name;
  if (
    !email ||
    email.length > 254 ||
    !EMAIL_RE.test(email) ||
    body.consent !== true ||
    (name != null && (typeof name !== "string" || name.length > 75))
  ) {
    return null;
  }
  return { email, ...(name ? { name } : {}) };
}

function parseOptionalLocale(raw) {
  if (raw == null) return undefined;
  if (typeof raw !== "string") return null;
  const trimmed = raw.trim();
  if (!trimmed) return undefined;
  if (trimmed.length > 35 || !/^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$/.test(trimmed)) return null;
  return trimmed;
}

/**
 * Validate a newsletter subscription payload (identity + optional `welcomeDiscount`, `lists`, `removeLists`, `locale`).
 * Returns a normalized Site API payload fragment or `null` when invalid.
 * @param {any} body
 * @returns {{
 *   email: string,
 *   consent: true,
 *   name?: string,
 *   locale?: string,
 *   welcomeDiscount?: true,
 *   lists?: string[],
 *   removeLists?: string[],
 * } | null}
 */
export function validateNewsletterPayload(body) {
  const identity = validateSubscribeIdentity(body);
  if (!identity) return null;
  if (body.welcomeDiscount != null && typeof body.welcomeDiscount !== "boolean") {
    return null;
  }
  const locale = parseOptionalLocale(body.locale);
  if (locale === null) return null;
  const lists = parseListHandles(body.lists);
  const removeLists = parseListHandles(body.removeLists);
  if (!lists || !removeLists || lists.some((handle) => removeLists.includes(handle))) {
    return null;
  }
  return {
    email: identity.email,
    consent: true,
    ...(identity.name ? { name: identity.name } : {}),
    ...(locale ? { locale } : {}),
    ...(body.welcomeDiscount === true ? { welcomeDiscount: true } : {}),
    ...(lists.length ? { lists } : {}),
    ...(removeLists.length ? { removeLists } : {}),
  };
}

/**
 * Validate a back-in-stock notification signup payload (identity + UUID `variantId` + optional `locale`).
 * Returns a normalized Site API payload fragment or `null` when invalid.
 * @param {any} body
 * @returns {{ variantId: string, email: string, consent: true, name?: string, locale?: string } | null}
 */
export function validateStockSubscribePayload(body) {
  const identity = validateSubscribeIdentity(body);
  if (!identity) return null;
  if (typeof body.variantId !== "string" || !UUID_RE.test(body.variantId)) {
    return null;
  }
  const locale = parseOptionalLocale(body.locale);
  if (locale === null) return null;
  return {
    variantId: body.variantId,
    email: identity.email,
    consent: true,
    ...(identity.name ? { name: identity.name } : {}),
    ...(locale ? { locale } : {}),
  };
}
