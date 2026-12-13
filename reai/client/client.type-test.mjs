// @ts-check

import { ReaiSiteClient } from "./index.mjs";

const client = new ReaiSiteClient({ token: "type-test" });

// @ts-expect-error locale is required for an explicit delivery context
client.catalog({ market: "default" });

// @ts-expect-error checkout lines must match the generated Site API request
client.createCheckoutSession({}, { market: "default", locale: "nb-NO" }, "idempotency-key");

// @ts-expect-error raw API requests are private so consumers must use typed operations
client.request("/site/v1/commerce/catalog");

const reviews = await (await client.productReviews("sample")).json();
reviews.averageRating;
// @ts-expect-error review pages have a known shape
reviews.inventedField;

const suggestions = await (await client.checkoutAddressSuggestions("id", "adr", "NO")).json();
suggestions[0]?.streetAddress;
// @ts-expect-error address suggestions are an array
suggestions.streetAddress;
