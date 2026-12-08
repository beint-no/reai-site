# Troubleshooting

| Symptom | Check |
| --- | --- |
| Setup page / HTTP 503 | `REAI_API_BASE_URL` and `REAI_SITE_CREDENTIAL` bindings on the Worker |
| Delivery denied (401/403) | Credential Site match, revocation/expiry, Site status, and tenant `onlineStoreEnabled` module |
| Empty catalog | Per-Site product publication, target `market`, and market prices (importing products does not auto-publish them) |
| Wrong language or currency | Default market/locale from `GET /site/v1/site` and explicit `(market, locale)` routing |
| Stale products or stock | Catalog `ETag`/`catalogVersion` caching; live stock must use uncached `/site/v1/commerce/availability` |
| Checkout return rejected | Worker origin must match the Site's configured active or preview domain in ReAI |
| Checkout session exists, payment fails | Tenant payment provider onboarding (e.g. Adyen ecommerce setup) |
| Local `npm run demo` rejects checkout | Expected—offline fixture mode explicitly blocks checkout |
| `npm run export` refuses destination | Pass a new, non-existent absolute path |

Never paste bearer tokens or customer data into public issues.
