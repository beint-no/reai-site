# ReAI Storefront

Standalone Cloudflare Worker storefront seeded from `beint-no/reai-site` (`storefront`).

## Local workflow & checks

Run `npm ci`, then `npm run dev` to preview locally right away:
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

On ReAI-managed sites, pushing or merging to `main` automatically builds and deploys via `.github/workflows/deploy.yml`. For independent repos or manual previews, use `npm run deploy:local`, `npm run preview:deploy -- <name>`, and `npm run preview:remove -- <name>` (with `--dry-run` to verify), or dispatch the PR preview workflow manually. Previews are always read-only and `noindex`.

Guide: https://github.com/beint-no/reai-site
