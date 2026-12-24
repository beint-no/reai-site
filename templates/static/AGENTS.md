# ReAI Static Site

Standalone Cloudflare Worker site seeded from `beint-no/reai-site` (`static`).

## Workflow

- Install [Wrangler](https://developers.cloudflare.com/workers/wrangler/) once with `npm install --global wrangler@latest`, then run `npm run dev` to preview locally; run `npm run check` before publishing.
- Never edit vendored files inside `reai/` directly—upgrade with `npm run sync:sdk`.
- Serve static pages through `createStaticSiteWorker` in `src/worker.js` (handles canonical redirects, HSTS/CSP, `*.workers.dev` `noindex`, and optional `POST /api/newsletter`).
- Use native Cloudflare Workers Static Assets for redirects (`public/_redirects`), asset headers (`public/_headers`), custom 404s (`not_found_handling: "404-page"`), and selective `run_worker_first` exclusions for `/images/*`, `/fonts/*`, and `/assets/*`.

## Database

If the site needs to store data, create its database on the website's page in ReAI. The Worker then has it as `env.DB`, and SQL files in `migrations/` run when `main` is deployed. See [Database](https://github.com/beint-no/reai-site/blob/main/docs/cloudflare-deployment.md#database).

Guide: https://github.com/beint-no/reai-site
