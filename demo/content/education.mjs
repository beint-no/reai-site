// Educational copy is static; the connected shop and explorer use ReAI delivery data.
export const lessons = [
  {
    slug: "abandoned-checkout",
    shortTitle: ["Avbrutt checkout", "Abandoned checkout"],
    icon: "↩",
    tag: ["LIVE E-POSTFLYT", "LIVE EMAIL FLOW"],
    title: ["Test avbrutt checkout med samtykke.", "Test abandoned checkout with consent."],
    summary: [
      "Start en ekte checkout, legg inn e-post og stopp før betaling.",
      "Start a real checkout, provide email consent and stop before payment.",
    ],
    intro: [
      "Better Integration-Sitet kan ha en aktiv avbrutt-checkout-flyt. Når checkouten har vært inaktiv i fire timer, kan ReAI sende én gjenopprettingsmelding til en kunde som har gjeldende e-postsamtykke.",
      "The Better Integration Site can have an active abandoned-checkout flow. After four hours of inactivity, ReAI can send one recovery message to a customer with current email consent.",
    ],
    steps: [
      ["Åpne et live testprodukt og fortsett til ReAI checkout. Bruk bare en adresse du har lov til å registrere.", "Open a live test product and continue to ReAI checkout. Use only an address you are allowed to register."],
      ["Skriv inn e-post og godta markedsføringssamtykke i checkout. Samtykke utledes aldri bare av at e-postfeltet er fylt ut.", "Enter an email and explicitly grant marketing consent in checkout. Consent is never inferred from completing the email field."],
      ["Lukk checkout uten å betale. Ikke bruk testkort eller fullfør en ordre bare for å utløse flyten.", "Leave checkout without paying. Do not use a test card or complete an order just to trigger the flow."],
      ["Vent til schedulerens firetimersgrense er passert. Flow-rapporten i ReAI viser om hendelsen ble kvalifisert, satt i kø, levert eller undertrykt.", "Wait until the scheduler's four-hour threshold has passed. The ReAI flow report shows whether the event qualified, queued, delivered or was suppressed."],
    ],
    sections: [
      { title: ["Aktivering er per Site", "Activation is per Site"], text: ["Flowen må være aktivert for akkurat Better Integration-Sitet, og tenantens e-postmarkedsføring og markedsføringsavsender må være konfigurert. Denne artikkelen later ikke som om en preview eller et annet Site aktiverer den.", "The flow must be enabled for the Better Integration Site itself, and the tenant's email marketing module and sender must be configured. This article does not pretend that a preview or another Site activates it."] },
      { title: ["Sikkerhetsgrenser", "Safety boundaries"], text: ["ReAI undertrykker meldingen ved betalt eller autorisert kjøp, manglende samtykke, utløpt checkout, manglende aktiv flow eller 24-timers cooldown. Gjenopprettingslenken er signert og checkoutens levetid setter grensen for oppfølging.", "ReAI suppresses the message after a paid or authorised purchase, without consent, after checkout expiry, without an active flow or during the 24-hour cooldown. The recovery link is signed and the checkout lifetime bounds follow-up."] },
    ],
    links: [["/cart/", ["Start fra handlekurven", "Start from the cart"]], ["/learn/newsletter/", ["Samtykke og e-postflyter", "Consent and email flows"]]],
    code: "GET /api/email-marketing/flows\nPUT /api/email-marketing/flows/{id}\n{ \"enabled\": true, \"subject\": null, \"headline\": null, \"body\": null, \"buttonLabel\": null }\n\nEligibility: current consent + 4h inactivity + no completed purchase",
    codeLabel: ["Operator API: aktiver bare etter å ha verifisert Site, avsender og mottaker.", "Operator API: enable only after verifying the Site, sender and recipient."],
  },
  {
    slug: "merchant-checkout",
    shortTitle: ["Merchant checkout", "Merchant checkout"],
    icon: "⌁",
    tag: ["CHECKOUT-MØNSTER", "CHECKOUT PATTERN"],
    title: ["Checkout som blir på butikkens domene.", "Checkout that stays on the store domain."],
    summary: ["Sammenlign komplett hosted checkout med en merchant-side som bruker Site API.", "Compare complete hosted checkout with a merchant page powered by the Site API."],
    intro: ["Vanlig checkout sender kunden direkte til ReAI sin hosted checkout. Merchant checkout sender i stedet en `merchantCheckoutUrl` til en registrert HTTPS-side på butikkdomenet. Siden kan samle kontakt og levering, mens ReAI fortsatt validerer pris, lager, rabatt og betaling.", "Complete hosted checkout sends the shopper directly to ReAI. Merchant checkout supplies a registered HTTPS `merchantCheckoutUrl`. The merchant page can collect contact and delivery details while ReAI still owns price, stock, discounts and payment."],
    steps: [["Velg Merchant checkout i handlekurven.", "Choose Merchant checkout in the cart."], ["Kontroller at URL-en fortsatt er nettbutikk.reai.no/checkout/merchant/.", "Confirm that the URL remains nettbutikk.reai.no/checkout/merchant/."], ["Lagre kontakt og eventuelt levering på merchant-siden.", "Save contact and, when relevant, fulfillment on the merchant page."], ["Fortsett til betaling. Bare betalingssteget forlater merchant-siden.", "Continue to payment. Only the payment step leaves the merchant page."]],
    sections: [{ title: ["To gyldige mønstre", "Two valid patterns"], text: ["Hosted checkout er minst kode og enklest å holde sikkert. Merchant checkout gir mer kontroll over merkevare, kontakt, levering og pickup UI, men krever no-store, CSRF/origin-sjekk, revisjonslåsing og server-side Site-credential.", "Hosted checkout is the smallest and safest integration. Merchant checkout gives more control over brand, contact, delivery and pickup UI, but requires no-store, origin checks, optimistic revisions and a server-side Site credential."] }],
    links: [["/cart/", ["Åpne checkout-valget", "Open the checkout choice"]], ["/learn/payments/", ["Se hosted checkout", "See hosted checkout"]]],
    code: "POST /site/v1/commerce/checkout-sessions\n{\n  \"lines\": [{ \"variantId\": \"<uuid>\", \"quantity\": 1 }],\n  \"returnUrl\": \"https://nettbutikk.reai.no/checkout/return/\",\n  \"merchantCheckoutUrl\": \"https://nettbutikk.reai.no/checkout/merchant/\"\n}",
    codeLabel: ["Merchant checkout bruker fortsatt den serverlagrede Site-nøkkelen.", "Merchant checkout still uses the server-held Site credential."],
  },
  {
    slug: "json-ld",
    shortTitle: ["JSON-LD", "JSON-LD"],
    icon: "{}",
    tag: ["SEO · SITE API", "SEO · SITE API"],
    title: ["Produktdata til riktig JSON-LD.", "Product data into correct JSON-LD."],
    summary: ["Knytt produkt-URL, varianttilbud og butikk sammen uten å finne på fakta.", "Link product URLs, variant offers and the store without inventing facts."],
    intro: ["Produkt- og variantdata kommer fra Site API. Produktet på `/products/<handle>/` publiserer en `Product`-node med canonical URL, API-beskrivelse, bilder, SKU, pris, valuta og tilgjengelighet fra samme variant.", "Product and variant data come from the Site API. `/products/<handle>/` publishes a `Product` node with a canonical URL, API description, images, SKU, price, currency and availability from the same variant."],
    steps: [["Hent publisert produkt med Site API, ikke fra en hardkodet fixture.", "Read the published product from the Site API, not a hardcoded fixture."], ["Bruk samme offentlige URL i `url`, `@id` og `Offer.url`.", "Use the same public URL in `url`, `@id` and `Offer.url`."], ["Deriver `priceCurrency`, `price`, `sku` og `availability` fra hvert API-variantobjekt.", "Derive `priceCurrency`, `price`, `sku` and `availability` from each API variant."], ["Hold preview og testkatalog noindex, og utelat vurderinger, merke eller returvilkår når datakilden ikke leverer dem.", "Keep preview and test catalogs noindex, and omit ratings, brand or return policy when the source does not provide them."]],
    sections: [{ title: ["Lenking er en del av implementasjonen", "Linking is part of the implementation"], text: ["Store-siden peker til produkt-URL-en gjennom `isPartOf`/`WebSite`, mens produktet peker tilbake til nettbutikkens stabile URL. JSON-LD kopierer ikke en annen kundes produktdata og legger ikke til falske review- eller Product-schema-felt.", "The store links to the product URL through `isPartOf`/`WebSite`, while the product links back to the stable store URL. JSON-LD does not copy another customer's product data or add false review or Product schema fields."] }],
    links: [["/products/test-betaling/", ["Se implementasjonen på produktet", "See the product implementation"]], ["/api/?endpoint=product&resource=test-betaling", ["Se API-data", "Inspect the API data"]]],
    code: '<script type="application/ld+json">{\n  "@context": "https://schema.org",\n  "@type": "Product",\n  "url": "https://nettbutikk.reai.no/products/test-betaling/",\n  "offers": [{ "@type": "Offer", "price": 1, "priceCurrency": "NOK", "availability": "https://schema.org/InStock" }]\n}</script>',
    codeLabel: ["Koden er illustrert; verdiene i den publiserte siden kommer fra Site API.", "The snippet is illustrative; published values come from the Site API."],
  },
  {
    slug: "bundles-and-pickup",
    shortTitle: ["Pakker og pickup", "Bundles and pickup"],
    icon: "+",
    tag: ["LIVE DATA · FYSISK VARE", "LIVE DATA · PHYSICAL GOODS"],
    title: ["Pakkeprodukter, lager og hent selv.", "Bundles, inventory and pickup."],
    summary: ["Se hvordan en bundle bruker komponentlager og kan hentes lokalt.", "See how a bundle uses component inventory and can be collected locally."],
    intro: ["Site API leverer bundle-komponentene på varianten. Checkout sender bare bundle-varianten; ReAI ekspanderer komponentene for lager, pris og ordre. Pickup er en egen leveringsmetode og vises bare når handlekurven har fysiske varer.", "The Site API delivers bundle components on the variant. Checkout sends only the bundle variant; ReAI expands components for stock, pricing and the order. Pickup is a separate fulfillment method and appears only when the cart contains physical goods."],
    steps: [["Åpne den fysiske demo-varepakken og inspiser komponentlisten.", "Open the physical demo bundle and inspect its component list."], ["Legg pakken i kurven og åpne hosted eller merchant checkout.", "Add the bundle to the cart and open hosted or merchant checkout."], ["Velg sending, hentested eller lokal pickup når Site-et har dette konfigurert.", "Choose shipping, a pickup point or local pickup when the Site has it configured."], ["Endre antall og kontroller at tilgjengelig kapasitet følger den knappeste komponenten.", "Change quantity and verify capacity follows the scarcest component."]],
    sections: [{ title: ["Testgrense", "Test boundary"], text: ["Den nåværende Better Integration-katalogen består hovedsakelig av digitale testprodukter. Demoen har derfor en egen fysisk/bundle-seed og en simulert pickup-lab; ikke presenter digitale testprodukter som varer som kan hentes.", "The current Better Integration catalog is mostly digital test products. The demo therefore has a separate physical/bundle seed and a simulated pickup lab; never present digital test products as items that can be collected."] }],
    links: [["/scenarios/fulfillment/", ["Åpne pickup- og bundle-laben", "Open the pickup and bundle lab"]], ["/learn/shipping/", ["Les om levering", "Read about fulfillment"]]],
    code: "GET /site/v1/commerce/products/{handle}\n\nvariant.bundle.items[] -> component variant UUID + quantity\nPOST /site/v1/commerce/checkout-sessions\n{ \"lines\": [{ \"variantId\": \"<bundle variant UUID>\", \"quantity\": 1 }] }",
    codeLabel: ["Bundle-komponenter skal ikke ekspanderes i nettleseren før checkout.", "Do not expand bundle components in the browser before checkout."],
  },
  {
    slug: "back-in-stock",
    shortTitle: ["Lagervarsel", "Stock alerts"],
    icon: "↺",
    tag: ["SITE API", "SITE API"],
    title: [
      "Varsle når riktig variant er tilbake.",
      "Notify when the right variant returns.",
    ],
    summary: [
      "Ett varsel for en utsolgt variant, med eget samtykke.",
      "One alert for a sold-out variant, with separate consent.",
    ],
    intro: [
      "Kunden velger akkurat den utsolgte størrelsen eller fargen hun ønsker. ReAI lagrer forespørselen og kan sende varselet gjennom virksomhetens konfigurerte e-postflyt.",
      "The shopper selects the sold-out size or color they want. ReAI records the request and can send the alert through the business’s configured email flow.",
    ],
    steps: [
      [
        "Aktiver e-postmarkedsføring og en back-in-stock-flyt for virksomheten i ReAI. Aktiver deretter stockNotificationsEnabled i starterens store-content.js.",
        "Enable email marketing and a back-in-stock flow for the business in ReAI. Then enable stockNotificationsEnabled in the starter’s store-content.js.",
      ],
      [
        "Vis skjemaet bare for publiserte, utsolgte varianter. Kunden oppgir e-post og samtykker til ett lagervarsel.",
        "Show the form only for published, sold-out variants. The shopper enters an email and consents to one stock notification.",
      ],
      [
        "Worker sender variantId, email og consent med den serverlagrede Site-nøkkelen og newsletter:subscribe-tilgang.",
        "The Worker sends variantId, email and consent with the server-held Site credential and newsletter:subscribe scope.",
      ],
      [
        "Flyten følger lagerstatus og sender varselet når varianten kan kjøpes. Gjentatte forespørsler lager ikke flere ventende varsler for samme variant og adresse.",
        "The flow follows availability and sends the alert when the variant can be bought. Repeated requests do not create multiple pending alerts for the same variant and address.",
      ],
    ],
    sections: [
      {
        title: ["Eget samtykke", "Separate consent"],
        text: [
          "Et lagervarsel melder ikke kunden på nyhetsbrevet. Ventende forespørsler utløper etter 180 dager. Kontakt virksomheten for å trekke tilbake forespørselen.",
          "A stock alert does not subscribe the shopper to the newsletter. Pending requests expire after 180 days. Contact the business to withdraw the request.",
        ],
      },
      {
        title: ["Ingen tomme løfter", "No empty promises"],
        text: [
          "Starteren skjuler skjemaet som standard. Vis det først når utsendelse er konfigurert. API-et avviser varianter som kan kjøpes og virksomheter uten en aktiv varslingsflyt.",
          "The starter hides the form by default. Show it once sending is configured. The API rejects available variants and businesses without an active notification flow.",
        ],
      },
    ],
    links: [
      [
        "/designs/starter/",
        ["Se den ferdige starteren", "See the complete starter"],
      ],
      [
        "/learn/newsletter/",
        ["Nyhetsbrev og velkomstflyt", "Newsletter and welcome flow"],
      ],
    ],
    code: 'POST /site/v1/commerce/stock-subscriptions\nAuthorization: Bearer <server-only Site credential>\n\n{ "email": "you@example.com", "variantId": "<published sold-out variant UUID>", "consent": true }\n\n200 { "accepted": true }',
    codeLabel: [
      "Svaret avslører ikke hvem som allerede har registrert seg.",
      "The response does not reveal who already subscribed.",
    ],
  },
  {
    slug: "newsletter",
    shortTitle: ["Samtykke", "Consent"],
    icon: "@",
    tag: ["SITE API", "SITE API"],
    title: ["E-postpåmelding, med samtykke.", "Email signup, with consent."],
    summary: [
      "En liten form. Et eksplisitt samtykke, lagret hos Site-eieren.",
      "A small form. Explicit consent, recorded for the Site owner.",
    ],
    intro: [
      "La besøkende be om nyheter fra virksomheten. Worker sender påmeldingen til ReAI med en avgrenset Site-nøkkel; samtykket lagres i kunderegisteret.",
      "Let visitors ask for news from the business. The Worker submits the signup using a scoped Site credential; consent is stored in the customer register.",
    ],
    steps: [
      [
        "Oppgi e-post og kryss selv av for nyhetsbrev fra den navngitte virksomheten.",
        "Enter an email and explicitly opt in to news from the named business.",
      ],
      [
        "Worker validerer en begrenset forespørsel og bruker newsletter:subscribe. Nøkkelen vises aldri i nettleseren.",
        "The Worker validates a bounded request and uses newsletter:subscribe. The credential never reaches the browser.",
      ],
      [
        "ReAI gjenbruker en eksisterende kontakt eller oppretter en ny, uten å overskrive eksisterende kundedetaljer.",
        "ReAI reuses an existing contact or creates one without overwriting existing customer details.",
      ],
      [
        "Du får samme kvittering for ny og eksisterende kontakt. Nytt samtykke kan starte en konfigurert velkomstflyt; påmeldingen oppretter ingen rabatt.",
        "New and existing contacts receive the same receipt. New consent may start a configured welcome flow; signup creates no discount.",
      ],
    ],
    sections: [
      {
        title: ["Samtykke er ikke en kampanje", "Consent is not a campaign"],
        text: [
          "Dette API-et registrerer ønsket om nyhetsbrev. En konfigurert velkomstflyt kan legge e-post i kø ved nytt samtykke; påmeldingen oppretter ingen rabatt. Virksomheten konfigurerer utsendelse og håndterer tilbaketrekking av samtykke. I demoen kan du kontakte post+owner@reai.no for å trekke det tilbake.",
          "This API records a newsletter request. New consent may queue a configured welcome flow; signup creates no discount. The business configures sending and handles consent withdrawal. In this demo, contact post+owner@reai.no to withdraw consent.",
        ],
      },
      {
        title: ["Gjenta uten duplikater", "Repeat without duplicates"],
        text: [
          "Gjentatte påmeldinger er idempotente. Svaret avslører ikke om adressen allerede var en kunde. Avkrysningsboksen er tom til brukeren velger den, og consent må være true.",
          "Repeated subscriptions are idempotent. The response does not reveal whether the address was already a customer. The checkbox starts unchecked and consent must be true.",
        ],
      },
    ],
    links: [
      ["/#newsletter", ["Prøv påmeldingsskjemaet", "Try the signup form"]],
      ["/privacy/", ["Personvern og samtykke", "Privacy and consent"]],
    ],
    code: 'POST /site/v1/newsletter/subscriptions\nAuthorization: Bearer <server-only Site credential>\n\n{ "email": "you@example.com", "consent": true }\n\n200 { "accepted": true }',
    codeLabel: [
      "Ingen markedparameter er nødvendig. Site-nøkkelen bestemmer eieren.",
      "No market parameter is needed. The Site credential identifies the owner.",
    ],
  },

  {
    slug: "payments",
    shortTitle: ["Betaling", "Payments"],
    icon: "↗",
    tag: ["EKTE CHECKOUT", "REAL CHECKOUT"],
    title: [
      "Checkout med Adyen og flere betalingsmåter.",
      "Checkout with Adyen and multiple payment methods.",
    ],
    summary: [
      "ReAI tar kurven videre til Adyen, med betalingsmåter som passer kunden og butikken.",
      "ReAI takes the cart to Adyen, with payment methods suited to the shopper and merchant.",
    ],
    intro: [
      "Kort, Vipps eller en digital lommebok? Butikken leverer kurven. ReAI og Adyen håndterer resten av betalingsflyten.",
      "Card, Vipps or a digital wallet? The store supplies the cart. ReAI and Adyen handle the payment flow.",
    ],
    steps: [
      [
        "Velg en variant og legg den i kurven.",
        "Choose a variant and add it to the cart.",
      ],
      [
        "Worker oppretter en checkout med en unik idempotensnøkkel. ReAI validerer pris og tilgjengelighet.",
        "The Worker creates a checkout with a unique idempotency key. ReAI validates prices and availability.",
      ],
      [
        "Hosted checkout samler kundeopplysninger og viser tilgjengelige betalingsmåter. Adyen håndterer betalingsopplysningene.",
        "Hosted checkout collects customer details and shows available payment methods. Adyen handles payment details.",
      ],
      [
        "ReAI følger betalingsstatus. En retur til butikken beviser ikke at betalingen er fullført.",
        "ReAI tracks payment status. Returning to the store does not prove payment succeeded.",
      ],
    ],
    sections: [
      {
        title: ["Betalingsmenyen", "The payment menu"],
        text: [
          "Denne demoens merchant-oppsett tilbyr kort (Visa, Mastercard og American Express), Vipps, Apple Pay, Google Pay og Klarna (betal senere og delbetaling). Hvilke valg som faktisk vises, avhenger av enhet, nettleser, kunde, land og merchant-konfigurasjon. Checkout viser fasiten.",
          "This demo’s merchant configuration offers cards (Visa, Mastercard and American Express), Vipps, Apple Pay, Google Pay and Klarna (pay later and installments). Actual availability depends on device, browser, shopper, country and merchant configuration. Checkout is authoritative.",
        ],
      },
      {
        title: [
          "Et nettsted trenger ikke å behandle kortdata",
          "A website does not need to handle card data",
        ],
        text: [
          "Site-nøkkelen blir på Worker. Nettleseren sender variant-ID og antall, aldri en pris som ReAI må stole på. Den åpner kun checkout-URL-en fra den godkjente ReAI-serveren. Hosted checkout håndterer betalingsvalg og eventuelle ekstra autentiseringstrinn.",
          "The Site credential stays on the Worker. The browser sends variant IDs and quantities, never a price ReAI must trust. It opens only the checkout URL from the approved ReAI server. Hosted checkout handles payment selection and any additional authentication steps.",
        ],
      },
      {
        title: [
          "Et demo-domene gjør ikke betalingen til en test",
          "A demo domain does not make a payment a test",
        ],
        text: [
          "Adyen TEST og LIVE er ulike betalingsmiljøer. Et preview-domene eller en tenant med «test» i navnet bytter ikke betalingsmiljø. Se betalingsmodus og mottaker før checkout. Du kan utforske kurv og checkout uten å fullføre en betaling.",
          "Adyen TEST and LIVE are separate payment environments. A preview domain or a tenant with “test” in its name does not change the payment environment. Check the payment mode and recipient before checkout. You can explore the cart and checkout without completing a payment.",
        ],
      },
    ],
    links: [
      ["/cart/", ["Se kurven", "See the cart"]],
      ["/learn/business/", ["Bedrift og faktura", "Business and invoicing"]],
      [
        "https://docs.adyen.com/payment-methods/",
        ["Adyens betalingsmåter", "Adyen payment methods"],
      ],
    ],
    code: 'POST /site/v1/commerce/checkout-sessions?market=default&locale=nb-NO\nIdempotency-Key: <unique UUID>\n\n{ "lines": [{ "variantId": "<public variant UUID>", "quantity": 1 }],\n  "returnUrl": "https://nettbutikk.reai.no/checkout/return/" }',
    codeLabel: [
      "Kallet fra Worker → ReAI. Site-nøkkelen sendes bare fra serveren.",
      "Worker → ReAI request. The Site credential is sent only from the server.",
    ],
  },
{
  "slug": "checkout-test",
  "shortTitle": [
    "Testkjøp",
    "Test purchase"
  ],
  "icon": "01",
  "tag": [
    "HELE KJØPSFLYTEN",
    "THE COMPLETE PURCHASE FLOW"
  ],
  "title": [
    "Test fra handlekurv til ordre og kvittering.",
    "Test from cart to order and receipt."
  ],
  "summary": [
    "Testbeløp på 1, 10 og 100 kr. En sjekkliste for kundeopplevelsen og oppfølgingen i ReAI.",
    "Test amounts of 1, 10 and 100 kr. A checklist for the customer experience and follow-up in ReAI."
  ],
  "intro": [
    "Denne nettbutikken bruker ekte checkout. Start med 1 kr for å prøve en liten betaling, eller utforsk frem til betaling uten å fullføre kjøpet. En fullført betaling trekker beløpet og mottas av Better Integration.",
    "This store uses real checkout. Start with 1 kr to try a small payment, or explore up to payment without completing the purchase. Completing payment charges the amount and pays Better Integration."
  ],
  "steps": [
    [
      "Åpne Test betaling. Velg 1, 10 eller 100 kr, legg én variant i kurven og kontroller antall og totalsum.",
      "Open Test a payment. Choose 1, 10 or 100 kr, add one variant to your cart and check quantity and total."
    ],
    [
      "Åpne ReAI checkout. Kontroller at produkt, variant og beløp følger med. Oppgi en e-postadresse du kan motta ordrebekreftelsen på.",
      "Open ReAI checkout. Check that product, variant and amount carry through. Enter an email address where you can receive the order confirmation."
    ],
    [
      "Hvis du vil teste rabatt, bruk REAI-DEMO10 og kontroller den nye totalsummen. Fjern koden for å teste hele beløpet.",
      "To test discounts, use REAI-DEMO10 and check the new total. Remove the code to test the full amount."
    ],
    [
      "Velg en tilgjengelig betalingsmåte. Ikke bruk testkort i LIVE-checkout. Sluttknappen fullfører et ekte kjøp.",
      "Choose an available payment method. Do not use test cards in LIVE checkout. The final button completes a real purchase."
    ],
    [
      "Etter betaling: kontroller resultatet i ReAI checkout. Retur til nettsiden er ikke i seg selv bevis på betalt ordre.",
      "After payment, check the result in ReAI checkout. Returning to the website alone is not proof of a paid order."
    ],
    [
      "Kontroller ordrebekreftelsen på e-post: produkt, beløp, eventuell rabatt og kontaktinformasjon. Ordrebekreftelse er ikke det samme som betalingsstatus.",
      "Check the email order confirmation: product, amount, any discount and contact information. An order confirmation is not the same as payment status."
    ],
    [
      "Selger kontrollerer samme ordre i ReAI: riktig kunde, ordrelinjer, totalsum, betalingsstatus og eventuell faktura. Test betaling skal ikke gi en fysisk sending.",
      "The merchant checks the same order in ReAI: correct customer, lines, total, payment status and any invoice. Test a payment must not create a physical shipment."
    ],
    [
      "Ved en avtalt refusjon kontrollerer selger også refusjonsstatus og regnskapsoppfølging. En retur til butikken eller en klikket refusjonsknapp er ikke bevis på fullført refusjon.",
      "For an agreed refund, the merchant also checks refund status and accounting follow-up. Returning to the store or clicking Refund is not proof of a completed refund."
    ]
  ],
  "sections": [
    {
      "title": [
        "Hva skjer hvis du avbryter?",
        "What happens if you cancel?"
      ],
      "text": [
        "Du kan forlate checkout før betalingen. En handlekurv eller opprettet checkout er ikke en betalt ordre. Prøv også å gå tilbake, endre antall og åpne checkout på nytt. Butikken skal vise ReAIs gjeldende resultat, ikke late som kjøpet lyktes.",
        "You can leave checkout before paying. A cart or created checkout is not a paid order. Also try going back, changing quantity and reopening checkout. The store must show ReAI’s actual outcome rather than pretend the purchase succeeded."
      ]
    },
    {
      "title": [
        "Gavekort med manuell innløsning",
        "Gift cards with manual redemption"
      ],
      "text": [
        "ReAI gavekort kan brukes til å betale for ReAI. Send ordrebekreftelsen til post@reai.no og oppgi kunden eller fakturaen det gjelder. Vi bekrefter betaling før beløpet brukes, og håndterer innløsningen manuelt. Det finnes ingen automatisk saldo eller gavekortkode. Gavekort inngår ikke i testbutikkens prosentrabatter.",
        "ReAI gift cards can pay for ReAI. Email your order confirmation to post@reai.no and identify the customer or invoice. We verify payment before applying the amount and handle redemption manually. There is no automatic balance or gift-card code. Gift cards are excluded from this store’s percentage discounts."
      ]
    },
    {
      "title": [
        "Donasjon til utvikling og åpen kildekode",
        "Donate to development and open source"
      ],
      "text": [
        "Donasjon til ReAI er et frivillig bidrag til Better Integration, ReAIs ideelle utviklingspartner. Partneren utvikler også åpen kildekode, blant annet Thim. Donasjonen gir ingen varer, ReAI-abonnement eller gavekortsaldo. Betalingsmottakeren vises i handlekurven.",
        "Donation to ReAI is a voluntary contribution to Better Integration, ReAI’s nonprofit development partner. The partner also develops open-source software, including Thim. A donation includes no goods, ReAI subscription or gift-card balance. The cart identifies the payment recipient."
      ]
    },
    {
      "title": [
        "B2B og fysisk levering testes separat",
        "Test B2B and physical delivery separately"
      ],
      "text": [
        "Faktura i B2B-checkout oppretter en ubetalt ordre, ikke en kortbetaling. Selger utsteder faktura og følger eventuell EHF-levering og innbetaling videre i ReAI. Produktene her er ikke fysiske; bruk en publisert, fysisk vare når du tester transportør, hentested, lokal henting og fraktetikett.",
        "Invoice in B2B checkout creates an unpaid order, not a card payment. The merchant issues the invoice and follows EHF delivery and payment in ReAI. Products here are not physical; use a published physical item to test carriers, pickup points, store pickup and shipping labels."
      ]
    }
  ],
  "links": [
    [
      "/products/test-betaling/",
      [
        "Velg 1, 10 eller 100 kr",
        "Choose 1, 10 or 100 kr"
      ]
    ],
    [
      "/products/reai-gavekort/",
      [
        "ReAI gavekort",
        "ReAI gift card"
      ]
    ],
    [
      "/products/heia-reai/",
      [
        "Donasjon til ReAI",
        "Donation to ReAI"
      ]
    ],
    [
      "/learn/payments/",
      [
        "Slik fungerer betaling",
        "How payment works"
      ]
    ]
  ],
  "code": "Variant ID + quantity → ReAI checkout\nReAI → price / discount validation → Adyen\nConfirmed outcome → order → email confirmation\nMerchant → payment / invoice / refund follow-up",
  "codeLabel": [
    "Sjekk hvert steg; en checkout-URL alene bekrefter ingen betaling.",
    "Check every step; a checkout URL alone confirms no payment."
  ]
},
  {
    slug: "business",
    shortTitle: ["B2B / EHF", "B2B / EHF"],
    icon: "B2B",
    tag: ["BEDRIFT + FAKTURA", "BUSINESS + INVOICING"],
    title: [
      "B2B-ordre, faktura og EHF.",
      "B2B orders, invoicing and EHF.",
    ],
    summary: [
      "Firmasøk, fakturaordre og EHF via Peppol. En ordre, en sendt faktura og en betaling er tre ulike steg.",
      "Company search, invoice orders and EHF over Peppol. An order, a sent invoice and a payment are three separate steps.",
    ],
    intro: [
      "Trenger bedriften faktura fremfor kortbetaling? Samme checkout kan ta imot begge deler. ReAI knytter ordren til firmaet og følger fakturaen videre.",
      "Does your business need an invoice rather than a card payment? The same checkout can accept both. ReAI connects the order to the company and follows the invoice onward.",
    ],
    steps: [
      [
        "Åpne checkout, velg Bedrift og finn et norsk firma med firmasøket.",
        "Open checkout, choose Company and find a Norwegian company using company search.",
      ],
      [
        "Velg Faktura og kontroller kontaktopplysninger, rabatt og levering. Sluttknappen oppretter en ekte, ubetalt ordre.",
        "Choose Invoice and review contact details, discount and delivery. The final button creates a real, unpaid order.",
      ],
      [
        "Selger behandler ordren og utsteder faktura i ReAI. EHF kan sendes til en mottaker som er registrert i Peppol-nettverket.",
        "The merchant processes the order and issues an invoice in ReAI. EHF can be sent to a recipient registered in the Peppol network.",
      ],
      [
        "Fakturalevering og betaling følges separat. EHF-levering betyr ikke at fakturaen er betalt.",
        "Invoice delivery and payment are tracked separately. EHF delivery does not mean the invoice is paid.",
      ],
    ],
    sections: [
      {
        title: ["EHF er mer enn en PDF", "EHF is more than a PDF"],
        text: [
          "EHF er strukturert elektronisk fakturadata som kan behandles av mottakerens økonomisystem. ReAI støtter norske EHF-fakturaer og kreditnotaer gjennom Peppol. Mottaker må kunne motta dokumenttypen i nettverket; et organisasjonsnummer eller et firmasøk alene er ikke en leveringsbekreftelse.",
          "EHF is structured electronic invoice data that the recipient’s accounting system can process. ReAI supports Norwegian EHF invoices and credit notes through Peppol. The recipient must support the document type in the network; an organization number or company search alone is not a delivery confirmation.",
        ],
      },
      {
        title: [
          "Fra fakturaordre til sendt faktura",
          "From invoice order to sent invoice",
        ],
        text: [
          "Fakturavalg i checkout oppretter en ordre, ikke en ferdig utstedt EHF-faktura. For norske firmakunder med gyldig organisasjonsnummer velger ReAI normalt EHF på ordren. Ved fakturautstedelse forsøkes EHF når det er valgt og støttet. Konfigurert faktura-e-post brukes som alternativ når EHF ikke kan leveres. Selger kan kontrollere faktura og leveringshistorikk i ReAI.",
          "Choosing Invoice in checkout creates an order, not an already-issued EHF invoice. For Norwegian business customers with a valid organization number, ReAI normally selects EHF on the order. On invoice issuance, EHF is attempted when selected and supported. The configured invoice email is used as an alternative when EHF cannot be delivered. The merchant can inspect the invoice and delivery history in ReAI.",
        ],
      },
      {
        title: ["Aktivert i denne demoen", "Enabled in this demo"],
        text: [
          "Bedrift og fakturaordre er aktivert for demoens Site hos Better Integration. Tenanten er allerede EHF-registrert og har en aktiv NOK-mottakerkonto. Dette bekrefter oppsett, ikke at en bestemt utgående faktura er levert. Du kan utforske valg og firmasøk uten å sende en ordre. Fullfører du, er det en ekte ordre — ikke en simulering.",
          "Company checkout and invoice orders are enabled for the demo Site at Better Integration. The tenant is already EHF-registered and has an active NOK receiving account. This confirms configuration, not delivery of a particular outgoing invoice. You can explore the options and company search without submitting an order. Completing checkout creates a real order, not a simulation.",
        ],
      },
      {
        title: [
          "Faktura er ikke Adyen-betaling",
          "An invoice is not an Adyen payment",
        ],
        text: [
          "Fakturaalternativet oppretter en ubetalt ordre uten å trekke kortet via Adyen. Betalingsfrist og mottakerkonto styres av fakturaoppsettet i ReAI. Kort og lommebøker bruker den separate Adyen-flyten. Rabatter og fysisk levering valideres i checkout også for fakturaordrer.",
          "The invoice option creates an unpaid order without charging a card through Adyen. Payment terms and receiving account come from ReAI invoice configuration. Cards and wallets use the separate Adyen flow. Discounts and physical delivery are validated in checkout for invoice orders too.",
        ],
      },
    ],
    links: [
      ["/cart/", ["Utforsk checkout", "Explore checkout"]],
      ["/learn/shipping/", ["Frakt og hent selv", "Shipping and local pickup"]],
      [
        "https://www.anskaffelser.no/kategorispesifik-veiledning/fagsystemer-digitale-anskaffelser/elektronisk-handelsformat-ehf",
        ["DFØ: Slik fungerer EHF", "DFØ: How EHF works"],
      ],
    ],
    code: '# Enable company checkout for one Site (operator only)\nPUT /api/sites/{siteId}/commerce/business-sales\n{ "enabled": true }\n\n# Create the usual Site checkout session.\n# Company search and invoice choice happen in hosted checkout.\n# The merchant issues the invoice later in ReAI;\n# checkout does not submit an EHF invoice itself.',
    codeLabel: [
      "Oppsett bruker management-API-et. Site-nøkkelen gir ingen tilgang til fakturaer eller bankkontoer.",
      "Configuration uses the management API. The Site credential gives no access to invoices or bank accounts.",
    ],
  },
  {
    slug: "shipping",
    shortTitle: ["Frakt", "Shipping"],
    icon: "◇",
    tag: ["INTEGRERT I REAI", "INTEGRATED IN REAI"],
    title: [
      "Frakt, hentesteder og lokal henting med ReAI.",
      "Shipping, pickup points and local pickup with ReAI.",
    ],
    summary: [
      "Bring og PostNord, hentesteder og hent selv hos selger. Ulike leveringsvalg, samme ordre.",
      "Bring and PostNord, pickup points and collection from the merchant. Different delivery choices, one order.",
    ],
    intro: [
      "Frakt er mer enn et tall på siste side. ReAI kobler butikkens prisregler til leveringsmåter, adresse og pakkens egenskaper.",
      "Shipping is more than a number on the last page. ReAI connects merchant price rules to delivery methods, address and parcel details.",
    ],
    steps: [
      [
        "Butikken konfigurerer leveringsmåter og kundepriser per marked.",
        "The merchant configures delivery methods and customer prices per market.",
      ],
      [
        "Checkout vurderer adresse, vekt, pakkemål og leveringsmåte før den viser tilgjengelige valg.",
        "Checkout checks address, weight, parcel dimensions and delivery method before showing eligible options.",
      ],
      [
        "Ved hentested eller pakkeboks velger kunden en lokasjon. ReAI validerer det valgte alternativet.",
        "For pickup points or lockers, the shopper selects a location. ReAI validates the selected option.",
      ],
      [
        "Godkjente leveringsdetaljer lagres med ordren. Forsendelsen bookes senere med egne transportørkontroller.",
        "Accepted delivery details are stored with the order. The shipment is booked later with separate carrier checks.",
      ],
    ],
    sections: [
      {
        title: ["Bring + PostNord", "Bring + PostNord"],
        text: [
          "ReAI støtter kombinasjoner av transportør og leveringstype, blant annet postkasse, hentested, pakkeboks, hjemlevering og bedrift. Ikke alle typer finnes hos begge transportører eller for alle pakker. Butikkhenting kan også konfigureres. Støttede kombinasjoner finnes i management-API-et.",
          "ReAI supports carrier and delivery-method combinations including mailbox, pickup point, parcel locker, home delivery and business. Not every method is available with both carriers or for every parcel. Store pickup can also be configured. Supported combinations are listed in the management API.",
        ],
      },
      {
        title: [
          "Kundepris og transportørkostnad er ulike ting",
          "Customer price and carrier cost are different things",
        ],
        text: [
          "Checkout bruker butikkens konfigurerte priser, eventuell fraktfri grense og vektregel. Dette er ikke et sanntidspristilbud fra transportøren. Lokalt tilgjengelige valg garanterer heller ikke at en fremtidig booking blir godkjent. Hentesteder kontrolleres for det valgte alternativet.",
          "Checkout uses configured merchant prices, any free-shipping threshold and weight rule. This is not a live carrier-cost quote. Locally eligible options also do not guarantee a future booking will be accepted. Pickup locations are checked for the selected option.",
        ],
      },
      {
        title: ["Hent selv hos selger", "Collect from the merchant"],
        text: [
          "Butikkhenting er et eget, gratis leveringsvalg med selgers henteinstruksjoner. Det bruker verken Bring/PostNord-hentested eller transportørbooking. Checkout lagrer henteinstruksjonene på ordren; kunden trenger ingen leveringsadresse for dette valget. Det kan kombineres med kortbetaling eller en B2B-fakturaordre.",
          "Store pickup is a separate, free delivery choice with merchant collection instructions. It uses neither a Bring/PostNord pickup point nor carrier booking. Checkout saves the collection instructions on the order; this option requires no delivery address. It can be combined with card payment or a B2B invoice order.",
        ],
      },
      {
        title: [
          "Hva skjer i akkurat denne demoen?",
          "What happens in this particular demo?",
        ],
        text: [
          "Demoens marked har fire transportørvalg og «Hent selv · kun demo / demo only». Alle nåværende produkter er digitale, så checkout viser ingen leverings- eller hentevalg for disse kurvene. Demo-henting lover ingen fysisk vare eller hentested. En ekte butikk må erstatte henteinstruksjonene med reell adresse og rutiner. Transportørfrakt krever også fraktmodul, avsender, pakkemål og gyldige produktvekter.",
          "The demo market has four carrier methods and “Hent selv · kun demo / demo only”. All current products are digital, so checkout shows no delivery or pickup choices for those carts. Demo pickup promises no physical goods or collection location. A real store must replace the collection instructions with its actual address and process. Carrier shipping also needs the shipping module, sender, parcel dimensions and valid product weights.",
        ],
      },
    ],
    links: [
      [
        "https://app.reai.no/agentsapi/public/ui",
        ["Se fraktkontrakten", "Read the shipping contract"],
      ],
      [
        "/learn/discounts/",
        ["Fraktfrihet og rabattkoder", "Free shipping and discount codes"],
      ],
    ],
    code: "GET /api/sites/shipping-options\nPOST /api/sites/{siteId}/commerce/markets/{marketId}/shipping-methods\nPOST /api/sites/{siteId}/commerce/markets/{marketId}/shipping-methods/pickup\n\n# Management API: authenticated operator, explicit X-Tenant-Id.\n# Shipping selection happens in hosted checkout, not /site/v1 reads.",
    codeLabel: [
      "Oppsett for operatøren. Management-nøkkel skal aldri være i nettsiden.",
      "Operator configuration. A management credential must never be in the website.",
    ],
  },
  {
    slug: "discounts",
    shortTitle: ["Rabatter", "Discounts"],
    icon: "%",
    tag: ["PRØV I CHECKOUT", "TRY IN CHECKOUT"],
    title: [
      "Rabattkoder med prosent, vilkår og samlinger.",
      "Discount codes with rates, conditions and collections.",
    ],
    summary: [
      "Prosent, samlingsregler, minstebeløp og fraktfrihet. ReAI regner — nettleseren gjetter ikke.",
      "Percentages, collection rules, minimum spend and free shipping. ReAI calculates — the browser does not guess.",
    ],
    intro: [
      "Rabattkoder hører hjemme der priser og regler bor. Her kan du prøve både en kode for hele katalogen og en for én samling.",
      "Discount codes belong where prices and rules live. Here you can try both a whole-catalog code and a collection-scoped code.",
    ],
    steps: [
      [
        "Legg et demo-produkt i kurven og åpne ReAI checkout.",
        "Add a demo product to your cart and open ReAI checkout.",
      ],
      [
        "Skriv REAI-DEMO10 i rabattfeltet: 10 % på «Testkjøp og støtte». Gavekort er ikke omfattet.",
        "Enter REAI-DEMO10: 10% off “Test payments & support”. Gift cards are excluded.",
      ],
      [
        "Eller prøv REAI-MAGI20 på Kontormagi: 20 % når kvalifiserende produktlinjer er minst 100 kr før rabatt.",
        "Or try REAI-MAGI20 on Office magic: 20% when eligible product lines total at least 100 kr before discount.",
      ],
      [
        "Se ReAIs nye totalsum. En kode gir ikke automatisk rabatten til produkter utenfor den valgte samlingen.",
        "See the new ReAI total. A code does not automatically discount products outside the selected collection.",
      ],
    ],
    sections: [
      {
        title: ["Tre regler å prøve", "Three rules to try"],
        text: [
          "REAI-DEMO10 gjelder samlingen «Testkjøp og støtte». Gavekort får ingen prosentrabatt. REAI-MAGI20 gjelder bare Kontormagi med minst 100 kr i kvalifiserende produkter. REAI-FRAKT demonstrerer en fraktfri kode uten prosentrabatt; den sparer ingen frakt på disse digitale produktene. Kodene gjelder kun denne demoens marked.",
          "REAI-DEMO10 applies to “Test payments & support”. Gift cards receive no percentage discount. REAI-MAGI20 applies only to Office magic with at least 100 kr in eligible products. REAI-FRAKT demonstrates a free-shipping code without a percentage discount; it saves no shipping on these digital products. Codes apply only to this demo market.",
        ],
      },
      {
        title: ["Planlegg, avgrens og skru av", "Schedule, scope and disable"],
        text: [
          "Management-API-et støtter starttid, sluttid, aktivering, prosent, minstebeløp, samlingsavgrensning og fraktfrihet. Minstebeløpet beregnes av kvalifiserende produktlinjer før rabatt og frakt. En kode kan gi fraktfrihet når den kvalifiserer, også om bare en del av kurven er rabattberettiget.",
          "The management API supports start/end times, enablement, percentage, minimum spend, collection scope and free shipping. Minimum spend counts eligible product lines before discount and shipping. A qualifying code can waive shipping even when only part of the cart qualifies for the product discount.",
        ],
      },
      {
        title: [
          "Førpris er et eget felt",
          "Compare-at price is a separate field",
        ],
        text: [
          "Mandagsmot har en illustrativ sammenligningspris fra ReAI-prislisten. Feltet compareAtPrice er visningsdata, ikke en rabattkode eller bevis på en tidligere salgspris. Produktets price er beløpet før eventuelle checkout-rabatter. Her er begge beløp fiktive demonstrasjoner.",
          "Monday courage has an illustrative reference price from the ReAI price list. compareAtPrice is display data, not a discount code or proof of a previous selling price. The product’s price is the amount before any checkout discount. Both amounts here are fictional demonstrations.",
        ],
      },
      {
        title: [
          "Hvorfor ligger ikke koden i sesjonskallet?",
          "Why is the code not in the session request?",
        ],
        text: [
          "Site API oppretter checkout med variant-ID, antall og retur-URL. Kunden legger til eller fjerner kode i hosted checkout. Butikken beregner ikke rabatten lokalt, og en ugyldig kode blir avvist av ReAI.",
          "The Site API creates checkout from variant IDs, quantities and a return URL. The shopper adds or removes a code in hosted checkout. The store does not calculate discounts locally, and ReAI rejects an invalid code.",
        ],
      },
    ],
    links: [
      ["/collections/kontor-magi/", ["Prøv Kontormagi", "Try Office magic"]],
      [
        "/products/mandagsmot/",
        ["Se sammenligningspris", "See compare-at price"],
      ],
    ],
    code: '# Operator example: scoped code for this Site and market\nPOST /api/sites/{siteId}/commerce/markets/{marketId}/discounts\n{ "code": "REAI-MAGI20", "percentage": 20,\n  "collectionId": "<office-magic collection UUID>",\n  "minimumProductGross": 100, "startsAt": "<ISO instant>" }',
    codeLabel: [
      "Bare management-API-et oppretter regler. Hosted checkout validerer innløsing.",
      "Only the management API creates rules. Hosted checkout validates redemption.",
    ],
  },
  {
    slug: "catalog",
    shortTitle: ["Katalog", "Catalog"],
    icon: "✳",
    tag: ["LIVE PRODUKTDATA", "LIVE PRODUCT DATA"],
    title: [
      "Produkter, varianter og samlinger fra API-et.",
      "Products, variants and collections from the API.",
    ],
    summary: [
      "Varianter, bilder, manuelle og automatiske samlinger, pris og lager — med én datakilde.",
      "Variants, images, manual and automated collections, prices and stock — with one source of truth.",
    ],
    intro: [
      "Produkter administreres i ReAI og publiseres til en bestemt Site. Denne siden lager ikke sin egen parallelle produktdatabase.",
      "Products are managed in ReAI and published to a specific Site. This website does not create a second product database.",
    ],
    steps: [
      [
        "Heia, ReAI! viser én produktidé med variantbeløp 100, 500 og 1 000 kr.",
        "Go, ReAI! shows one product idea with variant amounts of 100, 500 and 1,000 kr.",
      ],
      [
        "Kontormagi er en manuelt valgt, ordnet samling. Alle demo-objekter er en automatisk samling basert på merket ReAI Demo.",
        "Office magic is a manually selected, ordered collection. All demo objects is an automated collection based on the ReAI Demo brand.",
      ],
      [
        "Bilder, metadata og responsive renditions leveres fra ReAI. Fiktive produktillustrasjoner er originalkunst.",
        "Images, metadata and responsive renditions are delivered by ReAI. Fictional product illustrations are original art.",
      ],
      [
        "Produktsiden henter fersk tilgjengelighet. Checkout validerer igjen før betaling.",
        "The product page fetches fresh availability. Checkout validates again before payment.",
      ],
    ],
    sections: [
      {
        title: ["Snapshot eller ett produkt?", "Snapshot or one product?"],
        text: [
          "storefront gir produkter og samlingsmedlemskap fra ett sammenhengende snapshot med catalogVersion. catalog gir hele produktkatalogen; products gir produktlisten. collection gir ordnede, lette produktreferanser. product gir detaljer for én handle. Bruk snapshotet på butikksider og detaljkallet der du trenger det.",
          "storefront returns products and collection membership from one coherent snapshot with catalogVersion. catalog returns the product catalog; products returns the product list. collection gives ordered, lightweight product references. product returns detail for one handle. Use the snapshot for storefront pages and detail calls where needed.",
        ],
      },
      {
        title: [
          "Lager uten å lekke lageret",
          "Availability without exposing the warehouse",
        ],
        text: [
          "Tilgjengelighet leveres som en grov status, ikke interne lagertall. Batch-kallet sjekker opptil 100 publiserte varianter. En handlekurv i nettleseren reserverer ingenting. Sesjonsopprettelse validerer; betalingsstart reserverer lager når varen krever det. Våre digitale demo-produkter er ikke lagerstyrt.",
          "Availability is delivered as a coarse status, not internal stock counts. The batch operation checks up to 100 published variants. A browser cart reserves nothing. Session creation validates; payment initiation reserves inventory when the item requires it. Our digital demo products are not stock-managed.",
        ],
      },
      {
        title: [
          "Pakkeprodukter deler komponentlager",
          "Bundles share component inventory",
        ],
        text: [
          "Site API kan levere bundle.items med komponenttittel, variantvalg, SKU og antall per pakke. Pakken har egen pris og SKU; checkout får pakkens variant-ID og antall, ikke oppsplittede komponenter. ReAI validerer felles komponentbehov i hele kurven. Denne digitale katalogen har ingen lagerpakker; dette er en støttet funksjon forklart med kontrakten.",
          "The Site API can deliver bundle.items with component title, variant options, SKU and quantity per bundle. The bundle has its own price and SKU; checkout receives its variant ID and count, not expanded components. ReAI validates shared component demand across the cart. This digital catalog has no inventory bundles; this is a supported feature explained through the contract.",
        ],
      },
    ],
    links: [
      [
        "/collections/alle-demo-objekter/",
        ["Åpne automatisk samling", "Open automated collection"],
      ],
      ["/products/heia-reai/", ["Prøv varianter", "Try variants"]],
    ],
    code: "GET /site/v1/commerce/storefront?market=default&locale=en\nGET /site/v1/commerce/products/heia-reai?market=default&locale=en\nGET /site/v1/commerce/availability?variantId=<UUID>&variantId=<UUID>\n\n# Public IDs only. No cost, margin or warehouse counts.",
    codeLabel: [
      "Leveringsdata er Site-avgrenset. Hemmelige forretningsdata blir i ReAI.",
      "Delivery data is Site-scoped. Private business data stays in ReAI.",
    ],
  },
  {
    slug: "markets",
    shortTitle: ["Marked", "Markets"],
    icon: "NO / EN",
    tag: ["PRØV SPRÅKKNAPPEN", "TRY THE LANGUAGE BUTTON"],
    title: ["Markeder styrer valuta. Språk styrer tekst.", "Markets select currency. Languages select text."],
    summary: [
      "Marked velger valuta og prisliste. Språk velger oversettelse. De gjør ulike jobber.",
      "Market selects currency and price list. Locale selects translation. They do different jobs.",
    ],
    intro: [
      "Bytt mellom norsk og engelsk her. Designet er det samme; publiserte produkt- og samlingstekster leveres i riktig språk.",
      "Switch between Norwegian and English here. The design stays the same; published product and collection copy is delivered in the selected language.",
    ],
    steps: [
      [
        "site gir tilgjengelige markeder, land, valuta og språk.",
        "site lists available markets, countries, currencies and locales.",
      ],
      [
        "Worker velger default-markedet og et støttet språk fra kundens språkvalg.",
        "The Worker selects the default market and a supported locale from the shopper’s language selection.",
      ],
      [
        "Alle produktkall og checkout bruker samme market og locale.",
        "All product requests and checkout use the same market and locale.",
      ],
      [
        "Dette markedet er Norge med NOK, nb-NO og en. Engelsk oversetter teksten; det konverterer ikke valuta.",
        "This market is Norway with NOK, nb-NO and en. English changes the copy; it does not convert currency.",
      ],
    ],
    sections: [
      {
        title: [
          "Prisliste, land og oversettelser",
          "Price list, country and translations",
        ],
        text: [
          "Et marked kobler nettstedet til en prisliste, valuta, land og støttede språk. Produkt- og samlingsoversettelser vedlikeholdes i ReAI. Statisk læringsinnhold vedlikeholdes i Git. Et språkvalg oppretter ikke automatisk et nytt internasjonalt leveringsmarked.",
          "A market connects the Site to a price list, currency, countries and supported locales. Product and collection translations are maintained in ReAI. Static learning content is maintained in Git. A language selection does not automatically create a new international shipping market.",
        ],
      },
      {
        title: [
          "Beløpet i API-et er allerede klart for visning",
          "The API amount is already ready to display",
        ],
        text: [
          "Leveringsprisen brukes direkte og formateres i markedets valuta. Frontend legger ikke på mva. en gang til. Tenantens avgiftsoppsett og prisliste eies av ReAI; operatøren må velge godkjent avgiftskode og bevare de ønskede visningsbeløpene.",
          "The delivery price is used directly and formatted in the market currency. The frontend does not add VAT a second time. ReAI owns the tenant’s tax setup and price list; the operator must select the approved tax code and preserve the intended display amounts.",
        ],
      },
    ],
    links: [
      ["/shop/?lang=en", ["Se butikken på engelsk", "See the shop in English"]],
      ["/api/?endpoint=site", ["Se markedskontekst", "Inspect market context"]],
    ],
    code: "GET /site/v1/site\nGET /site/v1/commerce/catalog?market=default&locale=nb-NO\nGET /site/v1/commerce/catalog?market=default&locale=en\n\n# Locale changes text. Market determines commerce context.",
    codeLabel: [
      "Demoen har ett marked og to språk — ikke automatisk valutakonvertering.",
      "The demo has one market and two locales — no automatic currency conversion.",
    ],
  },
  {
    slug: "integration",
    shortTitle: ["Integrasjon", "Integration"],
    icon: "{ }",
    tag: ["FRA NETTSIDE TIL PLATTFORM", "FROM WEBSITE TO PLATFORM"],
    title: [
      "Slik kobles butikkdesignet til ReAI.",
      "How a storefront design connects to ReAI.",
    ],
    summary: [
      "Statisk nettsted, Site API, management-API og ordre/regnskap. Hvem gjør hva?",
      "Static website, Site API, management API and orders/accounting. Who does what?",
    ],
    intro: [
      "ReAI er både datakilde og handelsplattform. Nettsiden kan være helt selvstendig, med sitt eget repo og sin egen deploy.",
      "ReAI is both a data source and commerce platform. The website can stay independent, with its own repository and deployment.",
    ],
    steps: [
      [
        "Git eier design, navigasjon og forklaringer. Et rent statisk nettsted trenger ingen commerce-integrasjon.",
        "Git owns design, navigation and explanations. A purely static website needs no commerce integration.",
      ],
      [
        "Management-API-et lar en autorisert operatør vedlikeholde Site, produkter, publisering og handelsregler.",
        "The management API lets an authorized operator manage the Site, products, publication and commerce rules.",
      ],
      [
        "Site API leverer bare denne Sitens publiserte data til Worker. Site-nøkkelen er separat fra brukerens management-nøkkel.",
        "The Site API delivers only this Site’s published data to the Worker. Its credential is separate from a user’s management credential.",
      ],
      [
        "ReAI checkout håndterer kontakt, levering og betalingsstatus. Ordre, faktura og regnskapsoppfølging blir i plattformen.",
        "ReAI checkout handles contact, delivery and payment status. Orders, invoices and accounting follow-up stay in the platform.",
      ],
    ],
    sections: [
      {
        title: [
          "Uavhengig nettsted, felles forretningsdata",
          "Independent website, shared business data",
        ],
        text: [
          "En designendring deployer bare dette nettstedet. Produkt- og prisendringer gjøres i ReAI. En feil i katalogkallet vises som en feil; produksjon bruker aldri en lokal reservekatalog som later som den er live.",
          "A design change deploys only this website. Product and price changes happen in ReAI. A catalog failure is shown as a failure; production never substitutes a local catalog that pretends to be live.",
        ],
      },
      {
        title: ["Kassasystem i samme plattform", "Point of sale in the same platform"],
        text: [
          "ReAI samler nettbutikk, kassasystem og regnskap. Salg i fysisk butikk håndteres i kassasystemet, med kvitteringer, betalinger og regnskapsoppfølging i ReAI. Du trenger ikke en dyr integrasjon mellom et separat kassasystem og regnskapssystem. Site API-et på dette nettstedet er for nettbutikken; kassasystemet brukes i ReAI.",
          "ReAI brings together online commerce, point of sale and accounting. In-store sales are handled by the point of sale, with receipts, payments and accounting follow-up in ReAI. You do not need an expensive integration between separate point-of-sale and accounting systems. The Site API on this website serves the storefront; point of sale is used in ReAI.",
        ],
      },
{
      "title": [
            "HTML først, JavaScript for interaksjon",
            "HTML first, JavaScript for interaction"
      ],
      "text": [
            "Denne butikken sender ferdig HTML fra en Cloudflare Worker. Det trengs ikke en stor JavaScript-app for å vise produkter. Bilder lastes i passende størrelser, og bilder lenger ned på siden lastes ved behov. Kurv, fargevalg og påmelding bruker små skript. Du kan også bruke et annet rammeverk; Site API-et binder deg ikke til dette designet.",
            "This store sends HTML from a Cloudflare Worker. It needs no large JavaScript application to display products. Images use suitable sizes, and images lower on the page load on demand. Small scripts handle the cart, swatches and signup. You can choose another framework; the Site API does not tie you to this design."
      ]
},{
      "title": [
            "Mellomlagre katalog, hent lagerstatus fersk",
            "Cache catalogs, fetch availability fresh"
      ],
      "text": [
            "storefront gir én sammenhengende katalog med produkter og samlinger, slik at du slipper ett kall per samling. Leverings-API-et støtter ETag for katalogdata. Tilgjengelighet hentes separat og uten mellomlagring, gjerne i ett batch-kall for variantene på siden. Checkout validerer pris og lager på nytt. Denne testbutikkens HTML og JSON-svar mellomlagres ikke.",
            "storefront gives one coherent catalog with products and collections, avoiding a request for each collection. The delivery API supports ETags for catalog data. Availability is fetched separately without caching, ideally in one batch for the page’s variants. Checkout revalidates prices and stock. This test store does not cache its HTML or JSON responses."
      ]
},{
      "title": [
            "Hent dataene designet trenger",
            "Fetch the data your design needs"
      ],
      "text": [
            "Bruk produktdetaljer til produktsiden, samlinger til navigasjonen og tilgjengelighet til variantvalg. Beskrivelser leveres både som tekst og som renset HTML. Site API gir nettstedets publiserte data. Andre backend-funksjoner hører til management-API-et og krever autorisert serverkode; en offentlig nettside skal ikke få tilgang til privat regnskap.",
            "Use product details for product pages, collections for navigation and availability for variant selection. Descriptions are delivered as text and sanitized HTML. The Site API exposes the website’s published data. Other backend functions belong to the management API and require authorized server code; a public website must not gain access to private accounting."
      ]
},
      {
        title: [
          "Hva Site API ikke skal gi nettleseren",
          "What the Site API must not give the browser",
        ],
        text: [
          "Intern tenant-ID, kostpris, margin, lagerbeholdning, bank- og regnskapsdata hører ikke hjemme i offentlige leveringsdata. Management-API-et har bredere funksjoner og krever bruker-/tenant-tilgang. API-lekeplassen her viser bare Site-leveringsdata.",
          "Internal tenant IDs, costs, margins, warehouse counts, bank and accounting data do not belong in public delivery data. The management API has wider capabilities and requires user/tenant access. This playground shows only Site delivery data.",
        ],
      },
      {
        title: ["Fra betaling til oppfølging", "From payment to follow-up"],
        text: [
          "En opprettet checkout er ikke en betalt ordre. ReAI håndterer betalingsutfall og videre ordre-/fakturaflyt; bruk plattformens status før levering. Faktura, innbetaling og oppgjør er ulike steg. Adyen-gebyrer og avstemming skal ikke behandles som om en retur-URL automatisk bokførte alt.",
          "A created checkout is not a paid order. ReAI handles payment outcomes and subsequent order/invoice flow; use platform status before fulfillment. Invoice, payment and settlement are different steps. Adyen fees and reconciliation must not be treated as if a return URL automatically posted everything.",
        ],
      },
      {
        title: [
          "Ett privat repo per kunde",
          "One private repository per client",
        ],
        text: [
          "Hver kundes nettsted har egne rettigheter, instruksjoner og deploy. Du kan dele repo-tilgang med kunden og deploye designendringer uten å deploye andre kunders nettsteder.",
          "Each client website has its own permissions, instructions and deployment. You can share repository access with the client and deploy design changes without deploying other clients’ websites.",
        ],
      },
    ],
    links: [
      [
        "/api/",
        ["Utforsk alle leveringskall", "Explore every delivery operation"],
      ],
      [
        "https://github.com/beint-no/reai-site",
        ["Kode og oppsett", "Source and setup"],
      ],
    ],
    code: "Browser → demo Worker → /site/v1/** (Site credential)\nOperator → /api/** + X-Tenant-Id (management credential)\nBrowser → ReAI hosted checkout → Adyen\nReAI → payment status / order / invoice follow-up",
    codeLabel: [
      "To API-grenser, én forretningsplattform.",
      "Two API boundaries, one business platform.",
    ],
  },
];

