# Site management API

Site administration uses the [Public API (`/api/sites/*`)](https://app.reai.no/agentsapi/public/ui) with authorized tenant authentication—not the Site delivery credential.

## Setup sequence

1. Choose the hosting model before creating the Site.
   - For independent hosting, create the record with `POST /api/sites`. Set `activeDomain` and `previewDomain` at creation or update them with `PATCH /api/sites/{siteId}`.
   - For managed hosting, use `POST /api/sites/storefront` and check provisioning with `GET /api/sites/{siteId}/storefront`. Once ready, connect a company-owned domain using ReAI-managed Cloudflare DNS with `PUT /api/sites/{siteId}/domain` and a `domain` field. Disconnect it with `DELETE /api/sites/{siteId}/domain`. The Site PATCH endpoint rejects changes to a managed active domain.
2. Enable and configure commerce (`/api/sites/{siteId}/commerce`), markets, shipping/pickup methods, parcel defaults, discounts, and optional B2B sales.
3. Optionally set a per-Site checkout logo (`GET`/`PUT`/`DELETE /api/sites/{siteId}/checkout-logo`, JPEG/PNG ≤ 2 MiB normalized to PNG) to brand hosted checkout and the final payment page independently of the company logo used on invoices and sales documents (falls back to `/api/company-settings/logo` when unset).
4. Publish selected catalog products to the Site (`/api/sites/{siteId}/products`) and organize ordered collections (`/api/sites/{siteId}/commerce/collections`).
5. Manage topic-based newsletter lists (`/api/email-marketing/lists`) when a storefront offers multiple signup lists.
6. Issue a Site credential (`POST /api/sites/{siteId}/credentials`) and bind it as `REAI_SITE_CREDENTIAL` on the storefront Worker.
7. If the Worker also calls tenant Public API routes (`/api/*`), mint a least-privilege token via ReAI Settings or `POST /api/access-tokens` (human owner/admin/accountant session only) and bind it as `REAI_API_TOKEN`.

One tenant can run multiple Sites sharing one underlying product catalog while keeping per-Site publications, handles, collections, markets, shipping, checkout logos, and credentials independent.
