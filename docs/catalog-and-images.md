# Catalog, images & availability

See the [Site delivery AgentsAPI](https://app.reai.no/agentsapi/site/ui) for exact paths, query parameters, and response schemas.

## Coherent storefront snapshot vs. live availability

- Fetch `GET /site/v1/commerce/storefront` for a coherent, cacheable projection of published products and collection membership (revalidated via `ETag` and `catalogVersion`).
- Read live stock separately via uncached `GET /site/v1/commerce/availability`. Deduplicate variant UUIDs before splitting them into batches of 1–100. Repeat the `variantId` query parameter once per distinct UUID. A duplicate ID causes HTTP 400 for the whole batch. Checkout revalidates inventory atomically.
- Delivered prices are **gross (VAT-inclusive)** for the requested market—never add VAT again on the storefront.
- Product `handle` values are public URL slugs; variant UUIDs identify checkout selections. Never send internal numeric IDs to checkout.

## Responsive images

Product images return `url`, `alt`, `width`, `height`, and width-specific `renditions`. Render API-provided URLs with explicit `width`/`height` and a `srcset`/`sizes` matching your layout—do not proxy image bytes through the Site API or reconstruct private media paths.

## Bundles & overselling

- Submit a bundle variant's public UUID and quantity to checkout—never split a bundle into separate component lines on the client. ReAI validates overlapping component stock atomically.
- Overselling policy is configured per variant in ReAI and snapshotted at checkout creation.
