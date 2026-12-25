# ReAI Site

Open-source platform for ReAI websites and storefronts: shared `reai/` libraries and linter, standalone templates, and the live demo at [nettbutikk.reai.no](https://nettbutikk.reai.no).

## Structure

- `reai/`: shared across all repos (`reai/client/` Site API client, `reai/sdk/` Worker + browser runtime helpers, `reai/lint/` Go linter). See [reai/README.md](reai/README.md).
- `templates/`: standalone starters (`storefront/`, `static/`, `app/`, `shared/`) with `template.json` manifests for `npm run export` and managed provisioning.
- `demo/`: live demo Worker (`nettbutikk.reai.no`), showcases, and offline fixtures.
- `.github/workflows/build-storefront.yml`: shared build workflow pinned by commit per managed site (test on a preview-only site before bumping pins).
- `docs/`: integration guides.
- `tools/`: repo-local scripts (lint/SDK runners, release builders, starter exporter, AgentsAPI checks).

## Local workflow

```sh
npm ci
npm run demo                                            # offline preview; checkout disabled
npm run dev                                             # local Worker with ignored .dev.vars
npm run check                                           # lint, typecheck, tests, docs, bundle dry-run, AgentsAPI
npm run export -- storefront /absolute/path/to/new-repo # or: static | app
```

## Boundaries

- **ReAI owns commerce data**: never fall back to local fixtures on upstream errors in deployed code.
- **Credentials stay server-side**: keep `REAI_SITE_CREDENTIAL` and `REAI_API_TOKEN` in Worker secrets (or ignored `.dev.vars`), never committed.
- **Demo assets stay in `demo/`**: `demo/public/assets/` is excluded from starter exports.
- **Checkout safety**: `nettbutikk.reai.no` runs live Adyen payments—never charge a real card or submit unpaid invoice orders; return redirects do not prove payment.
- **CI**: PRs run linter tests and `npm run check` (see [deployment options](docs/cloudflare-deployment.md)). Verified low-risk SDK bumps in consumer repos may push directly to an up-to-date `main` after running consumer checks.

## Guides

[Quickstart](docs/quickstart.md) · [Concepts](docs/concepts.md) · [Authentication](docs/authentication.md) · [Catalog & images](docs/catalog-and-images.md) · [Checkout](docs/checkout.md) · [Markets & localization](docs/markets-and-localization.md) · [Site management API](docs/management.md) · [SEO migration](docs/seo-migration.md) (read before replacing any site, even on the same domain) · [Cloudflare deployment](docs/cloudflare-deployment.md) · [Troubleshooting](docs/troubleshooting.md) · [Shared libraries (`reai/`)](reai/README.md) · [`reai-site-lint`](reai/lint/README.md)

AgentsAPI: [Site delivery](https://app.reai.no/agentsapi/site/ui) · [Public management](https://app.reai.no/agentsapi/public/ui)
