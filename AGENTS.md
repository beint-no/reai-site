# ReAI Site

Open-source platform repository for building websites and storefronts on ReAI: the shared `reai/` libraries and linter, the standalone storefront starter, and the live demo at [nettbutikk.reai.no](https://nettbutikk.reai.no).

## Structure

- `reai/`: **everything shared across repositories** (`reai/client/` Site API client, `reai/sdk/` Worker + browser runtime helpers, `reai/lint/` zero-dependency Go linter). See [reai/README.md](reai/README.md).
- `templates/`: all standalone site templates (`storefront/`, `static/`, `app/`, plus `shared/` config), each with its own declarative `template.json` manifest used by both `npm run export` and ReAI's managed site provisioner.
- `demo/`: live demo Worker (`nettbutikk.reai.no`), showcases, and offline seed fixtures.
- `.github/workflows/build-storefront.yml`: the build every ReAI-managed site calls. Sites pin it to a commit, so a change reaches a site only when its pin is updated. Update a preview-only site first.
- `docs/`: focused integration guides for humans and agents.
- `tools/`: repository-local scripts (lint/SDK runners, release builders, starter exporter, AgentsAPI checks).

## Local workflow for this repository

```sh
npm ci
npm run demo     # offline preview with fictional fixtures; checkout disabled
npm run dev      # local Worker using ignored .dev.vars
npm run check    # lint, typecheck, tests, docs, dry-run bundle, AgentsAPI check
npm run export -- storefront /absolute/path/to/new-repo  # or: static | app
```

## Boundaries

- **ReAI owns commerce data**: products, prices, translations, images, collections, availability, and checkout live in ReAI. Deployed code never falls back to local fixtures on upstream errors.
- **Credentials stay server-side**: keep `REAI_SITE_CREDENTIAL` and `REAI_API_TOKEN` in Cloudflare Worker secrets (or ignored `.dev.vars` locally). Never commit tokens or customer data.
- **Demo assets are not template assets**: demo photography in `demo/public/assets/` is demo-only and excluded from starter exports.
- **Checkout safety**: live checkout on `nettbutikk.reai.no` uses real Adyen LIVE payments—never charge a real card or submit unpaid invoice orders to test UI. Return redirects never prove payment.
- **GitHub Actions**: This repository uses manual dispatch. For a customer site, check its own `package.json` and workflows. See [deployment options](docs/cloudflare-deployment.md).
- For a verified, low-risk SDK-only bump in a consumer repo, push directly to an up-to-date `main` where allowed. Run the consumer checks first. If a PR is needed, discard its Worker previews after merge and verify the active deployment is unchanged.

## Guides

- [Quickstart](docs/quickstart.md)
- [How ReAI Sites work](docs/concepts.md)
- [Authentication & Worker bindings](docs/authentication.md)
- [Catalog, images & availability](docs/catalog-and-images.md)
- [Checkout, shipping & B2B/EHF](docs/checkout.md)
- [Markets & localization](docs/markets-and-localization.md)
- [Site management API](docs/management.md)
- [SEO migration](docs/seo-migration.md) — follow before replacing an existing site, including moves that keep the same domain.
- [Cloudflare deployment](docs/cloudflare-deployment.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Shared libraries (`reai/`)](reai/README.md) · [`reai-site-lint`](reai/lint/README.md)

AgentsAPI explorers: [Site delivery API](https://app.reai.no/agentsapi/site/ui) · [Public management API](https://app.reai.no/agentsapi/public/ui)
