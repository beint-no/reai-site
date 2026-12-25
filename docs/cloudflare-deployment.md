# Cloudflare deployment

Sites run on Cloudflare Workers with Static Assets. Before switching an existing domain, complete the [SEO migration checklist](seo-migration.md) and verify the production hostname separately from the preview.

## Native static asset primitives

Prefer Cloudflare Workers Static Assets features over hand-rolled Worker glue:

- **`public/_redirects`**: declare static and legacy 301/302 redirects here rather than in Worker Maps (evaluated natively by `env.ASSETS.fetch(request)`).
- **`public/_headers`**: set `Cache-Control` and `X-Content-Type-Options: nosniff` for images and fonts (`/images/*`, `/fonts/*`). See [Caching](#caching).
- **`not_found_handling: "404-page"`**: serve `public/404.html` automatically on misses.
- **Selective `run_worker_first`**: exclude immutable media/fonts (`["/*", "!/images/*", "!/fonts/*", "!/assets/*"]`) so they serve from the static CDN without invoking the Worker while HTML, redirects, and `/robots.txt` still receive HSTS, CSP, canonical redirects, and `*.workers.dev` `noindex` via `createStaticSiteWorker`.
- **Cron triggers**: declare `triggers.crons` (5-field schedules with a matching `scheduled()` handler) in `wrangler.jsonc`. ReAI-managed sites do not run cron triggers.

## Caching

Cloudflare keeps every static file close to the visitor and replaces it on deploy. `Cache-Control` only decides how long the visitor's **browser** uses its own copy:

| What | `Cache-Control` | Why |
|---|---|---|
| CSS, JavaScript and pages stored as files | `public, max-age=0, must-revalidate` | Cloudflare's default. The browser keeps the file but asks before using it, so a deploy shows at once and a page never meets the wrong styling. An unchanged file is not sent again. |
| CSS and JavaScript with a content hash in the file name, such as `app.4f2a9c1e.js` | `public, max-age=31536000, immutable` | A new version gets a new name. |
| Fonts | `public, max-age=31536000, immutable` | They do not change. Give a changed font a new name. |
| Images | `public, max-age=86400, stale-while-revalidate=604800` | A replaced image can take a day or more to show. |
| Pages the Worker builds from the catalog | `public, max-age=60, stale-while-revalidate=300` | They have no `ETag`, so asking again means building the page again. |
| Cart, checkout, account and anything personal | `no-store` | |

So do not set `Cache-Control` for CSS, JavaScript and stored pages, and do not add version numbers such as `?v=12`. A version number is easy to forget, a module loaded under two versions runs twice, and during a deploy the new address can still return the old file. In a Worker, `createStaticSiteWorker`, `withAssetHeaders` and `handlePublicAssetRoutes` from the SDK follow this table, and `assetCacheControl(pathname, otherFiles)` does the same for your own code. The linter checks `_headers` and version numbers, and `-live` checks what the live sites answer.

## Fetching the next page early

When a visitor hovers over or taps a link, the browser can fetch that page before it is opened. Static sites do this automatically. In other Workers, wrap the exported Worker: `export default withLinkPrefetch({ async fetch(request, env, ctx) { … } })`. It works in Chrome and in Safari from 27.3.

A `GET` link must therefore never change anything. Cart, checkout, order, account, admin and search pages, and links that contain `logout`, are left out. Add `data-no-prefetch` to other links that do something when opened, such as a link that saves the chosen market in a cookie. Scripts on the page do not run early, so visits are not counted twice.

## ReAI-managed sites

`.github/workflows/deploy.yml` in the site repository calls the shared [`build-storefront.yml`](../.github/workflows/build-storefront.yml). It reads `wrangler.jsonc`, runs `build.command`, bundles the Worker with [sky](https://github.com/beint-no/sky), runs the site's tests with `node --test`, and waits until ReAI has deployed the result.

- **A push to `main`** goes live.
- **A pull request** becomes an unpublished version of the same Worker at `https://pr-<number>-<worker>.respiro.workers.dev`, linked from the pull request. The live site is untouched. The preview uses the live credential, bindings and database, so checkout works and **a payment there is real**. Database migrations run only on `main`.

Set the site's own variables in `wrangler.jsonc`. ReAI provides the Worker name, credential, API address, canonical host, rate limit, databases and custom domains. Manage custom domains in ReAI.

A site can send email with a `send_email` binding. Its `destination_address` must be on the domain of the site.

### Database

A managed site can have one database, a [Cloudflare D1](https://developers.cloudflare.com/d1/) (SQLite) database stored in the EU. You do not need Cloudflare access:

1. Click **Create database** on the website's page in ReAI, or call `PUT /api/sites/{siteId}/storefront/database`. ReAI creates it and redeploys the site.
2. Use `env.DB` in the Worker, such as `await env.DB.prepare('INSERT INTO signups (email) VALUES (?)').bind(email).run()`.
3. Put tables in numbered SQL files in `migrations/` at the repository root, such as `migrations/0001_signups.sql`. New files run once, in name order, before the new version goes live. Never edit a file that has run on `main`.

For local development, add the binding to `wrangler.jsonc` and create the tables in a local database. Keep the placeholder ID, because ReAI uses the real database when it deploys:

```jsonc
"d1_databases": [{
  "binding": "DB",
  "database_name": "site",
  "database_id": "00000000-0000-0000-0000-000000000000"
}]
```

```sh
wrangler d1 migrations apply DB --local
```

A pull request preview reads and writes the live database but does not run migrations. Merge a new table or column first, then the code that uses it. That order also keeps the live site working while it updates.

## Sites in the customer's own Cloudflare account

These use the same shared build and `.github/workflows/deploy.yml`, with one extra setting:

```yaml
    with:
      directory: sites/example
      token_environment: production
```

- `token_environment` names a GitHub environment that only `main` may use and that holds `CLOUDFLARE_API_TOKEN` for the customer's account. Set `account_id` in `wrangler.jsonc`.
- **A push to `main`** runs new database migrations and goes live. The deploy uses every setting in `wrangler.jsonc`, including routes, cron triggers and email.
- **A pull request** is built and tested, but gets no URL.

## Deploying independently

1. Register the Worker's custom domain and preview domain on the Site in ReAI.
2. Set secrets interactively (never commit secrets or pass them as CLI arguments):

```sh
wrangler secret put REAI_SITE_CREDENTIAL
npm run deploy
```

`wrangler.jsonc` `routes` with `custom_domain: true` manages DNS and TLS automatically on Cloudflare. Always verify HTTPS, `www -> apex` redirects, security headers (`HSTS`, `nosniff`, `CSP`), and `X-Robots-Tag: noindex, nofollow` on `*.workers.dev` preview URLs.

## Local preview

Run `npm run dev` in the site repository. It uses the Wrangler on your machine, which no repository pins. Install or update it with `npm install --global wrangler@latest`. ReAI-managed sites build and deploy without it.
