# Checkout, shipping & B2B/EHF

## Trust boundary

The browser sends variant UUIDs, positive quantities and an optional subscription interval to your Worker. The Worker validates origin, payload size, and UUIDs, passes an `Idempotency-Key` to `POST /site/v1/commerce/checkout-sessions`, and returns the checkout URL. ReAI owns prices, discounts, shipping, tax, and inventory reservation.

- **Hosted checkout**: redirect the shopper to ReAI's returned `checkoutUrl` (contact, delivery, and payment happen on ReAI).
- **Merchant-domain checkout**: supply a registered HTTPS `merchantCheckoutUrl` when creating the session; your Worker proxies contact/delivery updates with optimistic revision locking and `no-store` headers, then calls `prepare-payment` and redirects to the payment URL.

## Selling subscriptions

Set a billing interval of 1–12 months on a digital product or service in its ReAI online store settings. Check **Also allow a one-time purchase at the same price** to let the shopper choose. The storefront starter reads `subscriptionIntervalMonths` and `oneTimePurchaseAllowed` from the catalogue and defaults to buying once whenever available.

Send identical lines to the cart quote and checkout endpoints. For example, to buy one item once and subscribe to another every month, send

```js
const lines = [
  { variantId: book.id, quantity: 1 },
  { variantId: membership.id, quantity: 1, subscriptionIntervalMonths: 1 },
];
```

Use only the offered interval. ReAI validates it against this site's publication. Omitting it buys once when permitted. A subscription-only product requires its interval. A stale one-time cart cannot turn into a subscription. Use one choice per variant and one renewal interval per cart. Physical merchandise can ship with the initial order. Only the recurring lines renew.

Show `renewalGross` and `subscriptionIntervalMonths` separately from today's total. Percentage discounts on recurring lines carry over. Fixed amounts apply once. ReAI collects card consent before payment, including for merchant-domain checkout. After payment check `subscriptionCreated` on the status response. If false, check again before confirming enrolment. Avoid retrying the purchase. For access to paid content, verify the customer's current entitlement separately.

## Return URLs & payment authority

Register every Worker origin in the Site's active/preview domains so ReAI accepts its `returnUrl`.

- A return redirect is **never** proof of payment and must not fulfill goods or clear the cart—poll `GET /site/v1/commerce/checkout-sessions/{id}/status` or rely on ReAI's order/payment state.
- Payment requires an active ecommerce payment setup (e.g. Adyen) on the tenant. Stock is reserved during payment initiation, not when adding to cart.

## Shipping, pickup & B2B/EHF

- Shipping methods, pickup points, and store pickup are configured per Site market in ReAI and preserved on the order snapshot. Digital-only carts omit physical shipping, pickup, and required phone fields.
- Optional `marketingContext.consent` records explicit newsletter opt-in from checkout.
- Enabling `business-sales` per Site adds company lookup and B2B invoice ordering to checkout. Invoice checkout creates an unpaid order; the merchant issues the invoice (and Norwegian EHF via Peppol with email fallback) from ReAI later.
