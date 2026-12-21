# Checkout, shipping & B2B/EHF

## Trust boundary

The browser sends variant UUIDs, positive quantities and an optional purchase option UUID to your Worker. The Worker validates origin, payload size, and UUIDs, passes an `Idempotency-Key` to `POST /site/v1/commerce/checkout-sessions`, and returns the checkout URL. ReAI owns prices, discounts, shipping, tax, and inventory reservation.

- **Hosted checkout**: redirect the shopper to ReAI's returned `checkoutUrl` (contact, delivery, and payment happen on ReAI).
- **Merchant-domain checkout**: supply a registered HTTPS `merchantCheckoutUrl` when creating the session; your Worker proxies contact/delivery updates with optimistic revision locking and `no-store` headers, then calls `prepare-payment` and redirects to the payment URL.

## Selling subscriptions

In the ReAI product editor, add one or more recurring purchase options to the product's publication on a site. Each interval is unique within the publication and spans 1–12 months. Leave **Subscriptions only** off to let customers buy once as well. Recurring lines are for digital products and services. One-time merchandise can ship in the initial order.

For independent pricing, create or reuse a product price list in the market currency. The management operation to create a list is `POST /api/product-price-lists`. Select it on the offer and save. Edit per-variant net prices on the product's market price screen. Editing a shared list affects other publications using it. Existing customer agreements retain their recorded terms.

Each variant's `purchaseOptions` lists the current recurring offers as `{ id, intervalMonths, price }`. Prices are gross per unit per billing period in the current market currency. They use the market price or a separate price list for that interval. The latter must contain a positive price for the variant in the same currency. Show the option price, including its cadence. For subscription-only products the variant price is the lowest offer price.

Default to a one-time purchase where `oneTimePurchaseAllowed` is true. Send identical lines for quote and checkout. For instance, to buy a book and subscribe to a service monthly, use the actual offer on the selected service variant.

```js
const monthly = service.purchaseOptions.find(option => option.intervalMonths === 1);
if (!monthly) throw new Error("Monthly option unavailable");
const lines = [
  { variantId: book.id, quantity: 1 },
  { variantId: service.id, quantity: 1, purchaseOptionId: monthly.id },
];
```

Keep the UUID in the cart. Send neither a price nor an interval as authority. A subscription-only product requires an explicit selection. After an offer disappears, prompt the shopper to choose again. Never substitute a matching interval. Requote after market changes and confirm the returned option. Each checkout supports one choice per variant and a single billing interval across recurring items.

Show `renewalGross` and `subscriptionIntervalMonths` separately from today's total. Percentage discounts on recurring lines carry over. Fixed amounts apply once. ReAI collects card consent before payment, including for merchant-domain checkout. After payment check `subscriptionCreated` on the status response. If false, check again before confirming enrolment. Avoid retrying the purchase. For access to paid content, verify the customer's current entitlement separately.

## Return URLs & payment authority

Register every Worker origin in the Site's active/preview domains so ReAI accepts its `returnUrl`.

- A return redirect is **never** proof of payment and must not fulfill goods or clear the cart—poll `GET /site/v1/commerce/checkout-sessions/{id}/status` or rely on ReAI's order/payment state.
- Payment requires an active ecommerce payment setup (e.g. Adyen) on the tenant. Stock is reserved during payment initiation, not when adding to cart.

## Shipping, pickup & B2B/EHF

- Shipping methods, pickup points, and store pickup are configured per Site market in ReAI and preserved on the order snapshot. Digital-only carts omit physical shipping, pickup, and required phone fields.
- Optional `marketingContext.consent` records explicit newsletter opt-in from checkout.
- Enabling `business-sales` per Site adds company lookup and B2B invoice ordering to checkout. Invoice checkout creates an unpaid order; the merchant issues the invoice (and Norwegian EHF via Peppol with email fallback) from ReAI later.
