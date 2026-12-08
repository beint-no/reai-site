# Markets & localization

Commerce delivery requests take `market=<handle>` (currency and delivery context) and `locale=<locale>` (language). They are independent—English copy does not imply USD, and Norwegian copy does not imply NOK.

- Read `GET /site/v1/site` to discover configured markets, currencies, default locales, and allowed locales.
- Keep separate cache keys per `(market, locale)` pair, and pass the exact same `market` and `locale` when creating checkout sessions.
- Format delivered gross prices with the market's returned currency and locale—never convert currencies or recalculate VAT in browser code.
- ReAI localizes product and collection copy; translate your storefront UI strings separately.
