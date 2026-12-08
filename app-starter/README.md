# ReAI App Starter (`app`)

Full-stack Cloudflare Worker + ReAI Public API starter template for customer portals, booking flows, membership sites, and custom backends on the ReAI Site platform.

- Uses `createReaiClients(env)` from `reai/sdk/index.mjs` for both ReAI Site API (`/site/v1/*`) and ReAI Public API (`/api/*`).
- Includes verified HMAC webhook handling (`verifyWebhookHmac`), authenticated `/api/app/*` route guard pattern, strict `no-store` headers on API endpoints, and `env.ASSETS` static hosting.
- Export standalone with `npm run export -- app /abs/path/to/new-site` or provision directly via ReAI (`POST /api/sites/storefront` with `"template": "APP"`).
