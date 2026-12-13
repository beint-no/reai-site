# How ReAI Sites work

A **Site** is a tenant-owned website identity. Commerce is optional—enabling it adds markets, product publications, collections, and checkout around that Site.

## Static websites vs. Site API websites

| Kind | Content / data owner | How updates go live |
| --- | --- | --- |
| Static website | HTML, copy, and assets in Git | Edit and deploy the Worker |
| Site API website | Git owns design & editorial copy; ReAI owns catalog, prices, availability, and checkout | Deploy design changes; manage products/prices in ReAI without redeploying |

## Three decoupled layers

1. **ReAI Site configuration**: identity, markets, publications, collections, and allowed checkout return domains.
2. **Website repository**: HTML/CSS/JS, Worker integration, and authored editorial content.
3. **Hosting**: Cloudflare Worker + Static Assets (or any HTTPS server).

Creating a repo does not publish products; updating prices or collections in ReAI updates the storefront without redeploying the site.

## API surfaces & trust boundaries

| Surface | Auth | Purpose |
| --- | --- | --- |
| `/site/v1/**` | Server-side `REAI_SITE_CREDENTIAL` | Public Site identity, catalog, collections, availability, checkout, newsletter, analytics |
| `/api/**` | Server-side `REAI_API_TOKEN` (scoped) | Tenant management & custom backend features (subscriptions, invoices, bookings, customers) |
| Browser | None (no ReAI secrets) | Renders pages, stores cart selection, calls same-origin Worker routes |

Delivery responses use opaque public UUIDs and never expose internal IDs, costs, margins, or warehouse quantities.

```mermaid
sequenceDiagram
  participant Shopper
  participant Worker
  participant ReAI
  Shopper->>Worker: GET /products/item
  Worker->>ReAI: GET /site/v1/commerce/storefront (Bearer REAI_SITE_CREDENTIAL)
  ReAI-->>Worker: Public catalog projection (ETag)
  Worker-->>Shopper: HTML + assets
  Shopper->>Worker: POST /checkout/start (variant UUIDs + quantities)
  Worker->>ReAI: POST /site/v1/commerce/checkout-sessions
  ReAI-->>Worker: Hosted checkout URL
  Worker-->>Shopper: Redirect to ReAI hosted checkout
```

Disabling a tenant's `onlineStoreEnabled` module blocks Site delivery while retaining Site data and allowing in-flight payments to settle.

Canonical contracts: [Site delivery API](https://app.reai.no/agentsapi/site/ui) · [Public management API](https://app.reai.no/agentsapi/public/ui)
