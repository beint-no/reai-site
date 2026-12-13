# ReAI App

Standalone Cloudflare Worker app seeded from `beint-no/reai-site` (`app`) with ReAI Site API + ReAI Public API support.

## Local workflow & checks

- Run `npm ci`, then `npm run dev` to preview locally (copy `.dev.vars.example` to ignored `.dev.vars` for local secrets).
- Run `npm run check` before publishing (`reai-site-lint`, Worker & SDK tests, and `wrangler deploy --dry-run`).
- Never edit vendored files inside `reai/` directly—upgrade with `npm run sync:sdk`.

## Security invariants

- Keep `REAI_API_TOKEN` strictly in Worker secrets; never send it to the browser or commit it.
- Never cache `/api/*` responses in `caches.default`; always return `Cache-Control: no-store`.
- Gate every `/api/app/*` route behind Worker-side authentication, and verify inbound ReAI webhooks via `verifyWebhookHmac`.
- Grant only the minimum Public API scopes required in ReAI Settings (`https://app.reai.no/agentsapi/public/ui`).

Guide: https://github.com/beint-no/reai-site
