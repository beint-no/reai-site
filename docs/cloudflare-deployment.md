# Cloudflare deployment

Sites run on Cloudflare Workers with Static Assets. Before switching an existing domain, complete the [SEO migration checklist](seo-migration.md) and verify the production hostname separately from the preview.

## Native static asset primitives

Prefer Cloudflare Workers Static Assets features over hand-rolled Worker glue:

- **`public/_redirects`**: declare static and legacy 301/302 redirects here rather than in Worker Maps (evaluated natively by `env.ASSETS.fetch(request)`).
- **`public/_headers`**: set `Cache-Control` and `X-Content-Type-Options: nosniff` on static asset prefixes (`/images/*`, `/fonts/*`, `/assets/*`).
- **`not_found_handling: "404-page"`**: serve `public/404.html` automatically on misses.
- **Selective `run_worker_first`**: exclude immutable media/fonts (`["/*", "!/images/*", "!/fonts/*", "!/assets/*"]`) so they serve from the static CDN without invoking the Worker while HTML, redirects, and `/robots.txt` still receive HSTS, CSP, canonical redirects, and `*.workers.dev` `noindex` via `createStaticSiteWorker`.
- **D1 & Cron triggers**: declare `d1_databases` (valid binding, `database_name`, and UUID `database_id`) and `triggers.crons` (5-field schedules with a matching `scheduled()` handler) in `wrangler.jsonc`; both are validated at build time by `reai-site-lint`.

## ReAI-managed sites

Pushing or merging to `main` triggers `.github/workflows/deploy.yml` in the site repository. It calls the shared [`build-storefront.yml`](../.github/workflows/build-storefront.yml), which bundles the Worker with [sky](https://github.com/beint-no/sky). ReAI provisions the Worker and its bindings. Manage custom domains in ReAI.

## Deploying independently

1. Register the Worker's custom domain and preview domain on the Site in ReAI.
2. Set secrets interactively (never commit secrets or pass them as CLI arguments):

```sh
npx wrangler secret put REAI_SITE_CREDENTIAL
npm run deploy
```

`wrangler.jsonc` `routes` with `custom_domain: true` manages DNS and TLS automatically on Cloudflare. Always verify HTTPS, `www -> apex` redirects, security headers (`HSTS`, `nosniff`, `CSP`), and `X-Robots-Tag: noindex, nofollow` on `*.workers.dev` preview URLs.

## Local & PR previews

- **Local preview**: Run `npm run dev` in the site repository.
- **Cloudflare preview**: `npm run preview:deploy -- <name>` / `npm run preview:remove -- <name>` (requires `CLOUDFLARE_ACCOUNT_ID` and a read-only `PREVIEW` credential via `REAI_PREVIEW_CREDENTIAL_FILE` or `REAI_PREVIEW_CREDENTIAL`).
- **Manual PR previews**: Dispatch the preview workflow with the PR number to publish/refresh, and dispatch again after closing the PR to clean up. Previews are always `noindex` and read-only.
