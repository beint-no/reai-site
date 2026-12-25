# `reai/` — Shared Libraries & Linter

Everything under `reai/` is shared across ReAI sites, templates, and ReAI Apps (`demo/`, `templates/`, `tools/` are repo-local).

## Structure

- `reai/client/`: typed ESM client for `/site/v1/*` (`index.mjs` + generated `site-api.d.ts`, sourced from the [Site AgentsAPI catalog](https://app.reai.no/agentsapi/site/catalog)).
- `reai/sdk/`: zero-dependency helpers (`index.mjs` barrel + `manifest.json` SHA-256 manifest):
  - `worker/`: `createReaiClients`, Public API client (`/api/*`), tenant-isolated `caches.default`, security headers/redirects, response/asset builders, auto-escaping `html\`...\``, JSON-LD/sitemap helpers, checkout/Turnstile/analytics guards, static-site Worker factory.
  - `shared/`: Worker + browser helpers (`searchItems`, `searchCatalog`, Nordic normalization & typo tolerance).
  - `browser/`: XSS-safe DOM builders (`el`/`mount`/`clear`), selector-free analytics, Turnstile loader.
- `reai/lint/`: Go linter (`reai-site-lint`), distributed as prebuilt static binaries on GitHub Releases (`v*`). See [reai/lint/README.md](lint/README.md).

## Canonical Worker Bindings

| Binding | Type | Purpose |
| --- | --- | --- |
| `REAI_API_BASE_URL` | `var` | ReAI origin (`https://app.reai.no`) |
| `REAI_SITE_CREDENTIAL` | `secret` | Site API (`/site/v1/*`): catalog, stock, checkout, newsletter, analytics |
| `REAI_API_TOKEN` | `secret` | Optional Public API (`/api/*`): subscriptions, invoices, bookings, portals (zero scopes by default) |
| `REAI_TENANT_ID` | `var` | Optional `X-Tenant-Id` for multi-tenant Public API tokens |

```js
import { createReaiClients } from "./reai/sdk/index.mjs";
const { site, publicApi } = createReaiClients(env);
```

## Site contract

- Pagination: call `productReviews(handle, { cursor, pageSize })` and `customerGiftCards(sessionToken, { cursor, pageSize })` without `cursor` first, then pass `nextCursor` unchanged with the same `pageSize`/context until absent (`productReviews` also returns `previousCursor`). Never cache gift cards or put session tokens in query strings.
- Customer pricing: require email-link sign-in, overlay `customerPrices(sessionToken, context)` on the shared catalog, and pass the same `sessionToken` as the last argument to `cartQuote` and `createCheckoutSession`. Never cache per-customer prices across customers.
- Client usage: read method JSDoc in `reai/client/index.mjs`; check preconditions, effects, and retries before writes (missing guidance = unknown); check `result.response.status` before parsing JSON; read PDFs via `result.response.arrayBuffer()`.
- Updating declarations: run `npm run generate:site-api && npm run build:sdk-release` (uses a fake transport—never triggers live checkout/email; keep transport and non-body param tags handwritten).
- Consumer contract check: run `node reai/client/contract.mjs` (outside the Worker bundle; override origin with `REAI_SITE_AGENTSAPI_URL`), and upgrade via released SDK tags on drift.

## Distribution

GitHub Releases (`vX.Y.Z`) publish a SHA-256-verified `reai-site-sdk-vX.Y.Z.tar.gz` containing `reai/client/` and `reai/sdk/` (including `manifest.json`):

```sh
npm run build:sdk-release
node tools/sync-sdk.mjs --version X.Y.Z --dir /path/to/site
```

Never edit vendored `reai/` files in a consumer site (`sdk/manifest-integrity` enforces `manifest.json` checksums); upstream changes here and release a new tag.