// Complete operation coverage of the current delivery contract; management is separate.
lessons.push(
  {
    slug: "collections", shortTitle: ["Samlinger", "Collections"], icon: "≡",
    tag: ["SITE API + DESIGN", "SITE API + DESIGN"],
    title: ["Samlinger og kolleksjonssider i ReAI.", "Collections and collection pages in ReAI."],
    summary: ["Manuelle og automatiske samlinger, fra publisering til butikkdesign.", "Manual and automated collections, from publication to storefront designs."],
    intro: ["Samlinger organiserer publiserte produkter. Den samme listen kan bli et rutenett, en kompakt katalog eller en fotohistorie. Designet trenger ikke en egen kopi av produktdataene.", "Collections organize published products. The same list can become a grid, a compact catalog or a photo story. The design needs no separate copy of product data."],
    steps: [
      ["Publiser produkter med offentlige handles og markedspriser.", "Publish products with public handles and market prices."],
      ["Velg produkter og rekkefølge manuelt, eller bruk en automatisk regel i ReAI.", "Choose products and ordering manually, or use an automated rule in ReAI."],
      ["Hent resultatet fra Site API. La nettsiden bestemme presentasjonen.", "Fetch the result from the Site API. Let the website control presentation."]
    ],
    sections: [
      { title: ["Kuratering og regler", "Curation and rules"], text: ["En manuell samling er en valgt, ordnet produktliste. Automatiske samlinger bruker regler; testbutikken samler for eksempel produkter med merket ReAI Demo. ReAI gjør medlemskapet klart før levering. Nettsiden skal ikke tolke reglene på nytt.", "A manual collection is a chosen, ordered list. Automated collections use rules; the test store groups products branded ReAI Demo. ReAI materializes membership before delivery. The website should not evaluate rules again."] },
      { title: ["Prøv ulike visninger", "Try different layouts"], text: ["Index har egenskapsfiltre, søk, prissortering og rutenett/liste. «Utvalgt» gjenoppretter API-rekkefølgen. Søk og sortering skjer her i nettleseren på den leverte samlingen. Famme og Lookbook viser fotobaserte innganger med tydelig merkede testdata.", "Index offers attribute filters, search, price sorting and grid/list layouts. Featured restores API ordering. Search and sorting here operate in the browser on the delivered collection. Famme and Lookbook show photo-based navigation with clearly labelled fixtures."] },
      { id: "filtering", title: ["Filtre fra produktmodellen", "Filters from the product model"], text: ["Site API leverer kategori, produkttype og strukturerte egenskaper. Index og vanlige kolleksjonssider bygger filtre fra denne samlingens produkter. Fargevalg bruker stabile oppførings-ID-er; etiketter kan endres uten at identiteten endres. Flere valg i samme gruppe betyr «eller»; ulike grupper betyr «og». Solgul og ReAI-blå beskriver illustrasjonene i de symbolske testproduktene, ikke fysiske varer.", "The Site API delivers category, product type and structured attributes. Index and standard collection pages build filters from that collection’s products. Color selections use stable entry IDs, so labels can change without changing identity. Choices within a group mean OR; different groups mean AND. Solgul and ReAI-blå describe the symbolic test products’ illustrations, not physical goods."] },
      { title: ["Finn en variant som oppfyller alt", "Find a variant that meets every condition"], text: ["Farge, størrelse, pris og tilgjengelighet må passe samme variant. En blå variant i M skal ikke gi treff fordi en rød variant i S er på lager. Resultattallet teller produkter, og viste priser gjelder variantene som passer valgene. «Kun tilgjengelige» henter fersk tilgjengelighet separat. Filter-URL-er kan deles, og nettleserens tilbakeknapp gjenoppretter valgene.", "Color, size, price and availability must match the same variant. A blue M variant must not match just because a red S variant is in stock. Counts represent products, and displayed prices belong to matching variants. Available only loads fresh availability separately. Filter URLs can be shared, and browser back restores the selections."] },
      { title: ["Medlemskap er ikke lagerstatus", "Membership is not availability"], text: ["En variant kan være utsolgt selv om produktet er i en samling. Hent tilgjengelighet separat; checkout validerer pris og lager igjen. Bruk samme marked og språk for katalog, detaljer og kurv.", "A variant may be sold out while its product belongs to a collection. Fetch availability separately; checkout revalidates price and stock. Use the same market and locale across catalog, details and cart."] }
    ],
    links: [["/designs/collections/", ["Prøv Index", "Try Index"]], ["/designs/lookbook/", ["Prøv Lookbook", "Try Lookbook"]], ["/api/?endpoint=collections", ["Se API-data", "Inspect API data"]]],
    code: "GET /site/v1/commerce/storefront?market=default&locale=nb-NO\nGET /site/v1/commerce/collections/{handle}?market=default&locale=nb-NO\n\nMembership + ordering → grid / list / photo story\nVariant IDs → fresh availability → checkout validation",
    codeLabel: ["Ett medlemskap, flere presentasjoner.", "One membership, several presentations."]
  },
  {
    slug: "commerce-flow", shortTitle: ["Handelsflyt", "Commerce flow"], icon: "→",
    tag: ["REAI PLATTFORM", "REAI PLATFORM"],
    title: ["Fra checkout til ordre, levering og regnskap.", "From checkout to orders, delivery and accounting."],
    summary: ["Fra produktvalg til betaling, levering, faktura og regnskapsoppfølging.", "From product selection to payment, fulfillment, invoicing and accounting follow-up."],
    intro: ["ReAI samler nettbutikk, kassasystem og regnskap. Du kan følge salget i samme plattform. Betaling, levering, faktura og oppgjør er likevel ulike steg med egne statuser.", "ReAI brings together online commerce, point of sale and accounting. You can follow the sale in the same platform. Payment, fulfillment, invoicing and settlement remain separate steps with their own statuses."],
    steps: [
      ["Nettsiden viser publiserte data og samler variant-ID-er og antall.", "The storefront displays published data and collects variant IDs and quantities."],
      ["Checkout validerer og bruker betaling eller tillatt fakturakjøp.", "Checkout validates and uses payment or permitted invoice checkout."],
      ["Selger følger bekreftet ordre og betalingsutfall i ReAI.", "The merchant follows confirmed orders and payment outcomes in ReAI."],
      ["Levering, faktura, refusjon og oppgjør følges opp i plattformen.", "Fulfillment, invoicing, refunds and settlement are followed up in the platform."]
    ],
    sections: [
      { title: ["Betal nå eller selg på kreditt", "Pay now or sell on credit"], text: ["Adyen håndterer konfigurerte betalingsmåter. B2B kan opprette en ubetalt fakturaordre etter firmasøk. Selger utsteder faktura og kan sende EHF senere når mottaker og oppsett tillater det. Fakturaordre skal ikke merkes betalt fordi checkout er fullført.", "Adyen handles configured payment methods. B2B can create an unpaid invoice order after company search. The merchant issues the invoice and can send EHF later when recipient and configuration permit it. An invoice order must not be marked paid merely because checkout completed."] },
      { title: ["Fysisk levering eller digitale varer", "Physical fulfillment or digital products"], text: ["Fysiske varer kan bruke frakt, hentested eller lokal henting når Site-et er satt opp for det. En etikett er ikke bevis på levering. Her er live-produktene digitale: testbetaling leverer ingenting, donasjon er utviklingsstøtte, og gavekort innløses manuelt via post@reai.no etter bekreftet betaling.", "Physical products can use shipping, pickup points or local collection when configured for the Site. A label is not proof of delivery. Live products here are digital: test payments deliver nothing, donations support development and gift cards are manually redeemed through post@reai.no after confirmed payment."] },
      { title: ["Kasse, nettbutikk og regnskap", "Point of sale, storefront and accounting"], text: ["Fysisk salg bruker ReAIs kassasystem; nettbutikken bruker Site API og hosted checkout. Selger håndterer ordre, betalinger og regnskap i ReAI med riktig tilgang og oppsett. Site API eksponerer publiserte butikkdata, ikke privat regnskap. Retur til nettsiden er ikke betalingsbekreftelse; faktura, innbetaling og oppgjør er ulike steg.", "In-store sales use ReAI point of sale; the storefront uses the Site API and hosted checkout. The merchant handles orders, payments and accounting in ReAI with appropriate access and setup. The Site API exposes published store data, not private accounting. Returning to the website does not confirm payment; invoice, payment and settlement are distinct steps."] }
    ],
    links: [["/learn/checkout-test/", ["Test fra 1 kr", "Test from 1 kr"]], ["/designs/trade/", ["Prøv bestillingslisten", "Try the order list"]], ["/learn/shipping/", ["Frakt og henting", "Shipping and pickup"]], ["/learn/business/", ["Faktura og EHF", "Invoice and EHF"]]],
    code: "Storefront → published catalog + variants + availability\nCheckout → payment OR unpaid invoice order\nReAI → order / fulfillment / invoice / refund\nSettlement + reconciliation → accounting\n\nA return URL ≠ confirmed payment\nA label ≠ delivery\nAn invoice order ≠ paid order",
    codeLabel: ["Én plattform, tydelige statuser.", "One platform, explicit statuses."]
  },
  {
    slug: "analytics",
    shortTitle: ["Analyse & UTM", "Analytics & UTM"],
    icon: "↗",
    tag: ["TRAFIKKILDER OG KONVERTERING", "TRAFFIC SOURCES AND CONVERSION"],
    title: ["Personvernvennlig butikkanalyse med standard UTM-parametere.", "Privacy-friendly store analytics with standard UTM parameters."],
    summary: ["Mål økter, handlekurver, kasser, bestillinger og omsetning per kanal, UTM-kilde, kampanje og henvisende domene — uten informasjonskapsler, klikk-ID-er eller persondata.", "Measure sessions, carts, checkouts, orders and revenue by channel, UTM source, campaign and referring domain — without cookies, click IDs or personal data."],
    intro: ["Mål hvilke kanaler, annonsekampanjer, e-poster og henvisende domener som driver besøk og bestillinger i nettbutikken — uten informasjonskapsler, klikk-ID-er eller persondata.", "Measure which channels, ad campaigns, emails and referring domains drive visits and orders in your store — without cookies, click IDs or personal data."],
    steps: [
      ["På første sidevisning leser nettbutikken standard UTM-parametere og eksternt henvisende domene (referrerHost) til en 30-minutters økt i sessionStorage.", "On the first page view, the storefront reads standard UTM parameters and the external referring hostname (referrerHost) into a 30-minute sessionStorage session."],
      ["Anonyme hendelser (page_view, product_view, add_to_cart) sendes gjennom Worker til POST /site/v1/analytics/events med respekt for GPC og DNT.", "Anonymous events (page_view, product_view, add_to_cart) are forwarded through the Worker to POST /site/v1/analytics/events while respecting GPC and DNT."],
      ["Når kassen opprettes, lagres øktens UTM og referrerHost på kasseøkten slik at ordre- og omsetningsattribusjon bevares permanent.", "When checkout starts, the session's UTM tags and referrerHost are snapshotted onto the checkout session so order and revenue attribution is preserved permanently."],
      ["ReAI klassifiserer kanaler på serveren og viser rapporter under /store-analytics og i GET /api/store-analytics.", "ReAI classifies channels server-side and exposes reports in /store-analytics and GET /api/store-analytics."]
    ],
    sections: [
      {
        title: ["Standard UTM og henvisende domene", "Standard UTMs and referring host"],
        text: [
          "På første sidevisning i en 30-minutters økt leser nettbutikken standard UTM-parametere (utm_source, utm_medium, utm_campaign, utm_id, utm_content, utm_term) og eksternt henvisende domene (referrerHost — kun vertsnavn som google.no eller instagram.com, uten sti eller spørring). Rå URL-er, fulle henvisere og klikk-ID-er som fbclid og gclid sendes aldri til ReAI.",
          "On the first page view of a 30-minute session, the storefront reads standard UTM parameters (utm_source, utm_medium, utm_campaign, utm_id, utm_content, utm_term) and the external referring hostname (referrerHost — domain only, such as google.com or instagram.com, without path or query). Raw URLs, full referrers and click IDs such as fbclid and gclid never leave the browser."
        ]
      },
      {
        title: ["Kanalklassifisering på serveren og e-postmarkedsføring", "Server-side channel classification and email marketing"],
        text: [
          "ReAI klassifiserer trafikk på serveren (betalt sosialt, betalt søk, annet betalt, e-post, organisk sosialt, organisk søk, henvisning og direkte), slik at reglene kan forbedres uten å rulle ut nettbutikken på nytt. ReAIs egen e-postmarkedsføring merker lenker automatisk med utm_source=reai og utm_medium=email, så nyhetsbrev og e-postflyter tilskrives direkte.",
          "ReAI classifies channels server-side (paid_social, paid_search, other_paid, email, organic_social, organic_search, referral and direct), so rules can evolve without redeploying storefronts. ReAI's built-in email marketing automatically tags links with utm_source=reai and utm_medium=email, so campaigns and flows are attributed out of the box."
        ]
      },
      {
        title: ["Varig ordreattribusjon og rapporter", "Permanent order attribution and reports"],
        text: [
          "Når kunden starter kassen, lagres første treffs UTM og referrerHost på kasseøkten. Dermed overlever ordre- og omsetningsattribusjon 180-dagers sletting av rå hendelser. Rapportene ligger under /store-analytics i ReAI (Kanaler, UTM-kilder, Kampanjer, Henvisninger) og i GET /api/store-analytics.",
          "When checkout starts, first-touch UTM tags and referrerHost are snapshotted onto the checkout session so order and revenue attribution survives the 180-day raw-event retention window. View reports in ReAI at /store-analytics (Channels, UTM sources, Campaigns, Referrers) or via GET /api/store-analytics."
        ]
      }
    ],
    links: [["/api/", ["Se Site API-kontrakten", "Inspect the Site API contract"]], ["/learn/newsletter/", ["E-post og samtykke", "Email and consent"]], ["/learn/integration/", ["Integrasjon", "Integration"]]],
    code: "POST /site/v1/analytics/events\n{\n  \"events\": [{\n    \"id\": \"...\", \"sessionId\": \"...\", \"kind\": \"page_view\", \"path\": \"/products/example\",\n    \"utmSource\": \"meta\", \"utmMedium\": \"paid_social\", \"utmCampaign\": \"winter_2026\",\n    \"referrerHost\": \"instagram.com\"\n  }],\n  \"emailVisitTracking\": true\n}\n\n→ GET /api/store-analytics → channels, utmSources, campaigns, referrers",
    codeLabel: ["Anonyme hendelser inn, kanaler og kampanjer ut.", "Anonymous events in, channels and campaigns out."]
  }
);

