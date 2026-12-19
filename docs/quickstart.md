# Quickstart

Use Node.js 26.15.1+ and npm 12.2.3+. If needed, run `npm install --global npm@12.2.3` before `npm ci`.

## Explore offline

```sh
npm ci
npm run demo
```

Opens a local preview backed by fictional seed fixtures with checkout disabled—no ReAI account or token required.

## Connect a live Site

1. Configure a Site, market, published products, and a scoped Site credential in ReAI (see [Site management](management.md)).
2. Create an ignored `.dev.vars` at the repository root:

```text
REAI_SITE_CREDENTIAL=<site-delivery-token>
```

3. Run `npm run dev`.

Register the Worker's active/preview domain on the Site before testing hosted checkout returns, and verify the tenant's actual payment mode before enabling `DEMO_CHECKOUT_ENABLED=true`.

## Export a standalone storefront

```sh
npm run export -- storefront /absolute/path/to/new-repo
```

Exports a clean, self-contained repository (no demo catalog or fixtures) into a new directory. Run `npm install`, configure merchant copy and Worker name, set `REAI_SITE_CREDENTIAL`, and run `npm run check`.
