# Markets & localization

Commerce delivery requests take `market=<handle>` (currency and delivery context) and `locale=<locale>` (language). They are independent—English copy does not imply USD, and Norwegian copy does not imply NOK.

- Read `GET /site/v1/site` to discover configured markets, optional market `domain` bindings, currencies, default locales, and allowed locales.
- **Recommended default — subfolders on one domain** (`/no/`, `/se/`, `/en/`): consolidates SEO authority and keeps shopping cart and customer login cookies shared across markets.
- **Optional per-market domains** (`brand.no` + `brand.com` or `brand.se` on one Site and one Worker): pass `host: url.hostname` to `selectMarket` / `selectDestination` to resolve a market from `market.domain`, and let `createStaticSiteWorker` / `handleCanonicalRedirect` read `REAI_CANONICAL_HOSTS` for `www` → apex redirects across all attached domains.
- Keep separate cache keys per `(market, locale)` pair, and pass the exact same `market` and `locale` when creating checkout sessions.
- Format delivered gross prices with the market's returned currency and locale—never convert currencies or recalculate VAT in browser code.
- ReAI localizes product and collection copy; translate your storefront UI strings separately.