export const operations = [
  [
    "analytics",
    "POST",
    "/site/v1/analytics/events",
    ["Anonyme butikkhendelser med UTM og henvisende domene (uten persondata)", "Anonymous store events with UTM parameters and referrerHost (no personal data)"],
  ],
  [
    "site",
    "GET",
    "/site/v1/site",
    ["Identitet, marked og språk", "Identity, markets and locales"],
  ],
  [
    "storefront",
    "GET",
    "/site/v1/commerce/storefront",
    [
      "Sammenhengende snapshot til butikksider",
      "Coherent snapshot for storefront pages",
    ],
  ],
  [
    "catalog",
    "GET",
    "/site/v1/commerce/catalog",
    ["Publisert katalog og priser", "Published catalog and prices"],
  ],
  [
    "product",
    "GET",
    "/site/v1/commerce/products/{handle}",
    [
      "Detaljer, bilder, varianter og eventuelle pakker",
      "Details, images, variants and optional bundles",
    ],
  ],
  [
    "product-reviews",
    "GET",
    "/site/v1/commerce/products/{handle}/reviews",
    [
      "Publiserte produktanmeldelser og gjennomsnittlig vurdering",
      "Published product reviews and rating summary",
    ],
  ],
  [
    "product-review-submit",
    "POST",
    "/site/v1/commerce/products/{handle}/reviews",
    [
      "Send inn produktanmeldelse til moderering",
      "Submit a product review for moderation",
    ],
  ],
  [
    "collections",
    "GET",
    "/site/v1/commerce/collections",
    ["Publiserte samlinger", "Published collections"],
  ],
  [
    "collection",
    "GET",
    "/site/v1/commerce/collections/{handle}",
    ["Ordnet medlemskap i én samling", "Ordered membership of one collection"],
  ],
  [
    "availability",
    "GET",
    "/site/v1/commerce/availability/{variantId}",
    [
      "Grov tilgjengelighet for én variant",
      "Coarse availability for one variant",
    ],
  ],
  [
    "availabilities",
    "GET",
    "/site/v1/commerce/availability",
    [
      "Grov tilgjengelighet for opptil 100 varianter",
      "Coarse availability for up to 100 variants",
    ],
  ],
  [
    "stock-subscriptions",
    "POST",
    "/site/v1/commerce/stock-subscriptions",
    [
      "Én lagerpåminnelse med eget samtykke og konfigurert flyt",
      "One stock notification with separate consent and a configured flow",
    ],
  ],
  [
    "newsletter",
    "POST",
    "/site/v1/newsletter/subscriptions",
    [
      "E-postpåmelding med eksplisitt samtykke",
      "Email signup with explicit consent",
    ],
  ],
  [
    "cart-quote",
    "POST",
    "/site/v1/commerce/cart-quote",
    [
      "Beregn priser og rabatter uten ordre eller lagerreservasjon",
      "Quote prices and discounts without an order or inventory reservation",
    ],
  ],
  [
    "checkout",
    "POST",
    "/site/v1/commerce/checkout-sessions",
    [
      "Start via kurven; ikke et lesekall",
      "Start through the cart; not a read operation",
    ],
  ],
  [
    "checkout-details",
    "GET",
    "/site/v1/commerce/checkout-sessions/{id}",
    ["Merchant checkoutdetaljer", "Merchant checkout details"],
  ],
  [
    "checkout-update",
    "PATCH",
    "/site/v1/commerce/checkout-sessions/{id}",
    ["Lagre merchant checkout", "Save merchant checkout details"],
  ],
  [
    "checkout-addresses",
    "GET",
    "/site/v1/commerce/checkout-sessions/{id}/address-suggestions",
    ["Adresseforslag for merchant checkout", "Address suggestions for merchant checkout"],
  ],
  [
    "checkout-country",
    "POST",
    "/site/v1/commerce/checkout-sessions/{id}/change-country",
    ["Bytt land og pristilbud", "Change country and price quote"],
  ],
  [
    "checkout-options",
    "POST",
    "/site/v1/commerce/checkout-sessions/{id}/delivery-options",
    ["Levering og pickup i merchant checkout", "Delivery and pickup in merchant checkout"],
  ],
  [
    "checkout-prepare",
    "POST",
    "/site/v1/commerce/checkout-sessions/{id}/prepare-payment",
    ["Forbered betaling fra merchant checkout", "Prepare payment from merchant checkout"],
  ],
  [
    "checkout-status",
    "GET",
    "/site/v1/commerce/checkout-sessions/{id}/status",
    ["Checkoutstatus fra backend, uten persondata", "Backend checkout status, without personal data"],
  ],
  [
    "customer-login-link",
    "POST",
    "/site/v1/customer/login-links",
    ["Engangslenke for innlogging på e-post", "Email a one-time sign-in link"],
  ],
  [
    "customer-session-create",
    "POST",
    "/site/v1/customer/sessions",
    ["Logg inn med e-post og ordrenummer", "Sign in with email and order number"],
  ],
  [
    "customer-session-link",
    "POST",
    "/site/v1/customer/sessions/link",
    ["Bytt innloggingslenke mot kundesesjon", "Exchange a sign-in link for a customer session"],
  ],
  [
    "customer-session",
    "GET",
    "/site/v1/customer/session",
    ["Innlogget kundes profil", "Signed-in customer profile"],
  ],
  [
    "customer-session-delete",
    "DELETE",
    "/site/v1/customer/session",
    ["Logg ut kundesesjonen", "Sign out the customer session"],
  ],
  [
    "customer-orders",
    "GET",
    "/site/v1/customer/orders",
    ["Kundens ordre, sporing og returer", "Customer orders, tracking and returns"],
  ],
  [
    "customer-prices",
    "GET",
    "/site/v1/customer/prices",
    ["Kundens egne priser etter innlogging med e-postlenke", "The customer's own prices after signing in by email link"],
  ],
  [
    "customer-gift-cards",
    "GET",
    "/site/v1/customer/gift-cards",
    ["Se egne kjøpte gavekort etter innlogging med e-postlenke", "View purchased gift cards after signing in by email link"],
  ],
  [
    "customer-gift-card-delivery",
    "POST",
    "/site/v1/customer/gift-card-deliveries",
    ["Send et kjøpt gavekort til mottakeren på e-post", "Email a purchased gift card to its recipient"],
  ],
  [
    "customer-return",
    "POST",
    "/site/v1/customer/returns",
    ["Send retur, bytte eller tilgodelapp", "Submit a return, exchange or store credit"],
  ],
  [
    "customer-return-cancel",
    "DELETE",
    "/site/v1/customer/returns/{returnId}",
    ["Avbryt en ubrukt returforespørsel", "Cancel an unused return request"],
  ],
  [
    "customer-return-label",
    "GET",
    "/site/v1/customer/returns/{returnId}/label",
    ["Returetikett eller QR-ark som PDF", "Return label or QR sheet as PDF"],
  ],
  [
    "customer-return-customs",
    "GET",
    "/site/v1/customer/returns/{returnId}/customs-invoice",
    ["Tollfaktura for internasjonal retur", "Customs invoice for an international return"],
  ],
];
