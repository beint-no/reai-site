# ReAI App

Standalone Cloudflare Worker app seeded from `beint-no/reai-site` (`app`) with ReAI Site API + ReAI Public API support.

## Local workflow & checks

- Install [Wrangler](https://developers.cloudflare.com/workers/wrangler/) once with `npm install --global wrangler@latest`, then run `npm run dev` to preview locally (copy `.dev.vars.example` to ignored `.dev.vars` for local secrets).
- Run `npm run check` before publishing (`reai-site-lint`, Worker & SDK tests, and `wrangler deploy --dry-run`).
- Never edit vendored files inside `reai/` directly—upgrade with `npm run sync:sdk`.

## Security invariants

- Keep `REAI_API_TOKEN` strictly in Worker secrets; never send it to the browser or commit it.
- Never cache `/api/*` responses in `caches.default`; always return `Cache-Control: no-store`.
- Gate every `/api/app/*` route behind Worker-side authentication.
- ReAI sends no outbound webhooks. For hosted and merchant checkouts, call `site.checkoutSessionStatus(id)` on the server to confirm the outcome. A return redirect never proves payment.
- `POST /api/webhooks/reai` is an HMAC verification example for a sender you control. Keep signature verification if you adapt it.
- Grant only the minimum Public API scopes required in ReAI Settings (`https://app.reai.no/agentsapi/public/ui`).

## Database

If the site needs to store data, create its database on the website's page in ReAI. The Worker then has it as `env.DB`, and SQL files in `migrations/` run when `main` is deployed. See [Database](https://github.com/beint-no/reai-site/blob/main/docs/cloudflare-deployment.md#database).

Guide: https://github.com/beint-no/reai-site
