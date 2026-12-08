# Demo storefront (`nettbutikk.reai.no`)

Single Cloudflare Worker hosting the ReAI platform guide, design gallery, isolated UI labs, and live demo shop.

## Invariants

- **Live vs. fixture isolation**: production catalog pages read only from ReAI's Site API and fail explicitly on upstream errors—never fall back to `seed/` fixtures. Isolated design/scenario fixtures use separate cart storage keys, non-UUID IDs, and have no checkout endpoint.
- **Indexing**: curated educational pages are bilingual (`nb` default, `en`) and indexable with explicit `hreflang` links; fictional catalogs, labs, API explorer, and transaction routes must stay `noindex`.
- **Consent & bot protection**: newsletter and back-in-stock forms require explicit unchecked consent, separate purposes, and server-side Cloudflare Turnstile verification when `TURNSTILE_SECRET_KEY` is configured.
- **Real checkout disclosures**: live checkout on `nettbutikk.reai.no` processes real Adyen LIVE payments and real unpaid B2B invoice orders for Better Integration (clearly disclosed in UI). Never submit real payments or invoices to test UI; return redirects never prove payment or clear the cart.
- **Starter boundary**: keep demo learning content, fixtures, and demo assets out of exported storefronts (verified by `tools/export-storefront.test.mjs`).
