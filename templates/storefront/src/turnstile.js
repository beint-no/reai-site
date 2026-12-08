import { verifyTurnstileToken } from "../../../reai/sdk/worker/turnstile.mjs";

/**
 * Signup forms email whatever address is typed, so bots use them for
 * subscription bombing, which damages the shared sending reputation. With the
 * Worker secret TURNSTILE_SECRET_KEY set, a signup needs a Cloudflare Turnstile
 * token issued for this hostname and form action. Verification fails closed.
 * @param {Request} request
 * @param {string | undefined} secret
 * @param {unknown} token
 * @param {string} action
 */
export async function humanCheckFailed(request, secret, token, action) {
  if (!secret) return false;
  if (typeof token !== "string" || !token || token.length > 2048) return true;
  const result = await verifyTurnstileToken({
    token,
    secret,
    remoteIp: request.headers.get("CF-Connecting-IP"),
    expectedHostname: new URL(request.url).hostname,
    expectedAction: action,
  });
  return !result.ok;
}
