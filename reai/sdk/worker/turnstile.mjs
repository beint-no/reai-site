/**
 * Server-side fail-closed Cloudflare Turnstile verification for email/newsletter/contact/stock forms.
 */

const SITEVERIFY_URL = "https://challenges.cloudflare.com/turnstile/v0/siteverify";
const DEFAULT_TIMEOUT_MS = 5_000;

/**
 * Verify a Cloudflare Turnstile response token server-side.
 * Always fails closed on missing token, missing secret, network error, timeout, or hostname/action mismatch.
 *
 * @param {{
 *   token: string | null | undefined,
 *   secret: string | null | undefined,
 *   remoteIp?: string | null,
 *   expectedAction?: string,
 *   expectedHostname?: string,
 *   timeoutMs?: number,
 *   fetch?: typeof fetch,
 * }} options
 * @returns {Promise<{ ok: boolean, errorCodes: string[] }>}
 */
export async function verifyTurnstileToken(options) {
  const token = typeof options.token === "string" ? options.token.trim() : "";
  const secret = typeof options.secret === "string" ? options.secret.trim() : "";
  if (!token) return { ok: false, errorCodes: ["missing-input-response"] };
  if (token.length > 2048) return { ok: false, errorCodes: ["invalid-input-response"] };
  if (!secret) return { ok: false, errorCodes: ["missing-input-secret"] };

  const form = new URLSearchParams({ secret, response: token });
  if (options.remoteIp) form.set("remoteip", options.remoteIp);

  const fetchImpl = options.fetch ?? globalThis.fetch.bind(globalThis);
  try {
    const response = await fetchImpl(SITEVERIFY_URL, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: form.toString(),
      signal: AbortSignal.timeout(options.timeoutMs ?? DEFAULT_TIMEOUT_MS),
    });
    if (!response.ok) {
      return { ok: false, errorCodes: [`http-${response.status}`] };
    }
    const result = /** @type {{ success?: boolean, action?: string, hostname?: string, "error-codes"?: string[] }} */ (
      await response.json()
    );
    if (!result.success) {
      return { ok: false, errorCodes: Array.isArray(result["error-codes"]) ? result["error-codes"] : ["verification-failed"] };
    }
    if (options.expectedAction && result.action !== options.expectedAction) {
      return { ok: false, errorCodes: ["action-mismatch"] };
    }
    if (options.expectedHostname && result.hostname?.toLowerCase() !== options.expectedHostname.toLowerCase()) {
      return { ok: false, errorCodes: ["hostname-mismatch"] };
    }
    return { ok: true, errorCodes: [] };
  } catch {
    return { ok: false, errorCodes: ["siteverify-error"] };
  }
}
