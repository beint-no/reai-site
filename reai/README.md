# `reai/` — Shared Libraries & Linter

Everything inside `reai/` is shared across ReAI websites, storefronts, templates, and ReAI Apps. Everything outside `reai/` (`demo/`, `templates/`, `tools/`) is local to this repository.

## Structure

- `reai/client/`: typed ESM client for `/site/v1/*` (`index.mjs` + generated `site-api.d.ts`). Method documentation, body types and success types come from the [Site AgentsAPI catalog](https://app.reai.no/agentsapi/site/catalog).
- `reai/sdk/`: zero-dependency composable runtime helpers (`index.mjs` barrel + `manifest.json` SHA-256 integrity manifest):
  - `reai/sdk/worker/`: dual-API client factory (`createReaiClients`), Public API client (`/api/*`), tenant-isolated `caches.default`, security headers & redirects, response/asset builders, auto-escaping `html\`...\`` & JSON-LD/sitemap helpers, checkout/Turnstile/analytics guards, and static-site Worker factory.
  - `reai/sdk/shared/`: zero-dependency runtime helpers usable in both Workers and browsers (`searchItems`, `searchCatalog`, Nordic text normalization & typo tolerance).
  - `reai/sdk/browser/`: XSS-safe DOM builders (`el`/`mount`/`clear`), selector-free storefront analytics, and Turnstile widget loader.
- `reai/lint/`: single zero-dependency Go linter (`reai-site-lint`), distributed as prebuilt static binaries on GitHub Releases (`v*`). See [reai/lint/README.md](lint/README.md).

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

## Site contract

Use `productReviews(handle, { cursor, pageSize })` and `customerGiftCards(sessionToken, { cursor, pageSize })`. Omit the cursor on the first request. Pass the returned `nextCursor` unchanged until absent, keeping the same page size and context. Reviews also return `previousCursor` for newer reviews. Never cache gift cards or put session tokens in query strings.

To show a signed-in customer their own prices, overlay `customerPrices(sessionToken, context)` on the shared catalog and pass the same `sessionToken` as the last argument to `cartQuote` and `createCheckoutSession`, so the cart charges the prices shown. The customer must have signed in by email link. Never cache these prices across customers.

Read method documentation in your editor or directly in `reai/client/index.mjs`. Check preconditions, effects and retries before writes. Missing guidance means unknown. Inspect `result.response.status` before parsing JSON. Read PDFs with `result.response.arrayBuffer()`.

In this repository, run `npm run generate:site-api` and then `npm run build:sdk-release` to refresh declarations, method documentation and the integrity manifest. The generator exercises the wrappers with a fake transport. It never invokes a live checkout or sends email. Keep the transport and non-body parameter tags handwritten.

In a consumer, run `node reai/client/contract.mjs` to compare the installed declarations with production. Update via the released SDK when the contract changes. The Node checker stays outside the Worker bundle. Set `REAI_SITE_AGENTSAPI_URL` to check a local Site catalog.

## Distribution (GitHub Releases)

Releases tagged `vX.Y.Z` publish a SHA-256-verified `reai-site-sdk-vX.Y.Z.tar.gz` archive containing `reai/client/` and `reai/sdk/` (with `reai/sdk/manifest.json`):

```sh
# Build SDK release archive:
npm run build:sdk-release

# Install or upgrade a site repo (SHA-256 verified):
node tools/sync-sdk.mjs --version X.Y.Z --dir /path/to/site
```

Never edit vendored files inside `reai/` per site (`sdk/manifest-integrity` verifies SHA-256 checksums against `reai/sdk/manifest.json`). Upstream improvements here and release a new tag.
