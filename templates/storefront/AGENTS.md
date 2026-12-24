# ReAI Storefront

Standalone Cloudflare Worker storefront seeded from `beint-no/reai-site` (`storefront`).

## Local workflow & checks

Install [Wrangler](https://developers.cloudflare.com/workers/wrangler/) once with `npm install --global wrangler@latest`, then run `npm run dev` to preview locally right away:
- Without `.dev.vars`, `npm run dev` automatically starts a built-in local mock Site API so you can develop and test routes immediately with zero credentials (`PORT=8788 npm run dev` or `npm run dev:mock` also work).
- To preview your real ReAI store catalog locally, copy `.dev.vars.example` to ignored `.dev.vars` and paste a read-only `PREVIEW` `REAI_SITE_CREDENTIAL`.
- Run `npm run check` before publishing (runs the pinned `reai-site-lint` Go binary via `tools/lint.mjs`, tests, offline rendered-HTML lint via `npm run check:rendered`, and `wrangler deploy --dry-run`). Run `npm run lint -- -links` to also verify external `https://` links.
- Never edit vendored files inside `reai/` directly—upgrade with `npm run sync:sdk` (auto-resolves the latest release on `beint-no/reai-site`, or pass `-- --version X.Y.Z` to pin).

Use SDK primitives from `reai/sdk/index.mjs` instead of ad-hoc boilerplate: `handlePublicAssetRoutes(request, env, routes)` for unauthenticated public assets before auth gates, `searchCatalog` / `searchItems` for Nordic/SKU/typo-tolerant search, `buildProductJsonLd` / `renderJsonLdScript` for XSS-safe schema.org JSON-LD, auto-escaping ``html`...` `` for Worker SSR markup, and `<template>`, `el()`/`mount()`, `createElement()`, `textContent`, and `replaceChildren()` instead of `innerHTML`.

## ReAI APIs (Site API + Public API)

`createReaiClients(env)` from `reai/sdk/index.mjs` shares `REAI_API_BASE_URL` (`https://app.reai.no`) across two strictly separated server-only tiers:

- **Site API (`/site/v1/*`, `REAI_SITE_CREDENTIAL`)**: storefront catalog, collections, filters, live stock, checkout, newsletter, and analytics. Safe to cache catalog/site reads with `createIsolatedSiteCache` (never cache live availability).
- **Public API (`/api/*`, `REAI_API_TOKEN`, optional)**: privileged tenant API for custom backend features (subscriptions, invoices, bookings, customer portals; see `https://app.reai.no/agentsapi/public/ui`). Provisioned with zero scopes by default on managed storefronts—grant only the scopes needed in ReAI Settings. Keep `REAI_API_TOKEN` strictly in the Worker, never cache `/api/*` in `caches.default`, and gate every Public API route behind Worker-side auth.

## Launch checklist

- Connect your domain on the Site in ReAI (apex domains automatically bind `www.` and 301-redirect to apex), and fill in merchant copy/policies in `src/store-content.js`.
- Configure a Cloudflare Turnstile widget for newsletter/stock forms (`turnstileSiteKey` in `src/store-content.js` + Worker secret `TURNSTILE_SECRET_KEY`, plus optional `NEWSLETTER_RATE_LIMIT`).
- Return redirects never prove payment or clear the cart; ReAI's order/payment state is authoritative.

## Deploy & previews

On ReAI-managed sites, every pull request gets its own URL, `https://pr-<number>-<worker>.respiro.workers.dev`, shown on the pull request. It is the same Worker with the live catalog, bindings and checkout, so paying there charges a real card. Merging to `main` puts the change live. For independent repos, use `npm run deploy`.

## Database

If the site needs to store data, create its database on the website's page in ReAI. The Worker then has it as `env.DB`, and SQL files in `migrations/` run when `main` is deployed. See [Database](https://github.com/beint-no/reai-site/blob/main/docs/cloudflare-deployment.md#database).

Guide: https://github.com/beint-no/reai-site
