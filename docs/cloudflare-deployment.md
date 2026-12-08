# Cloudflare deployment

Sites run on Cloudflare Workers with Static Assets.

## Deploying

1. Register the Worker's custom domain and preview domain on the Site in ReAI.
2. Set secrets interactively (never commit secrets or pass them as CLI arguments):

```sh
npx wrangler secret put REAI_SITE_CREDENTIAL
npm run deploy
```

`wrangler.jsonc` `routes` with `custom_domain: true` manages DNS and TLS automatically on Cloudflare. Always verify HTTPS, `www -> apex` redirects, security headers (`HSTS`, `nosniff`, `CSP`), and `X-Robots-Tag: noindex, nofollow` on `*.workers.dev` preview URLs.

## Local & PR previews

- **Local preview**: `npm run preview:deploy -- <name>` / `npm run preview:remove -- <name>` (requires `CLOUDFLARE_ACCOUNT_ID` and a read-only `PREVIEW` credential via `REAI_PREVIEW_CREDENTIAL_FILE` or `REAI_PREVIEW_CREDENTIAL`).
- **Manual PR previews**: GitHub Actions workflows run only on manual dispatch. Dispatch the preview workflow with the PR number to publish/refresh, and dispatch again after closing the PR to clean up. Previews are always `noindex` and read-only.
