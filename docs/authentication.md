# Authentication & Worker bindings

ReAI storefronts use two strictly separated, server-side bearer token tiers—never exposed to browser JS, HTML, query strings, or Git.

## Canonical Worker bindings

| Binding | Type | Purpose |
| --- | --- | --- |
| `REAI_API_BASE_URL` | `var` | ReAI origin (`https://app.reai.no`) |
| `REAI_SITE_CREDENTIAL` | `secret` | Site delivery API (`/site/v1/*`): catalog, live stock, checkout, newsletter, analytics |
| `REAI_API_TOKEN` | `secret` | Optional tenant Public API (`/api/*`): subscriptions, invoices, bookings, customer portals (provisioned with zero scopes by default on managed storefronts—grant only needed scopes in ReAI Settings) |
| `REAI_TENANT_ID` | `var` | Optional explicit `X-Tenant-Id` header for multi-tenant Public API tokens |
| `REAI_CANONICAL_HOST` | `var` | Primary active custom domain injected by managed storefront deploys for canonical `www` → apex redirects and URLs |
| `REAI_CANONICAL_HOSTS` | `var` | Comma-separated list of active canonical domains (primary domain plus any per-market domains) injected by managed storefront deploys |

Set secrets via Wrangler's prompt (or ignored `.dev.vars` locally):

```sh
wrangler secret put REAI_SITE_CREDENTIAL
```

## Site credential environments & rotation

- `LIVE` credentials have full Site API delivery access; `PREVIEW` credentials can be `readOnly` (catalog/availability only, no checkout or form writes).
- A preview URL or `PREVIEW` credential does **not** switch a tenant's Adyen account into TEST mode.
- Rotate and revoke Site credentials via `/api/sites/{siteId}/credentials` (see [Site management](management.md)). Revoking a Git collaborator does not revoke a token they already copied.
- Mint, update, or revoke scoped tenant Public API tokens (`REAI_API_TOKEN`) in ReAI Settings or via `/api/access-tokens` (restricted to tenant owners, admins, and accountants; machine API keys cannot create or edit tokens).
- Never cache `/api/*` responses in `caches.default`, and gate every Public API route behind Worker-side authentication/authorization.
