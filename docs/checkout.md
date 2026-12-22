# Checkout, shipping & B2B/EHF

## Trust boundary

The browser sends variant UUIDs, positive quantities and an optional subscription plan UUID to your Worker. The Worker validates origin, payload size, and UUIDs, passes an `Idempotency-Key` to `POST /site/v1/commerce/checkout-sessions`, and returns the checkout URL. ReAI owns prices, discounts, shipping, tax, and inventory reservation.

- **Hosted checkout**: redirect the shopper to ReAI's returned `checkoutUrl` (contact, delivery, and payment happen on ReAI).
- **Merchant-domain checkout**: supply a registered HTTPS `merchantCheckoutUrl` when creating the session; your Worker proxies contact/delivery updates with optimistic revision locking and `no-store` headers, then calls `prepare-payment` and redirects to the payment URL.

## Selling subscriptions

In ReAI, turn on subscriptions under **Products → Settings**. Each product then has a **Subscription** section where you choose billing intervals of 1–12 months. Leave a price empty to charge the normal price, or enter a price for that interval. Turn on **Sell only as a subscription** to stop one-time purchases. The same plans are available in the public API at `GET` and `PUT /api/products/{id}/subscription-plans`. Plans belong to the product, so every site that publishes it sells the same ones. Recurring lines are for digital products and services. One-time merchandise can ship in the initial order. Changing a plan never changes the terms of existing subscribers.

Each variant's `subscriptionPlans` lists its current plans as `{ id, intervalMonths, price }`. Prices are gross per unit per billing period in the current market currency. A plan without a price in that currency is left out. Show the plan price with its interval. For subscription-only products the variant price is the lowest plan price.

Default to a one-time purchase where `oneTimePurchaseAllowed` is true. Send identical lines for quote and checkout. For instance, to buy a book and subscribe to a service monthly, use the actual plan on the selected service variant.

```js
const monthly = service.subscriptionPlans.find(plan => plan.intervalMonths === 1);
if (!monthly) throw new Error("Monthly plan unavailable");
const lines = [
  { variantId: book.id, quantity: 1 },
  { variantId: service.id, quantity: 1, subscriptionPlanId: monthly.id },
];
```

Keep the UUID in the cart. Send neither a price nor an interval as authority. A subscription-only product requires an explicit selection. After a plan disappears, prompt the shopper to choose again. Never substitute a matching interval. Requote after market changes and confirm the returned plan. Each checkout supports one choice per variant and a single billing interval across recurring items.

Show `renewalGross` and `subscriptionIntervalMonths` separately from today's total. Percentage discounts on recurring lines carry over. Fixed amounts apply once. ReAI collects card consent before payment, including for merchant-domain checkout. After payment check `subscriptionCreated` on the status response. If false, check again before confirming enrolment. Avoid retrying the purchase. For access to paid content, verify the customer's current entitlement separately.

## Return URLs & payment authority

Register every Worker origin in the Site's active/preview domains so ReAI accepts its `returnUrl`.

- A return redirect is **never** proof of payment and must not fulfill goods or clear the cart—poll `GET /site/v1/commerce/checkout-sessions/{id}/status` or rely on ReAI's order/payment state.
- Payment requires an active ecommerce payment setup (e.g. Adyen) on the tenant. Stock is reserved during payment initiation, not when adding to cart.

## Shipping, pickup & B2B/EHF

- Shipping methods, pickup points, and store pickup are configured per Site market in ReAI and preserved on the order snapshot. Digital-only carts omit physical shipping, pickup, and required phone fields.
- Optional `marketingContext.consent` records explicit newsletter opt-in from checkout.
- Enabling `business-sales` per Site adds company lookup and B2B invoice ordering to checkout. Invoice checkout creates an unpaid order; the merchant issues the invoice (and Norwegian EHF via Peppol with email fallback) from ReAI later.
