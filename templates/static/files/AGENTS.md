# ReAI Static Site

Standalone Cloudflare Worker static/service site seeded from `beint-no/reai-site` (`static`).

## Local workflow & checks

- Run `npm ci`, then `npm run dev` to preview locally.
- Run `npm run check` before publishing (`reai-site-lint`, Worker & SDK tests, and `wrangler deploy --dry-run`).
- Never edit vendored files inside `reai/` directly—upgrade with `npm run sync:sdk`.
- Static assets live under `public/` and are served through `createStaticSiteWorker` in `src/worker.js` with canonical redirects, HSTS/CSP security headers, `*.workers.dev` `noindex`, and optional `POST /api/newsletter` support via ReAI Site API.

Guide: https://github.com/beint-no/reai-site
