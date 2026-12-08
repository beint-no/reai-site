# Static / Service Site Starter

Minimal Cloudflare Workers Assets template for brochure, clinic, restaurant, and service websites on ReAI that do not need an e-commerce catalog or checkout.

- Built on `createStaticSiteWorker` from `@reai/site-sdk` (canonical redirects, `*.workers.dev` `noindex` + `robots.txt`, HSTS, CSP, asset vs HTML cache control).
- Optional server-side `POST /api/newsletter` proxy to ReAI Site API (`REAI_SITE_CREDENTIAL`) — works even when commerce is not enabled on the Site.
- Set `CANONICAL_HOST` in `src/worker.js` when connecting a production custom domain.
