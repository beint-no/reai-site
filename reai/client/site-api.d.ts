/**
 * This file was generated from the ReAI Site AgentsAPI document.
 * Regenerate upstream in beint-no/reai-site with npm run generate:site-api.
 */

export interface paths {
    "/site/v1/analytics/events": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Record anonymous storefront events
         * Requires — Up to 25 anonymous events with stable UUIDs. Exclude personal data.
         * Effects — Records analytics. Live batches can attribute campaign visits and enable direct campaign links.
         * Retry — Resend the same event UUIDs to deduplicate within the Site.
         * @description Records up to 25 anonymous events per batch, deduplicated by Site and event UUID (retained 180 days; never send personal data or raw query strings). Server receipt time is authoritative. `page_view` events may include standard UTM fields, domain-only `referrerHost`, and `campaignRecipient` (opaque email UUID) to record first-landing attribution; `emailVisitTracking=true` enables direct campaign links on live batches.
         */
        post: operations["siteAnalyticsApi_record"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/availability": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get live availability for up to 100 published variants */
        get: operations["siteDeliveryApi_availabilities"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/availability/{variantId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get live availability for a published variant */
        get: operations["siteDeliveryApi_availability"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/cart-quote": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Quote a cart with current prices and stock
         * Requires — Published variants and quantities. Leave price calculation to ReAI.
         * Effects — Returns current prices and validates stock without creating a checkout or reserving inventory.
         * Retry — Repeat to refresh prices and availability.
         * @description Read-only. Uses checkout pricing and validates physical stock and limited service quantities across the cart. Discounts require an explicit checkout code; no promotion is selected automatically. Returns product totals before shipping. The requiresShipping flag is true for a line that needs physical delivery and for a cart containing any such line. Creates no checkout, customer, order, payment, reservation or tracking event. Works with read-only preview credentials. Never accepts browser prices or discount amounts.
         */
        post: operations["siteDeliveryApi_cartQuote"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/catalog": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get the published catalog */
        get: operations["siteDeliveryApi_catalog"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/checkout-sessions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Create an immutable checkout snapshot
         * Requires — Trusted server, writable Site credential and a unique Idempotency-Key per checkout.
         * Effects — Creates a checkout snapshot without reserving stock or charging the shopper.
         * Retry — Reuse the same key and unchanged request after a timeout. Use a new key for a changed cart.
         * 409 INSUFFICIENT_STOCK → Review stockIssues and adjust the cart before creating a new checkout.
         * @description Call this from a trusted backend or Worker with a Site credential and Idempotency-Key. The request supplies the frozen checkout lines and optional returnUrl and delivery countryCode within the selected market. Keep the Site credential server-side; never send it to the browser. Open the returned checkoutUrl in the shopper's browser to complete contact, shipping, and payment. Submit bundle variant IDs and bundle counts without expanding components. Stock validation combines shared components across the whole cart and returns 409 INSUFFICIENT_STOCK with stockIssues when it cannot fit. Checkouts containing limited services expire after 30 minutes. Creating a session reserves nothing. Physical stock and limited services are reserved together when payment starts.
         */
        post: operations["siteDeliveryApi_createCheckoutSession"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/checkout-sessions/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Resume a merchant checkout
         * @description Server-side Site credential and opaque checkout ID required. Contains personal data: never cache or log the response. Hosted checkouts are deliberately excluded.
         */
        get: operations["siteCheckoutDetailsApi_read"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /**
         * Save merchant checkout details
         * Requires — Editable checkout and current revision.
         * Effects — Persists submitted checkout details and selections. Applying a gift card does not spend its balance.
         * Retry — Read the latest checkout before retrying. Reconcile changes before submitting a new revision.
         * CHECKOUT_CHANGED → Reload the checkout and review the new revision.
         * @description Uses optimistic revision locking. Set complete for final contact/address validation. Submit code to apply an explicitly entered discount or gift card; whitespace is ignored and a matching gift card takes precedence. Do not combine code with discountCode or giftCardCode. Omitted fields preserve applied codes. Empty discountCode or giftCardCode removes that specific code. Gift cards are prepaid tender, not a discount; applying a code does not spend its balance. Changing the address clears delivery selection. Locked payments cannot be edited.
         */
        patch: operations["siteCheckoutDetailsApi_update"];
        trace?: never;
    };
    "/site/v1/commerce/checkout-sessions/{id}/address-suggestions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Suggest a Norwegian delivery address
         * @description Optional autocomplete with a minimum of three characters. Returns streetAddress, postalCode and city. Country must belong to this checkout market; other supported countries return an empty list and use manual entry. Provider credentials remain server-side. Never cache or log address queries.
         */
        get: operations["siteCheckoutDetailsApi_addresses"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/checkout-sessions/{id}/change-country": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Change the delivery country
         * Requires — Current revision, supported destination and Idempotency-Key.
         * Effects — Updates the checkout. Crossing markets replaces the draft and resets shipping and discounts.
         * Retry — Keep the same key for the same change. Reload on revision conflict and use the returned checkout ID.
         * @description Uses configured countries and currency prices. For a different market, creates a fresh quote and retires the previous draft atomically. Idempotency-Key is required. Contact/address are retained; shipping and discounts must be selected again.
         */
        post: operations["siteCheckoutDetailsApi_country"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/checkout-sessions/{id}/delivery-options": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Find delivery options and pickup points
         * Requires — Checkout ID and delivery address.
         * Effects — Looks up delivery options without saving a selection.
         * Retry — Repeat for a changed address. Save the chosen option with PATCH.
         * @description Read-only discovery for the supplied address. Returns localized service names/descriptions, carrier identity/logo, pickup label, location type and optional distance in meters. Pass an optionToken to fetch only its pickup points; filter name/address/postalCode/city locally without further carrier calls. Persist selection with PATCH and the current revision.
         */
        post: operations["siteCheckoutDetailsApi_options"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/checkout-sessions/{id}/prepare-payment": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Prepare payment for a merchant checkout
         * Requires — Complete, editable merchant checkout and current revision.
         * Effects — Prepares payment without charging the shopper or reserving stock.
         * Retry — Read the checkout before retrying. Use the returned payment URL to continue.
         * Payment redirect → Check checkout status to confirm the result.
         * @description Validates complete details and prepares an unpayable provider session. Returns a ReAI paymentUrl; no provider credentials or sessionData are delivered to the merchant. ReAI reserves stock and finalizes payment on the payment page.
         */
        post: operations["siteCheckoutDetailsApi_prepare"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/checkout-sessions/{id}/status": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get checkout status
         * @description Works for hosted and merchant checkouts and contains no personal data. ReAI sends no webhooks, so poll this from the trusted backend, also when the shopper never returns to returnUrl. phase is details, payment, processing, complete, expired or failed. When complete, orderNumber is the ReAI order and payment is paid (charged, or covered by a gift card) or invoice (business purchase the store invoices later).
         */
        get: operations["siteCheckoutDetailsApi_status"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/collections": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** List published collections */
        get: operations["siteDeliveryApi_collections"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/collections/{handle}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get a published collection with ordered published products */
        get: operations["siteDeliveryApi_collection"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/products/{handle}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get a published product */
        get: operations["siteDeliveryApi_product"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/products/{handle}/reviews": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read published product reviews
         * @description Newest first. Total and averageRating cover all published ratings. An unrated product has a null average. Pass nextCursor for older reviews or previousCursor for newer ones as cursor with the same product and pageSize. Stop when absent.
         */
        get: operations["siteProductReviewApi_list"];
        put?: never;
        /**
         * Submit a product review for moderation
         * Requires — Live Site credential and an abuse-protected review form.
         * Effects — Stores an unverified review pending moderation.
         * Retry — Avoid automatic retries that could submit duplicate reviews.
         * @description Live credentials only. New reviews are pending and unverified. Protect shopper-facing forms against abuse.
         */
        post: operations["siteProductReviewApi_submit"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/stock-subscriptions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Request one back-in-stock email for a published variant
         * Requires — Consent for one alert, an unavailable published variant and a configured back-in-stock flow.
         * Effects — Registers one stock notification without granting newsletter consent.
         * Retry — Identical waiting requests are deduplicated. Reconfirm consent after expiry.
         * @description Requires explicit consent for one notification. Only currently unavailable published variants qualify. Does not grant newsletter consent. Repeated waiting requests are idempotent. Requests expire after 180 days. Requires the configured back-in-stock flow. With allowWhilePaused, accept requests while paused and only send after activation.
         */
        post: operations["siteDeliveryApi_subscribeStock"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/commerce/storefront": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get the complete published storefront snapshot */
        get: operations["siteDeliveryApi_storefront"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/gift-card-deliveries": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Email a purchased gift card to a recipient
         * Requires — Live credential and an email-link session for the buyer of an active card.
         * Effects — Queues a recipient email with the redeemable code. The buyer keeps access.
         * Retry — Repeat only with the same card and recipient. This does not queue another email.
         * @description Requires a session created through a one-time email link. Send the verified session in X-Customer-Session. Queues one email per active purchased card, with optional names and a personal message. Repeating the same code and recipient returns 202 without queuing again. The buyer retains access to the same redeemable code.
         */
        post: operations["siteCustomerApi_emailGiftCard"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/gift-cards": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List gift cards bought by the signed-in customer
         * @description Requires a session created through a one-time email link. Send the verified session in X-Customer-Session. Lists cards issued from paid checkouts on this Site matching the verified buyer email, newest first. Codes can spend the balance. Keep responses private. Pass nextCursor unchanged as cursor with the same session and pageSize until absent.
         */
        get: operations["siteCustomerApi_listGiftCards"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/login-links": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Email a one-time customer sign-in link
         * Requires — Shopper requested sign-in. Use a return URL on the registered site.
         * Effects — May send a single-use sign-in link by email.
         * Retry — Avoid automatic resends. An accepted response does not confirm delivery or an existing account.
         * @description Fallback login when a customer does not have an order number handy. Always returns accepted=true without revealing whether the email exists. Appends ?token=... to returnUrl on the site's registered domain.
         */
        post: operations["siteCustomerApi_requestLoginLink"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/orders": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the signed-in customer's orders
         * @description Returns up to 50 non-draft orders matched by active customer profile or purchase email, newest first. Pass nextOffset as offset until absent. Further pages require a verified email link. Includes orders with returnable quantities, published variant handles for exchanges, outbound tracking, and submitted returns with live lifecycle status, refund/store-credit outcomes, and replacement order tracking.
         */
        get: operations["siteCustomerApi_listOrders"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/prices": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the signed-in customer's own prices
         * @description Returns the published variants in the customer's price list when the list is in the market currency, otherwise an empty list. Show these prices over the shared catalog, which holds the price of every other variant. They apply even when the market is cheaper. Subscription plans that use the product price cost the same. Forward X-Customer-Session to cart quotes and checkout sessions so the cart charges these prices. Requires a session from an email link; a session from an order number gets an empty list. Never cache the response across customers.
         */
        get: operations["siteCustomerApi_listPrices"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/returns": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Submit a return, exchange, or mixed return/exchange request for an order
         * Requires — Signed-in owner, eligible order items and Idempotency-Key.
         * Effects — Creates a return request. Can book a carrier label and send confirmation emails.
         * Retry — Reuse the key and identical payload for the same request. Never rotate keys to retry an uncertain booking.
         * @description Idempotent by Idempotency-Key. Supports per-item resolutions (REFUND, EXCHANGE, STORE_CREDIT) in a single parcel, automatically books a carrier return label/QR code when configured in tenant shipping settings, and sends confirmation emails.
         */
        post: operations["siteCustomerApi_createReturn"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/returns/{returnId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Cancel an unused customer return request
         * Requires — Signed-in owner and a return still in REQUESTED status.
         * Effects — Cancels the request and releases the quantities for a corrected return.
         * Retry — Check order and return status before retrying or creating a replacement.
         * @description Cancels a return request while its status is still REQUESTED (before carrier scan or warehouse receipt), freeing the item quantities so the customer can submit a corrected request.
         */
        delete: operations["siteCustomerApi_cancelReturn"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/returns/{returnId}/customs-invoice": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Download the PDF return customs invoice for an international customer return
         * @description Streams the PDF commercial/return customs invoice for an international return shipment belonging to the signed-in customer.
         */
        get: operations["siteCustomerApi_downloadReturnCustomsInvoice"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/returns/{returnId}/label": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Download the PDF return label or QR return sheet for a customer return
         * @description Streams the PDF return label or printable QR return sheet for a return belonging to the signed-in customer.
         */
        get: operations["siteCustomerApi_downloadReturnLabel"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/session": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get the signed-in customer profile */
        get: operations["siteCustomerApi_currentSession"];
        put?: never;
        post?: never;
        /**
         * Sign out the current customer session
         * Requires — Forward the current session in X-Customer-Session.
         * Effects — Revokes the supplied session. Clear the storefront cookie too.
         * Retry — Repeating logout for an inactive session is safe.
         */
        delete: operations["siteCustomerApi_deleteSession"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/sessions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Sign in a customer with email and order number
         * Requires — Email matching the supplied order number.
         * Effects — Issues a customer session token for the storefront.
         * Retry — Another successful sign-in can issue another session. Keep the token in an HttpOnly cookie.
         * @description Verifies that the email matches an existing non-draft order with the supplied order number and creates a customer session token. Store the returned token in an HttpOnly cookie on the storefront Worker and forward it in X-Customer-Session.
         */
        post: operations["siteCustomerApi_createSession"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/customer/sessions/link": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Exchange a one-time email sign-in link token for a customer session
         * Requires — Unused, valid login token.
         * Effects — Consumes the link and issues a customer session token.
         * Retry — Do not replay a consumed link. Request a fresh link if the session was lost.
         * @description Atomically consumes a single-use login link token and returns a customer session token.
         */
        post: operations["siteCustomerApi_createSessionFromLink"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/newsletter/subscriptions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Subscribe to the Site owner's newsletter
         * Requires — Explicit newsletter consent and signup-enabled lists.
         * Effects — Updates email marketing consent and list preferences.
         * Retry — Repeating the same submission is idempotent.
         * @description Records newsletter consent and optional signup-enabled list preferences (`lists` / `removeLists`) for an email address (idempotent; omitting `lists` keeps existing memberships). Enrolls the address at most once per store in the configured welcome flow (or `welcome_discount` when `welcomeDiscount=true`; rejects unavailable offers or disallowed lists). Double opt-in applies by default unless `humanVerified=true` after a server-side bot check and no abuse signals trigger (max one confirmation email per address/week; response receipt is identical either way).
         */
        post: operations["siteDeliveryApi_subscribeNewsletter"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/site/v1/site": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Get the authenticated site */
        get: operations["siteDeliveryApi_site"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /** @description A requested cart line exceeding the currently purchasable quantity. title and options identify the item in the resolved delivery locale. maximumQuantity is zero for an unavailable line, or the permitted cart quantity when only part of the request can be fulfilled. It keeps the other requested lines unchanged and accounts for shared bundle components. These per-line limits are not independent; recheck the adjusted cart on every checkout attempt. */
        CheckoutStockIssue: {
            /** Format: int32 */
            maximumQuantity?: number;
            options?: components["schemas"]["SiteDeliveryOptionRes"][];
            /** Format: int32 */
            requestedQuantity?: number;
            /** @example Allrounder Y (White Leather) */
            title?: string;
            /** Format: uuid */
            variantId?: string;
        };
        /**
         * @description ISO 4217 three-letter currency code.
         * @example NOK
         */
        CurrencyCode: string;
        FieldError: {
            /** @example lines */
            field?: string;
            /** @example must not be empty */
            message?: string;
        };
        /** @description RFC 9457 problem response */
        ProblemDetail: {
            /** @example INSUFFICIENT_STOCK */
            code?: string | null;
            /** @example variantId is not published on this site */
            detail?: string | null;
            /** @example variantId is not published on this site */
            error?: string | null;
            fieldErrors?: components["schemas"]["FieldError"][];
            /** @example /site/v1/commerce/checkout-sessions */
            instance?: string | null;
            /**
             * Format: int32
             * @example 400
             */
            status?: number;
            stockIssues?: components["schemas"]["CheckoutStockIssue"][];
            /** @example Invalid request */
            title?: string | null;
            type?: string | null;
        };
        ProductAttributeDto: {
            key: string;
            name: string;
            values: components["schemas"]["ProductAttributeValueDto"][];
        };
        ProductAttributeTaxonomyValueDto: {
            id: string;
            name?: string | null;
        };
        ProductAttributeValueDto: {
            aliases: string[];
            colors: string[];
            /** Format: uuid */
            id: string;
            label: string;
            taxonomyValues: components["schemas"]["ProductAttributeTaxonomyValueDto"][];
        };
        /** @description Public product image. Fetch bytes from url; catalog JSON never includes image data. */
        ProductImage: {
            /** @example RAW Classic rolling papers */
            alt?: string | null;
            /**
             * Format: int32
             * @example 1200
             */
            height?: number;
            renditions?: components["schemas"]["ProductImageRendition"][];
            /** @example https://app.reai.no/media/product-images/018f3c2e-8b1a-7d3e-9c4f-5a6b7c8d9e0f/macbook-air-13-inch.avif */
            url?: string;
            /**
             * Format: int32
             * @example 1200
             */
            width?: number;
        };
        ProductImageRendition: {
            /** Format: int32 */
            height: number;
            url: string;
            /** Format: int32 */
            width: number;
        };
        ProductSpecificationDto: {
            name: string;
            value: string;
        };
        SiteAnalyticsBatchDto: {
            emailVisitTracking?: boolean;
            events: components["schemas"]["SiteAnalyticsEventDto"][];
            /** @description Optional marketing consent and server-forwarded browser attribution metadata for conversions integrations (such as Meta Conversions API). Server-side marketing events are sent only when consent is true. */
            marketingContext?: components["schemas"]["SiteMarketingContextDto"] | null;
            origin?: string | null;
        };
        SiteAnalyticsEventDto: {
            /** Format: uuid */
            campaignRecipient?: string | null;
            /** Format: uuid */
            id: string;
            /** @enum {string} */
            kind: "page_view" | "product_view" | "add_to_cart" | "remove_from_cart" | "checkout_view";
            path: string;
            /** Format: uuid */
            productId?: string | null;
            /** Format: int32 */
            quantity?: number | null;
            referrerHost?: string | null;
            /** Format: uuid */
            sessionId: string;
            utmCampaign?: string | null;
            utmContent?: string | null;
            utmId?: string | null;
            utmMedium?: string | null;
            utmSource?: string | null;
            utmTerm?: string | null;
            /** Format: uuid */
            variantId?: string | null;
        };
        SiteAvailabilitiesRes: {
            currency: components["schemas"]["CurrencyCode"];
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
            variants: components["schemas"]["SiteVariantAvailabilityRes"][];
        };
        SiteAvailabilityRes: {
            /**
             * Format: int32
             * @description Packages available for new orders after active holds. Zero means sold out. Null or absent for unlimited services, physical products and gift cards. Check status for all variants. A cart quote rechecks the requested quantities.
             */
            availableServiceQuantity?: number | null;
            currency: components["schemas"]["CurrencyCode"];
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
            /** @enum {string} */
            status: "AVAILABLE" | "OUT_OF_STOCK";
            /** Format: uuid */
            variantId: string;
        };
        SiteCartQuoteDto: {
            currency: string;
            discount: number;
            discountCode?: string | null;
            lines: components["schemas"]["SiteCartQuoteLineDto"][];
            locale: string;
            /** @description Gross amount charged every subscriptionIntervalMonths for the subscription lines, before discounts. Null when the cart holds no subscription. */
            renewalGross?: number | null;
            requiresShipping: boolean;
            /** Format: int32 */
            subscriptionIntervalMonths?: number | null;
            subtotal: number;
            total: number;
        };
        SiteCartQuoteLineDto: {
            /** Format: int32 */
            giftCardValidityMonths?: number | null;
            /** Format: int32 */
            quantity: number;
            requiresShipping: boolean;
            /** Format: int32 */
            subscriptionIntervalMonths?: number | null;
            /** Format: uuid */
            subscriptionPlanId?: string | null;
            subtotal: number;
            total: number;
            unitPrice: number;
            /** Format: uuid */
            variantId: string;
        };
        SiteCartQuoteReq: {
            lines: components["schemas"]["SiteCheckoutLineReq"][];
        };
        SiteCatalogRes: {
            /** Format: int32 */
            catalogVersion: number;
            currency: components["schemas"]["CurrencyCode"];
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
            products: components["schemas"]["SiteDeliveryProductRes"][];
        };
        SiteCheckoutAddressDto: {
            city: string;
            postalCode: string;
            streetAddress: string;
        };
        SiteCheckoutCountryReq: {
            customer: components["schemas"]["SiteCheckoutCustomerDto"];
            /** Format: int32 */
            revision: number;
        };
        SiteCheckoutCustomerDto: {
            addressPart1?: string;
            addressPart2?: string;
            city?: string;
            countryCode?: string;
            email?: string;
            name?: string;
            phone?: string;
            postalCode?: string;
            province?: string;
        };
        SiteCheckoutDeliveryMethodDto: {
            carrierCode?: string | null;
            carrierLogoUrl?: string | null;
            carrierName?: string | null;
            gross: number;
            /** Format: uuid */
            id: string;
            name: string;
            pickupDetails?: string | null;
        };
        SiteCheckoutDeliveryOptionDto: {
            carrierCode: string;
            carrierLogoUrl?: string | null;
            carrierName: string;
            deliveryMethod: string;
            description: string;
            gross: number;
            name: string;
            pickupLabel: string;
            pickupRequired: boolean;
            pickups: components["schemas"]["SiteCheckoutPickupDto"][];
            token: string;
        };
        SiteCheckoutDeliveryOptionsDto: {
            error?: string | null;
            options: components["schemas"]["SiteCheckoutDeliveryOptionDto"][];
        };
        SiteCheckoutDestinationDto: {
            countryCode: string;
            currency: string;
            marketHandle: string;
        };
        SiteCheckoutDetailsDto: {
            checkoutUrl: string;
            countries: string[];
            currency: string;
            customer: components["schemas"]["SiteCheckoutCustomerDto"];
            destinations: components["schemas"]["SiteCheckoutDestinationDto"][];
            discountCode?: string | null;
            discountGross?: number | null;
            dynamicShipping: boolean;
            editable: boolean;
            /** Format: date-time */
            expiresAt: string;
            giftCardAmount: number;
            giftCardCode?: string | null;
            giftCardRedemptionAvailable: boolean;
            id: string;
            lines: components["schemas"]["SiteCheckoutDetailsLineDto"][];
            locale: string;
            marketHandle: string;
            paymentUrl: string;
            phase: string;
            renewalGross?: number | null;
            returnUrl: string;
            /** Format: int32 */
            revision: number;
            selectedOptionToken?: string | null;
            selectedPickupToken?: string | null;
            shippingGross?: number | null;
            /** Format: uuid */
            shippingMethodId?: string | null;
            shippingMethods: components["schemas"]["SiteCheckoutDeliveryMethodDto"][];
            shippingName?: string | null;
            shippingRequired: boolean;
            /** Format: int32 */
            subscriptionIntervalMonths?: number | null;
            subtotal: number;
            total: number;
            vat: number;
        };
        SiteCheckoutDetailsLineDto: {
            /**
             * Format: int32
             * @description Show this gift card validity in calendar months before payment. The checkout keeps these terms even if the catalog changes.
             */
            giftCardValidityMonths?: number | null;
            gross: number;
            imageUrl: string;
            options: components["schemas"]["SiteVariantOption"][];
            /** Format: int32 */
            quantity: number;
            /** Format: int32 */
            subscriptionIntervalMonths?: number | null;
            /** Format: uuid */
            subscriptionPlanId?: string | null;
            title: string;
            variantId: string;
        };
        SiteCheckoutLineReq: {
            /** Format: int32 */
            quantity: number;
            /**
             * Format: uuid
             * @description To subscribe, send the ID of one of this variant’s subscriptionPlans in the selected market. Omit it to buy once.
             */
            subscriptionPlanId?: string | null;
            /** Format: uuid */
            variantId: string;
        };
        SiteCheckoutOptionsReq: {
            customer: components["schemas"]["SiteCheckoutCustomerDto"];
            includeOtherOptions?: boolean;
            optionToken?: string | null;
        };
        SiteCheckoutPickupDto: {
            address: string;
            city: string;
            /** Format: int32 */
            distanceMeters?: number | null;
            name: string;
            postalCode: string;
            token: string;
            type: string;
            typeLabel: string;
        };
        SiteCheckoutPrepareReq: {
            /** Format: int32 */
            revision: number;
        };
        /** @description Checkout lines already selected by the store or application. Create this request from a trusted backend or Worker, never from the shopper's browser. */
        SiteCheckoutSessionReq: {
            /**
             * Format: uuid
             * @description Optional anonymous browser session UUID for aggregate store analytics. Omit on tracking opt-out; never send customer data.
             */
            analyticsSessionId?: string | null;
            /** @description Optional plain-text message from the shopper, copied to the order comment. Blank means no comment. */
            comment?: string | null;
            /** @description ISO 3166-1 alpha-2 delivery country within the selected market. Defaults to its first country when omitted. */
            countryCode?: string | null;
            /** @description Optional discount code to validate and apply before checkout creation and its analytics event. */
            initialDiscountCode?: string | null;
            lines: components["schemas"]["SiteCheckoutLineReq"][];
            /** @description Optional marketing consent and server-forwarded browser attribution metadata for conversions integrations (such as Meta Conversions API). Server-side marketing events are sent only when consent is true. */
            marketingContext?: components["schemas"]["SiteMarketingContextDto"] | null;
            /** @description Optional HTTPS details-page URL on the registered site domain. Opts into merchant checkout; ReAI appends the opaque checkout parameter. Omit for complete hosted checkout. */
            merchantCheckoutUrl?: string | null;
            /** @description Optional external referring hostname (domain only, no path or query) for anonymous store analytics attribution. */
            referrerHost?: string | null;
            returnUrl?: string | null;
            /** @description Optional first-touch utm_campaign for anonymous store analytics attribution. */
            utmCampaign?: string | null;
            /** @description Optional first-touch utm_content for anonymous store analytics attribution. */
            utmContent?: string | null;
            /** @description Optional first-touch utm_id (stable campaign ID) for anonymous store analytics attribution. */
            utmId?: string | null;
            /** @description Optional first-touch utm_medium for anonymous store analytics attribution. */
            utmMedium?: string | null;
            /** @description Optional first-touch utm_source for anonymous store analytics attribution. */
            utmSource?: string | null;
            /** @description Optional first-touch utm_term for anonymous store analytics attribution. */
            utmTerm?: string | null;
        };
        /** @description Created checkout session. Open checkoutUrl in the shopper's browser. Do not expose the Site credential to the browser. */
        SiteCheckoutSessionRes: {
            checkoutUrl: string;
            currency: components["schemas"]["CurrencyCode"];
            /** Format: date-time */
            expiresAt: string;
            id: string;
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
            /** @description Gross amount of each future charge in the checkout currency. Excludes shipping and one-time items. Null for an ordinary purchase. */
            renewalGross?: number | null;
            requiresShipping: boolean;
            /** Format: int32 */
            subscriptionIntervalMonths?: number | null;
            total: components["schemas"]["SiteCheckoutTotalRes"];
        };
        SiteCheckoutStatusDto: {
            id: string;
            orderNumber?: string | null;
            payment?: string | null;
            phase: string;
            /** @description Null for ordinary checkout. For recurring checkout, true only after the ReAI contract was created. Does not indicate current access or future payment status. */
            subscriptionCreated?: boolean | null;
        };
        SiteCheckoutTotalRes: {
            gross: number;
            net: number;
            vat: number;
        };
        SiteCheckoutUpdateReq: {
            code?: string | null;
            complete?: boolean;
            customer?: components["schemas"]["SiteCheckoutCustomerDto"] | null;
            discountCode?: string | null;
            giftCardCode?: string | null;
            /** @description Optional update to marketing consent and browser attribution metadata for this checkout. Set consent=true after opt-in or consent=false on withdrawal; omit to leave unchanged. */
            marketingContext?: components["schemas"]["SiteMarketingContextDto"] | null;
            optionToken?: string | null;
            pickupToken?: string | null;
            /** Format: int32 */
            revision: number;
            /** Format: uuid */
            shippingMethodId?: string | null;
        };
        SiteCustomerGiftCardDeliveryDto: {
            code: string;
            /** @description Language tag for the email. Supports English and Norwegian. Defaults to the Site locale. */
            locale?: string | null;
            message?: string | null;
            recipientEmail: string;
            recipientName?: string | null;
            senderName?: string | null;
        };
        SiteCustomerGiftCardDto: {
            balance: number;
            /** @description Redeemable code, present while the gift card is active. Treat as a secret. */
            code?: string | null;
            currency: components["schemas"]["CurrencyCode"];
            /** @description An email was queued for this card. Delivery and retries are handled by ReAI. */
            emailQueued: boolean;
            /**
             * Format: date-time
             * @description Exclusive cutoff for new redemptions. Expiry leaves the recorded balance intact.
             */
            expiresAt?: string | null;
            /**
             * Format: date
             * @description Last valid day in Europe/Oslo, null when no expiry was set.
             */
            expiryDate?: string | null;
            initialAmount: number;
            /** Format: date-time */
            issuedAt: string;
            /** @enum {string} */
            status: "ACTIVE" | "SPENT" | "EXPIRED" | "CANCELLED";
        };
        SiteCustomerGiftCardPageDto: {
            giftCards: components["schemas"]["SiteCustomerGiftCardDto"][];
            nextCursor?: string | null;
        };
        SiteCustomerIdentityRes: {
            email: string;
            /** Format: date-time */
            expiresAt: string;
            name?: string | null;
        };
        SiteCustomerLoginLinkReq: {
            email: string;
            locale?: string | null;
            /** @description HTTPS URL on the site's registered domain where the sign-in link sends the customer; ReAI appends ?token=... */
            returnUrl: string;
        };
        SiteCustomerLoginLinkRes: {
            accepted: boolean;
        };
        SiteCustomerLogoutRes: {
            ok: boolean;
        };
        SiteCustomerOrderLineRes: {
            /** Format: int32 */
            lineNumber: number;
            lineTotal: number;
            options: components["schemas"]["SiteDeliveryOptionRes"][];
            /** @description Published Site product handle when this item is currently published on the site. */
            productHandle?: string | null;
            /** Format: int32 */
            quantity: number;
            /** Format: int32 */
            returnableQuantity: number;
            /** Format: int32 */
            returnedQuantity: number;
            sku?: string | null;
            title: string;
            unitPrice: number;
            /**
             * Format: uuid
             * @description Published Site variant UUID when this item is currently published on the site.
             */
            variantId?: string | null;
        };
        SiteCustomerOrderRes: {
            canReturn: boolean;
            currency: components["schemas"]["CurrencyCode"];
            /** @description Stable site-scoped order identifier to submit when creating a return. */
            id: string;
            lines: components["schemas"]["SiteCustomerOrderLineRes"][];
            /** @description Human-readable order number shown to the customer. */
            orderNumber: string;
            /** Format: date-time */
            orderedAt: string;
            /** @description True only when this site's checkout created the order using the signed-in email address. */
            placedOnSite: boolean;
            returnBlockedReason?: string | null;
            returns: components["schemas"]["SiteCustomerReturnRes"][];
            shipments: components["schemas"]["SiteCustomerOrderShipmentRes"][];
            shippingCountryCode?: string | null;
            status: string;
            total: number;
        };
        SiteCustomerOrderShipmentRes: {
            carrier: string;
            carrierName: string;
            /** Format: date-time */
            createdAt: string;
            trackingNumber?: string | null;
            trackingStatus: string;
            trackingUrl?: string | null;
        };
        SiteCustomerOrdersRes: {
            /** Format: int32 */
            nextOffset?: number | null;
            orders: components["schemas"]["SiteCustomerOrderRes"][];
        };
        SiteCustomerPriceRes: {
            /** @description Price before the reduction, including VAT, or null. Show this instead of the compareAtPrice in the catalog. */
            compareAtPrice?: number | null;
            /** @description Unit price including VAT, comparable to the variant price in the catalog. */
            price: number;
            /** @description Unit price excluding VAT. */
            priceExcludingVat: number;
            productHandle: string;
            /**
             * Format: uuid
             * @description Published Site variant UUID.
             */
            variantId: string;
            vatRate: number;
        };
        SiteCustomerPricesRes: {
            currency: components["schemas"]["CurrencyCode"];
            market: string;
            prices: components["schemas"]["SiteCustomerPriceRes"][];
        };
        SiteCustomerProfileRes: {
            email: string;
            name?: string | null;
        };
        SiteCustomerReturnCreateReq: {
            comment?: string | null;
            items: components["schemas"]["SiteCustomerReturnItemReq"][];
            locale?: string | null;
            orderId: string;
            /**
             * @description Optional default resolution fallback when items omit resolution: RETURN defaults items to REFUND, EXCHANGE defaults items to EXCHANGE.
             * @enum {string}
             */
            type?: "RETURN" | "EXCHANGE" | "MIXED" | null;
        };
        SiteCustomerReturnItemReq: {
            /**
             * Format: uuid
             * @description Optional published Site variant UUID requested as the replacement when resolution is EXCHANGE.
             */
            exchangeVariantId?: string | null;
            /** Format: int32 */
            lineNumber: number;
            /** Format: int32 */
            quantity: number;
            reason?: string | null;
            /**
             * @description Per-item requested resolution: REFUND, EXCHANGE, or STORE_CREDIT.
             * @enum {string}
             */
            resolution?: "REFUND" | "EXCHANGE" | "STORE_CREDIT" | null;
        };
        SiteCustomerReturnItemRes: {
            exchangeSku?: string | null;
            exchangeTitle?: string | null;
            /** Format: uuid */
            exchangeVariantId?: string | null;
            /** Format: int32 */
            lineNumber: number;
            /** Format: int32 */
            quantity: number;
            reason?: string | null;
            resolution: string;
            sku?: string | null;
            title: string;
            /** Format: uuid */
            variantId?: string | null;
        };
        SiteCustomerReturnRefundRes: {
            amount: number;
            currency: components["schemas"]["CurrencyCode"];
            /** @description PENDING, COMPLETED, or REVIEW_REQUIRED. */
            status: string;
        };
        SiteCustomerReturnReplacementOrderRes: {
            orderNumber: string;
            status: string;
            trackingNumber?: string | null;
            trackingStatus?: string | null;
            trackingUrl?: string | null;
        };
        SiteCustomerReturnRes: {
            /** @description True while the customer can cancel this return request before carrier scan or warehouse receipt. */
            canCancel: boolean;
            comment?: string | null;
            /** Format: date-time */
            createdAt: string;
            /** Format: uuid */
            id: string;
            items: components["schemas"]["SiteCustomerReturnItemRes"][];
            orderId: string;
            orderNumber: string;
            /** Format: date-time */
            receivedAt?: string | null;
            refund?: components["schemas"]["SiteCustomerReturnRefundRes"] | null;
            replacementOrder?: components["schemas"]["SiteCustomerReturnReplacementOrderRes"] | null;
            shipping: components["schemas"]["SiteCustomerReturnShippingRes"];
            /** @description Live return lifecycle status: REQUESTED, IN_TRANSIT, RECEIVED, COMPLETED, or CANCELLED. */
            status: string;
            storeCredit?: components["schemas"]["SiteCustomerReturnStoreCreditRes"] | null;
            /** @description RETURN, EXCHANGE, or MIXED derived from the requested item resolutions. */
            type: string;
        };
        SiteCustomerReturnShippingRes: {
            carrier?: string | null;
            carrierName?: string | null;
            /** @description True when an international return shipment also includes a downloadable customs invoice PDF. */
            customsInvoiceAvailable: boolean;
            /** @description QR or PDF when a carrier return shipment was booked. */
            format?: string | null;
            labelAvailable: boolean;
            /** @description Carrier print code / QR payload (e.g. PostNord 6-character code) when format is QR. */
            printCode?: string | null;
            /** @description Ready-to-render SVG data URL of the QR code while status is REQUESTED and printCode is present. */
            qrCodeDataUrl?: string | null;
            /** @description READY when a carrier return label/QR code was booked, MANUAL when merchant handles return shipping, FAILED if carrier booking could not complete. */
            status: string;
            trackingNumber?: string | null;
            trackingStatus?: string | null;
            trackingUrl?: string | null;
        };
        SiteCustomerReturnStoreCreditRes: {
            amount: number;
            code?: string | null;
            currency: components["schemas"]["CurrencyCode"];
        };
        SiteCustomerSessionLinkReq: {
            token: string;
        };
        SiteCustomerSessionOrderReq: {
            email: string;
            orderNumber: string;
        };
        SiteCustomerSessionRes: {
            customer: components["schemas"]["SiteCustomerProfileRes"];
            /** Format: date-time */
            expiresAt: string;
            token: string;
        };
        SiteDeliveryBundleItemRes: {
            options: components["schemas"]["SiteDeliveryOptionRes"][];
            /** Format: int32 */
            quantity: number;
            sku: string;
            title: string;
        };
        SiteDeliveryBundleRes: {
            items: components["schemas"]["SiteDeliveryBundleItemRes"][];
        };
        SiteDeliveryCollectionDetailRes: {
            /** Format: int32 */
            catalogVersion: number;
            currency: components["schemas"]["CurrencyCode"];
            /** @description Plain text for cards and previews, derived from the stored description in the selected locale. HTML markup is removed. Common HTML entities and numeric character references are decoded; other named entities remain literal text. */
            description?: string | null;
            /** @description Sanitized HTML body fragment for product or collection content. Plain descriptions are escaped and line breaks are preserved. Supports paragraphs, headings, lists, emphasis, links and simple tables; scripts, styles and event handlers are removed. Insert only into an HTML body container, never an attribute or script. */
            descriptionHtml?: string | null;
            handle: string;
            /** Format: uuid */
            id: string;
            imageUrl?: string | null;
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
            products: components["schemas"]["SiteDeliveryCollectionProductRes"][];
            seoDescription?: string | null;
            seoTitle: string;
            title: string;
        };
        SiteDeliveryCollectionProductRes: {
            brand?: string | null;
            handle: string;
            /** Format: uuid */
            id: string;
            modelName?: string | null;
            oneTimePurchaseAllowed: boolean;
            price: number;
            /**
             * Format: int32
             * @description Set when price is charged every this many months because the product is only sold as a subscription. Null for a one-time price.
             */
            priceIntervalMonths?: number | null;
            title: string;
        };
        SiteDeliveryCollectionRes: {
            /** @description Plain text for cards and previews, derived from the stored description in the selected locale. HTML markup is removed. Common HTML entities and numeric character references are decoded; other named entities remain literal text. */
            description?: string | null;
            /** @description Sanitized HTML body fragment for product or collection content. Plain descriptions are escaped and line breaks are preserved. Supports paragraphs, headings, lists, emphasis, links and simple tables; scripts, styles and event handlers are removed. Insert only into an HTML body container, never an attribute or script. */
            descriptionHtml?: string | null;
            handle: string;
            /** Format: uuid */
            id: string;
            imageUrl?: string | null;
            seoDescription?: string | null;
            seoTitle: string;
            title: string;
        };
        SiteDeliveryCollectionsRes: {
            /** Format: int32 */
            catalogVersion: number;
            collections: components["schemas"]["SiteDeliveryCollectionRes"][];
            currency: components["schemas"]["CurrencyCode"];
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
        };
        SiteDeliveryMarketRes: {
            countries: string[];
            currency: string;
            /** @description The site's default market. Markets are listed default first, so the first market is the default. */
            default: boolean;
            defaultLocale: string;
            /** @description Optional dedicated domain bound to this market (e.g. brand.no or brand.se). Null when served under the site's primary activeDomain. */
            domain?: string | null;
            handle: string;
            /** Format: uuid */
            id: string;
            locales: string[];
            name: string;
            /** @description Configured delivery prices in this market currency for storefront shipping information. Excludes store pickup. Country restrictions and optional weight tiers apply; checkout remains authoritative. Free-shipping threshold uses product total after discounts, before gift-card payment. */
            shippingMethods: components["schemas"]["SiteDeliveryShippingMethodRes"][];
        };
        SiteDeliveryNewsletterListRes: {
            handle: string;
            name: string;
        };
        SiteDeliveryOptionRes: {
            name: string;
            value: string;
        };
        SiteDeliveryProductCustomFieldRes: {
            key: string;
            name: string;
            value: string;
            /** @enum {string} */
            valueType: "text" | "select" | "integer" | "decimal" | "boolean" | "date";
        };
        SiteDeliveryProductDetailRes: {
            attributes: components["schemas"]["ProductAttributeDto"][];
            brand?: string | null;
            /** Format: int32 */
            catalogVersion: number;
            category?: components["schemas"]["SiteProductCategoryRecord"] | null;
            currency: components["schemas"]["CurrencyCode"];
            /** @description Storefront-visible custom fields configured on the product. Internal-only custom fields are excluded. */
            customFields: components["schemas"]["SiteDeliveryProductCustomFieldRes"][];
            /** @description Plain text for cards and previews, derived from the stored description in the selected locale. HTML markup is removed. Common HTML entities and numeric character references are decoded; other named entities remain literal text. */
            description?: string | null;
            /** @description Sanitized HTML body fragment for product or collection content. Plain descriptions are escaped and line breaks are preserved. Supports paragraphs, headings, lists, emphasis, links and simple tables; scripts, styles and event handlers are removed. Insert only into an HTML body container, never an attribute or script. */
            descriptionHtml?: string | null;
            giftCard: boolean;
            /**
             * Format: int32
             * @description Show before purchase for gift cards. Calendar months from issue, valid through the anniversary date in Europe/Oslo. Null for no configured expiry or a regular product.
             */
            giftCardValidityMonths?: number | null;
            handle: string;
            /** Format: uuid */
            id: string;
            images: components["schemas"]["ProductImage"][];
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
            /** @description Name of the model or product line without brand, type or colour, e.g. Vortex for Vortex leggings. */
            modelName?: string | null;
            /** @description When false, checkout requires a subscriptionPlanId from the selected variant. */
            oneTimePurchaseAllowed: boolean;
            productType?: string | null;
            seoDescription?: string | null;
            seoTitle: string;
            /** @description Free-form product facts in display order, such as dimensions or weight. Not used for filtering; see attributes. */
            specifications: components["schemas"]["ProductSpecificationDto"][];
            title: string;
            variants: components["schemas"]["SiteDeliveryVariantRes"][];
        };
        SiteDeliveryProductRes: {
            /** @description Public product-wide categorical attributes. Stable entry IDs preserve merchant labels; taxonomyValues carry standard meanings. Variant-linked attributes are on each variant. */
            attributes: components["schemas"]["ProductAttributeDto"][];
            brand?: string | null;
            category?: components["schemas"]["SiteProductCategoryRecord"] | null;
            /** @description Storefront-visible custom fields configured on the product. Internal-only custom fields are excluded. */
            customFields: components["schemas"]["SiteDeliveryProductCustomFieldRes"][];
            /** @description Plain text for cards and previews, derived from the stored description in the selected locale. HTML markup is removed. Common HTML entities and numeric character references are decoded; other named entities remain literal text. */
            description?: string | null;
            /** @description Sanitized HTML body fragment for product or collection content. Plain descriptions are escaped and line breaks are preserved. Supports paragraphs, headings, lists, emphasis, links and simple tables; scripts, styles and event handlers are removed. Insert only into an HTML body container, never an attribute or script. */
            descriptionHtml?: string | null;
            giftCard: boolean;
            /**
             * Format: int32
             * @description Show before purchase for gift cards. Calendar months from issue, valid through the anniversary date in Europe/Oslo. Null for no configured expiry or a regular product.
             */
            giftCardValidityMonths?: number | null;
            handle: string;
            /** Format: uuid */
            id: string;
            images: components["schemas"]["ProductImage"][];
            /** @description Name of the model or product line without brand, type or colour, e.g. Vortex for Vortex leggings. */
            modelName?: string | null;
            /** @description When false, checkout requires a subscriptionPlanId from the selected variant. */
            oneTimePurchaseAllowed: boolean;
            productType?: string | null;
            seoDescription?: string | null;
            seoTitle: string;
            /** @description Free-form product facts in display order, such as dimensions or weight. Not used for filtering; see attributes. */
            specifications: components["schemas"]["ProductSpecificationDto"][];
            title: string;
            variants: components["schemas"]["SiteDeliveryVariantRes"][];
        };
        SiteDeliveryRes: {
            activeDomain?: string | null;
            /** Format: uuid */
            id: string;
            markets: components["schemas"]["SiteDeliveryMarketRes"][];
            name: string;
            /** @description Active email marketing lists with website signup enabled. Pass their handle values in POST /site/v1/newsletter/subscriptions. */
            newsletterLists: components["schemas"]["SiteDeliveryNewsletterListRes"][];
            sourceLocale: string;
            /** @enum {string} */
            status: "enabled" | "disabled";
        };
        SiteDeliveryShippingMethodRes: {
            amount: number;
            amountAboveWeight?: number | null;
            /** @description Configured carrier code for shipping information, such as bring, postnord or dhl; null for an unbranded method. */
            carrier?: string | null;
            countries: string[];
            freeFromAmount?: number | null;
            /** Format: uuid */
            id: string;
            /** Format: int32 */
            weightThresholdGrams?: number | null;
        };
        SiteDeliveryVariantRes: {
            /** @description Attributes bound to this variant's selected option values. Combine with product-wide attributes when filtering; keep size, price and availability predicates on the same variant. */
            attributes: components["schemas"]["ProductAttributeDto"][];
            /** @description Null for an ordinary variant. A bundle has its own price and SKU and shares inventory with these components. Component quantities are per bundle; component publication is not required. Use live availability and checkout validation for shared stock. */
            bundle?: components["schemas"]["SiteDeliveryBundleRes"] | null;
            compareAtPrice?: number | null;
            /** Format: uuid */
            id: string;
            options: components["schemas"]["SiteDeliveryOptionRes"][];
            price: number;
            /** @description Whether this variant requires physical fulfillment. False does not imply a download or automatic delivery. */
            requiresShipping: boolean;
            sku: string;
            /** @description Plans a shopper can subscribe to in this market. Empty when the variant is only sold once. */
            subscriptionPlans: components["schemas"]["SiteSubscriptionPlanRes"][];
            vatRate: number;
        };
        SiteMarketingContextDto: {
            /** @description Optional shopper IP address observed by the storefront Worker. */
            clientIpAddress?: string | null;
            /** @description Optional shopper User-Agent header observed by the storefront Worker. */
            clientUserAgent?: string | null;
            /** @description Must be true to allow server-side marketing conversion events (such as Meta Conversions API). Omit or set false when the shopper has not opted into marketing. */
            consent?: boolean;
            /** @description Optional Meta _fbc click cookie value forwarded server-side for conversion attribution. */
            fbc?: string | null;
            /** @description Optional Meta _fbp browser cookie value forwarded server-side for conversion attribution. */
            fbp?: string | null;
        };
        SiteNewsletterSubscriptionReq: {
            /** @description Must be true. The shopper explicitly requested newsletter email from this business. */
            consent: boolean;
            /** Format: email */
            email: string;
            /** @description Set to true only when the site verified on its server that a person submitted this signup, for example by checking a Cloudflare Turnstile token. Unverified signups, and verified ones that look like signup abuse, are recorded only after the address owner confirms by email; until then no customer or consent exists. Defaults to false. */
            humanVerified?: boolean;
            /** @description Optional email marketing list handles to add the subscriber to (for example ["men"] or ["men", "women"]). Only active lists with site signup enabled are accepted. Omitting lists leaves existing memberships unchanged. Applied only after email confirmation when double opt-in is required. */
            lists?: string[] | null;
            locale?: string | null;
            name?: string | null;
            /** @description Optional email marketing list handles to remove the subscriber from (for example when switching a mutually exclusive choice on a signup form). Must not overlap with lists. Only active lists with site signup enabled are accepted. Applied only after email confirmation when double opt-in is required. */
            removeLists?: string[] | null;
            /** @description Explicitly request the enabled welcome_discount flow instead of the ordinary welcome. Defaults to false. Sends at most once per email and store, including existing subscribers. Its editable template must refer to an existing discount code; no codes are created. */
            welcomeDiscount?: boolean;
        };
        SiteNewsletterSubscriptionRes: {
            accepted: boolean;
        };
        SiteProductCategoryRecord: {
            id: string;
            name?: string | null;
        };
        SiteProductReview: {
            author: string;
            body: string;
            /** Format: uuid */
            id: string;
            merchantReply: string;
            photoUrls: string[];
            /** Format: int32 */
            rating: number;
            /** Format: date-time */
            reviewedAt: string;
            title: string;
            verifiedPurchase: boolean;
        };
        SiteProductReviewPage: {
            averageRating?: number | null;
            items: components["schemas"]["SiteProductReview"][];
            nextCursor?: string | null;
            previousCursor?: string | null;
            /** Format: int64 */
            total: number;
        };
        SiteProductReviewSubmission: {
            author: string;
            body?: string;
            /** Format: int32 */
            rating: number;
            title?: string;
        };
        SiteStockSubscriptionReq: {
            allowWhilePaused?: boolean;
            consent: boolean;
            /** Format: email */
            email: string;
            locale?: string | null;
            name?: string | null;
            /** Format: uuid */
            variantId: string;
        };
        SiteStockSubscriptionRes: {
            accepted: boolean;
        };
        SiteStorefrontCollectionRes: {
            /** @description Plain text for cards and previews, derived from the stored description in the selected locale. HTML markup is removed. Common HTML entities and numeric character references are decoded; other named entities remain literal text. */
            description?: string | null;
            /** @description Sanitized HTML body fragment for product or collection content. Plain descriptions are escaped and line breaks are preserved. Supports paragraphs, headings, lists, emphasis, links and simple tables; scripts, styles and event handlers are removed. Insert only into an HTML body container, never an attribute or script. */
            descriptionHtml?: string | null;
            handle: string;
            /** Format: uuid */
            id: string;
            imageUrl?: string | null;
            products: components["schemas"]["SiteDeliveryCollectionProductRes"][];
            seoDescription?: string | null;
            seoTitle: string;
            title: string;
        };
        SiteStorefrontRes: {
            /** Format: int32 */
            catalogVersion: number;
            collections: components["schemas"]["SiteStorefrontCollectionRes"][];
            currency: components["schemas"]["CurrencyCode"];
            locale: string;
            marketHandle: string;
            /** Format: uuid */
            marketId: string;
            products: components["schemas"]["SiteDeliveryProductRes"][];
        };
        SiteSubscriptionPlanRes: {
            /** Format: uuid */
            id: string;
            /** Format: int32 */
            intervalMonths: number;
            /** @description Gross variant price per billing interval in the selected market currency, before checkout discounts. */
            price: number;
        };
        SiteVariantAvailabilityRes: {
            /**
             * Format: int32
             * @description Packages available for new orders after active holds. Zero means sold out. Null or absent for unlimited services, physical products and gift cards. Check status for all variants. A cart quote rechecks the requested quantities.
             */
            availableServiceQuantity?: number | null;
            /** @enum {string} */
            status: "AVAILABLE" | "OUT_OF_STOCK";
            /** Format: uuid */
            variantId: string;
        };
        SiteVariantOption: {
            name: string;
            value: string;
        };
    };
    responses: never;
    parameters: never;
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    siteAnalyticsApi_record: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteAnalyticsBatchDto"];
            };
        };
        responses: {
            /** @description Batch processed without a response body */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_availabilities: {
        parameters: {
            query: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
                variantId: string[];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteAvailabilitiesRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_availability: {
        parameters: {
            query?: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
            };
            header?: never;
            path: {
                variantId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteAvailabilityRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_cartQuote: {
        parameters: {
            query?: {
                locale?: string | null;
                market?: string | null;
            };
            header?: {
                /** @description Token of a signed-in customer. A session from an email link gets the prices in that customer's price list, and the order belongs to the customer. Other sessions get the market prices. An expired session returns 401. */
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCartQuoteReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCartQuoteDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_catalog: {
        parameters: {
            query?: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
            };
            header?: {
                /** @description ETag from an earlier response for the same URL. A match returns 304 without a response body. */
                "If-None-Match"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCatalogRes"];
                };
            };
            /** @description Catalog unchanged for the supplied If-None-Match validator */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_createCheckoutSession: {
        parameters: {
            query?: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
            };
            header: {
                "Idempotency-Key": string;
                /** @description Token of a signed-in customer. A session from an email link gets the prices in that customer's price list, and the order belongs to the customer. Other sessions get the market prices. An expired session returns 401. */
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCheckoutSessionReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutSessionRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCheckoutDetailsApi_read: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutDetailsDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCheckoutDetailsApi_update: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCheckoutUpdateReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutDetailsDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCheckoutDetailsApi_addresses: {
        parameters: {
            query: {
                countryCode?: string;
                query: string;
            };
            header?: never;
            path: {
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutAddressDto"][];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCheckoutDetailsApi_country: {
        parameters: {
            query?: never;
            header: {
                "Idempotency-Key": string;
            };
            path: {
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCheckoutCountryReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutDetailsDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCheckoutDetailsApi_options: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCheckoutOptionsReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutDeliveryOptionsDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCheckoutDetailsApi_prepare: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCheckoutPrepareReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutDetailsDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCheckoutDetailsApi_status: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCheckoutStatusDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_collections: {
        parameters: {
            query?: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
            };
            header?: {
                /** @description ETag from an earlier response for the same URL. A match returns 304 without a response body. */
                "If-None-Match"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteDeliveryCollectionsRes"];
                };
            };
            /** @description Collections unchanged for the supplied If-None-Match validator */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_collection: {
        parameters: {
            query?: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
            };
            header?: {
                /** @description ETag from an earlier response for the same URL. A match returns 304 without a response body. */
                "If-None-Match"?: string | null;
            };
            path: {
                handle: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteDeliveryCollectionDetailRes"];
                };
            };
            /** @description Collection unchanged for the supplied If-None-Match validator */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_product: {
        parameters: {
            query?: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
            };
            header?: {
                /** @description ETag from an earlier response for the same URL. A match returns 304 without a response body. */
                "If-None-Match"?: string | null;
            };
            path: {
                handle: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteDeliveryProductDetailRes"];
                };
            };
            /** @description Product unchanged for the supplied If-None-Match validator */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteProductReviewApi_list: {
        parameters: {
            query?: {
                cursor?: string | null;
                pageSize?: number;
            };
            header?: never;
            path: {
                handle: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteProductReviewPage"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteProductReviewApi_submit: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                handle: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteProductReviewSubmission"];
            };
        };
        responses: {
            /** @description Accepted */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_subscribeStock: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteStockSubscriptionReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteStockSubscriptionRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_storefront: {
        parameters: {
            query?: {
                /**
                 * @description Canonical BCP 47 locale enabled for the selected market.
                 * @example en
                 */
                locale?: string | null;
                /**
                 * @description Market handle. Omit to use the default market.
                 * @example international
                 */
                market?: string | null;
            };
            header?: {
                /** @description ETag from an earlier response for the same URL. A match returns 304 without a response body. */
                "If-None-Match"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteStorefrontRes"];
                };
            };
            /** @description Storefront snapshot unchanged for the supplied If-None-Match validator */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_emailGiftCard: {
        parameters: {
            query?: never;
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCustomerGiftCardDeliveryDto"];
            };
        };
        responses: {
            /** @description Email queued or already queued for this recipient */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Email-link sign-in or live Site credential required */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description No matching gift card was purchased by the customer on this Site */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_listGiftCards: {
        parameters: {
            query?: {
                cursor?: string | null;
                pageSize?: number;
            };
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerGiftCardPageDto"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Email-link sign-in or live Site credential required */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_requestLoginLink: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCustomerLoginLinkReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerLoginLinkRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_listOrders: {
        parameters: {
            query?: {
                offset?: number;
            };
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerOrdersRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_listPrices: {
        parameters: {
            query?: {
                locale?: string | null;
                market?: string | null;
            };
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerPricesRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_createReturn: {
        parameters: {
            query?: never;
            header: {
                "Idempotency-Key": string;
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCustomerReturnCreateReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerReturnRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_cancelReturn: {
        parameters: {
            query?: never;
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path: {
                returnId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerReturnRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_downloadReturnCustomsInvoice: {
        parameters: {
            query?: never;
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path: {
                returnId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description PDF document */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/pdf": string;
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_downloadReturnLabel: {
        parameters: {
            query?: {
                locale?: string | null;
            };
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path: {
                returnId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description PDF document */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/pdf": string;
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_currentSession: {
        parameters: {
            query?: never;
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerIdentityRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_deleteSession: {
        parameters: {
            query?: never;
            header?: {
                "X-Customer-Session"?: string | null;
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerLogoutRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_createSession: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCustomerSessionOrderReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerSessionRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteCustomerApi_createSessionFromLink: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteCustomerSessionLinkReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteCustomerSessionRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_subscribeNewsletter: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SiteNewsletterSubscriptionReq"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteNewsletterSubscriptionRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
    siteDeliveryApi_site: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SiteDeliveryRes"];
                };
            };
            /** @description Bad request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Unauthorized */
            401: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Not found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Conflict */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
            /** @description Internal server error */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["ProblemDetail"];
                };
            };
        };
    };
}
