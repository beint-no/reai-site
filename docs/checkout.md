# Checkout, shipping & B2B/EHF

## Trust boundary

The browser sends only variant UUIDs and positive quantities to your Worker. The Worker validates origin, payload size, and UUIDs, passes an `Idempotency-Key` to `POST /site/v1/commerce/checkout-sessions`, and returns the checkout URL. ReAI owns prices, discounts, shipping, tax, and inventory reservation.

- **Hosted checkout**: redirect the shopper to ReAI's returned `checkoutUrl` (contact, delivery, and payment happen on ReAI).
- **Merchant-domain checkout**: supply a registered HTTPS `merchantCheckoutUrl` when creating the session; your Worker proxies contact/delivery updates with optimistic revision locking and `no-store` headers, then calls `prepare-payment` and redirects to the payment URL.

## Return URLs & payment authority

Register every Worker origin in the Site's active/preview domains so ReAI accepts its `returnUrl`.

- A return redirect is **never** proof of payment and must not fulfill goods or clear the cart—poll `GET /site/v1/commerce/checkout-sessions/{id}/status` or rely on ReAI's order/payment state.
- Payment requires an active ecommerce payment setup (e.g. Adyen) on the tenant. Stock is reserved during payment initiation, not when adding to cart.

## Shipping, pickup & B2B/EHF

- Shipping methods, pickup points, and store pickup are configured per Site market in ReAI and preserved on the order snapshot. Digital-only carts omit physical shipping, pickup, and required phone fields.
- Optional `marketingContext.consent` records explicit newsletter opt-in from checkout.
- Enabling `business-sales` per Site adds company lookup and B2B invoice ordering to checkout. Invoice checkout creates an unpaid order; the merchant issues the invoice (and Norwegian EHF via Peppol with email fallback) from ReAI later.
