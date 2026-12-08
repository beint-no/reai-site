# `reai/` — Shared Libraries & Linter

Everything inside `reai/` is shared across ReAI websites, storefronts, templates, and ReAI Apps. Everything outside `reai/` (`demo/`, `starter/`, `tools/`) is local to this repository.

## Structure

- `reai/client/`: typed ESM client for `/site/v1/*` (`index.mjs` + generated `site-api.d.ts`). Regenerate declarations from the live OpenAPI document with `npm run generate:site-api`.
- `reai/sdk/`: zero-dependency composable runtime helpers (`index.mjs` barrel + `manifest.json` SHA-256 integrity manifest):
  - `reai/sdk/worker/`: dual-API client factory (`createReaiClients`), Public API client (`/api/*`), tenant-isolated `caches.default`, security headers & redirects, response/asset builders, auto-escaping `html\`...\`` & JSON-LD/sitemap helpers, checkout/Turnstile/analytics guards, and static-site Worker factory.
  - `reai/sdk/shared/`: zero-dependency runtime helpers usable in both Workers and browsers (`searchItems`, `searchCatalog`, Nordic text normalization & typo tolerance).
  - `reai/sdk/browser/`: XSS-safe DOM builders (`el`/`mount`/`clear`), selector-free storefront analytics, and Turnstile widget loader.
- `reai/lint/`: single zero-dependency Go linter (`reai-site-lint`), distributed as prebuilt static binaries on GitHub Releases (`lint-v*`). See [reai/lint/README.md](lint/README.md).

## Canonical Worker Bindings

| Binding | Type | Purpose |
| --- | --- | --- |
| `REAI_API_BASE_URL` | `var` | ReAI origin (`https://app.reai.no`) |
| `REAI_SITE_CREDENTIAL` | `secret` | Site API (`/site/v1/*`): catalog, live stock, checkout, newsletter, analytics |
| `REAI_API_TOKEN` | `secret` | Optional Public API (`/api/*`): subscriptions, invoices, bookings, customer portals (provisioned with zero scopes by default on managed storefronts) |
| `REAI_TENANT_ID` | `var` | Optional `X-Tenant-Id` header for multi-tenant Public API tokens |

```js
import { createReaiClients } from "./reai/sdk/index.mjs";

const { site, publicApi } = createReaiClients(env);
```

## Distribution (GitHub Releases)

Releases tagged `sdk-vX.Y.Z` publish a SHA-256-verified `reai-site-sdk-vX.Y.Z.tar.gz` archive containing `reai/client/` and `reai/sdk/` (with `reai/sdk/manifest.json`):

```sh
# Build SDK release archive:
npm run build:sdk-release

# Install or upgrade a site repo (SHA-256 verified):
node tools/sync-sdk.mjs --version X.Y.Z --dir /path/to/site
```

Never edit vendored files inside `reai/` per site (`sdk/manifest-integrity` verifies SHA-256 checksums against `reai/sdk/manifest.json`). Upstream improvements here and release a new tag.
