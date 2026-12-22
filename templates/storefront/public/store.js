import {
  quantityControl,
  undoControl,
  rememberCartFocus,
  restoreCartFocus,
} from "./assets/cart-controls.js";
import { humanToken, spendHumanToken } from "./assets/turnstile.js";
const CART_KEY = "reai-storefront-cart-v1";
const CHECKOUT_KEY = "reai-storefront-checkout-key-v1";
const SESSION_KEY = "reai-storefront-session-v1";
const UUID =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
const nb = /^(?:nb|nn|no)(?:-|$)/i.test(document.documentElement.lang);
const text = nb
  ? {
      outOfStock: "Utsolgt",
      stockLimit: (n) => `Bare ${n} kan kjøpes. Reduser antallet.`,
      added: "Lagt i handlekurven.",
      renewalChanged: "Kontroller kjøpsmåten. Fjern varen og legg den i handlekurven på nytt.",
      differentInterval: "Abonnementer med ulike betalingsintervaller må kjøpes hver for seg.",
      changePurchase: "Fjern varen fra handlekurven før du velger en annen kjøpsmåte.",
      saveError: "Nettleseren kunne ikke lagre handlekurven.",
      empty: "Handlekurven er tom.",
      unavailable: "Utilgjengelig produkt",
      removeToContinue: "Fjern produktet for å fortsette",
      quantity: "Antall for",
      remove: "Fjern",
      total: "Estimert totalsum",
      loading: "Laster handlekurven…",
      cartError: "Handlekurven kunne ikke lastes. Prøv igjen.",
      retry: "Prøv igjen",
      checkout: "Gå til kassen",
      opening: "Åpner kassen…",
      checkoutError: "Kunne ikke starte kassen.",
      signingUp: "Sender påmelding…",
      signupSuccess: "Påmeldingen er mottatt.",
      signupError: "Påmelding er midlertidig utilgjengelig. Prøv igjen senere.",
      subscribe: "Meld meg på",
    }
  : {
      outOfStock: "Out of stock",
      stockLimit: (n) => `Only ${n} can be purchased. Reduce the quantity.`,
      added: "Added to cart.",
      renewalChanged: "Check the purchase option. Remove this item and add it again.",
      differentInterval: "Buy subscriptions with different billing intervals separately.",
      changePurchase: "Remove this item from the cart before changing how you buy it.",
      saveError: "Your browser could not save the cart.",
      empty: "Your cart is empty.",
      unavailable: "Unavailable product",
      removeToContinue: "Remove this item to continue",
      quantity: "Quantity for",
      remove: "Remove",
      total: "Estimated total",
      loading: "Loading cart…",
      cartError: "The cart could not be loaded. Please try again.",
      retry: "Try again",
      checkout: "Continue to checkout",
      opening: "Opening checkout…",
      checkoutError: "Checkout could not be started.",
      signingUp: "Submitting…",
      signupSuccess: "Your signup has been received.",
      signupError: "Signup is temporarily unavailable. Please try again later.",
      subscribe: "Subscribe",
    };
const context = new URLSearchParams();
for (const key of ["market", "locale"]) {
  const value =
    document.body.dataset[key === "market" ? "storeMarket" : "storeLocale"];
  if (value) context.set(key, value);
}
const route = (path) =>
  `${document.body.dataset.storeBase || ""}${path}${context.size ? "?" + context : ""}`;
const money = (amount, formatContext) =>
  new Intl.NumberFormat(formatContext.locale, {
    style: "currency",
    currency: formatContext.currency,
  }).format(amount);

const analyticsEnabled = () =>
  !["localhost", "127.0.0.1", "[::1]"].includes(location.hostname) &&
  !location.hostname.endsWith(".workers.dev") &&
  navigator.globalPrivacyControl !== true &&
  navigator.doNotTrack !== "1";

const cleanTag = (value, max) => {
  if (typeof value !== "string") return undefined;
  const trimmed = value.trim().slice(0, max).trim();
  return trimmed || undefined;
};

const cleanReferrerHost = (value) => {
  if (typeof value !== "string" || !value) return undefined;
  try {
    const host = new URL(value).hostname.toLowerCase().replace(/^www\./, "");
    const own = location.hostname.toLowerCase().replace(/^www\./, "");
    return host && host !== own && host.length <= 253 ? host : undefined;
  } catch {
    return undefined;
  }
};

function currentLandingAttribution(includeReferrer) {
  const params = new URL(location.href).searchParams;
  const out = {};
  const utmSource = cleanTag(params.get("utm_source"), 100);
  const utmMedium = cleanTag(params.get("utm_medium"), 100);
  const utmCampaign = cleanTag(params.get("utm_campaign"), 150);
  const utmId = cleanTag(params.get("utm_id"), 100);
  const utmContent = cleanTag(params.get("utm_content"), 150);
  const utmTerm = cleanTag(params.get("utm_term"), 150);
  const referrerHost = includeReferrer
    ? cleanReferrerHost(document.referrer)
    : undefined;
  if (utmSource) out.utmSource = utmSource;
  if (utmMedium) out.utmMedium = utmMedium;
  if (utmCampaign) out.utmCampaign = utmCampaign;
  if (utmId) out.utmId = utmId;
  if (utmContent) out.utmContent = utmContent;
  if (utmTerm) out.utmTerm = utmTerm;
  if (referrerHost) out.referrerHost = referrerHost;
  return out;
}

let analyticsSession = null;
function initAnalyticsSession() {
  if (analyticsSession) return analyticsSession;
  let id = crypto.randomUUID();
  let existingSession = false;
  let attr = null;
  try {
    const raw = sessionStorage.getItem(SESSION_KEY);
    if (raw) {
      if (UUID.test(raw)) {
        id = raw;
        existingSession = true;
      } else {
        const saved = JSON.parse(raw);
        if (
          saved &&
          UUID.test(saved.id) &&
          Date.now() - saved.at < 30 * 60 * 1000 &&
          saved.at <= Date.now()
        ) {
          id = saved.id;
          existingSession = true;
          if (
            saved.attr &&
            typeof saved.attr === "object" &&
            Object.keys(saved.attr).length
          )
            attr = saved.attr;
        }
      }
    }
    const resolvedAttr = attr || currentLandingAttribution(!existingSession);
    analyticsSession = { id, attr: resolvedAttr };
    sessionStorage.setItem(
      SESSION_KEY,
      JSON.stringify({
        id,
        at: Date.now(),
        ...(Object.keys(resolvedAttr).length ? { attr: resolvedAttr } : {}),
      }),
    );
    return analyticsSession;
  } catch {
    analyticsSession = { id, attr: currentLandingAttribution(true) };
    return analyticsSession;
  }
}

function checkoutAnalytics() {
  if (!analyticsEnabled()) return {};
  const session = initAnalyticsSession();
  return { analyticsSessionId: session.id, ...session.attr };
}

function trackEvent(kind, extra = {}) {
  if (!analyticsEnabled()) return;
  const session = initAnalyticsSession();
  const event = {
    id: crypto.randomUUID(),
    sessionId: session.id,
    kind,
    path: location.pathname || "/",
    ...extra,
  };
  if (kind === "page_view") {
    const recipient = new URL(location.href).searchParams.get(
      "campaign_recipient",
    );
    if (recipient && UUID.test(recipient)) event.campaignRecipient = recipient;
    Object.assign(event, session.attr);
  }
  fetch(route("/reai/analytics"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ events: [event], emailVisitTracking: true }),
    keepalive: true,
  }).catch(() => {});
}

function checkoutIdempotencyKey() {
  try {
    const existing = sessionStorage.getItem(CHECKOUT_KEY);
    if (existing && UUID.test(existing)) return existing;
    const created = crypto.randomUUID();
    sessionStorage.setItem(CHECKOUT_KEY, created);
    return created;
  } catch {
    return crypto.randomUUID();
  }
}

function clearCheckoutKey() {
  try {
    sessionStorage.removeItem(CHECKOUT_KEY);
  } catch {
    // Ignore storage restriction errors.
  }
}

function checkoutLines(cart) {
  return cart.map(({ variantId, quantity, subscriptionPlanId }) => ({ variantId, quantity, subscriptionPlanId }));
}

function readCart() {
  try {
    const value = JSON.parse(localStorage.getItem(CART_KEY) || "[]");
    const rows = new Map();
    if (Array.isArray(value))
      for (const item of value) {
        if (
          UUID.test(item?.variantId) &&
          Number.isInteger(item.quantity) &&
          item.quantity > 0 &&
          item.quantity <= 20 &&
          ((item.subscriptionPlanId == null && item.subscriptionIntervalMonths == null) ||
            (UUID.test(item.subscriptionPlanId) && Number.isInteger(item.subscriptionIntervalMonths) &&
              item.subscriptionIntervalMonths >= 1 && item.subscriptionIntervalMonths <= 12))
        )
          rows.set(item.variantId, {
            variantId: item.variantId,
            subscriptionPlanId: item.subscriptionPlanId ?? undefined,
            subscriptionIntervalMonths: item.subscriptionIntervalMonths ?? undefined,
            quantity: Math.min(
              20,
              (rows.get(item.variantId)?.quantity || 0) + item.quantity,
            ),
          });
      }
    return [...rows.values()];
  } catch {
    return [];
  }
}
function saveCart(cart) {
  localStorage.setItem(CART_KEY, JSON.stringify(cart));
  clearCheckoutKey();
  updateCount(cart);
}
function updateCount(cart = readCart()) {
  document
    .querySelectorAll("[data-cart-count]")
    .forEach(
      (node) =>
        (node.textContent = String(
          cart.reduce((sum, item) => sum + item.quantity, 0),
        )),
    );
}
updateCount();

const productPageNode = document.querySelector("[data-analytics-product-id]");
const pageProductId = productPageNode?.dataset.analyticsProductId;
trackEvent("page_view");
if (pageProductId && UUID.test(pageProductId)) {
  trackEvent("product_view", { productId: pageProductId });
}

const dialog = document.querySelector("[data-cart-dialog]");
let opener;
async function openCart(source) {
  if (!dialog) {
    location.assign(route("/cart"));
    return;
  }
  opener = source;
  if (!dialog.open) dialog.showModal();
  await loadCart();
}
document.querySelectorAll("[data-open-cart]").forEach((link) =>
  link.addEventListener("click", (event) => {
    if (
      !dialog ||
      event.metaKey ||
      event.ctrlKey ||
      event.shiftKey ||
      event.altKey
    )
      return;
    event.preventDefault();
    openCart(link);
  }),
);
document
  .querySelector("[data-close-cart]")
  ?.addEventListener("click", () => dialog.close());
dialog?.addEventListener("close", () => opener?.focus());
dialog?.addEventListener("click", (event) => {
  const box = dialog.getBoundingClientRect();
  if (
    event.target === dialog &&
    (event.clientX < box.left ||
      event.clientX > box.right ||
      event.clientY < box.top ||
      event.clientY > box.bottom)
  )
    dialog.close();
});
document.querySelectorAll("[data-add-to-cart]").forEach((form) =>
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const button = form.querySelector('button[type="submit"]');
    const selected = form.elements.variantId.selectedOptions?.[0];
    if (button.disabled || selected?.dataset.outOfStock === "true") return;
    const variantId = form.elements.variantId.value,
      quantity = Number(form.elements.quantity.value);
    if (
      !UUID.test(variantId) ||
      !Number.isInteger(quantity) ||
      quantity < 1 ||
      quantity > 20
    )
      return;
    const cart = readCart(),
      existing = cart.find((item) => item.variantId === variantId);
    const message = form.querySelector("[data-add-message]");
    const choice = form.querySelector("[data-purchase-for]:not([hidden]) input:checked");
    const subscriptionPlanId = choice?.value || undefined;
    const subscriptionIntervalMonths = subscriptionPlanId ? Number(choice.dataset.months) : undefined;
    if (existing && existing.subscriptionPlanId !== subscriptionPlanId) {
      message.textContent = text.changePurchase;
      return;
    }
    if (subscriptionIntervalMonths && cart.some((item) =>
      item.subscriptionIntervalMonths && item.subscriptionIntervalMonths !== subscriptionIntervalMonths
    )) {
      message.textContent = text.differentInterval;
      return;
    }
    if (existing)
      existing.quantity = Math.min(existing.quantity + quantity, 20);
    else cart.push({ variantId, quantity, subscriptionPlanId, subscriptionIntervalMonths });
    try {
      saveCart(cart);
      trackEvent("add_to_cart", { variantId, quantity });
      message.textContent = text.added;
      openCart(button);
    } catch {
      message.textContent = text.saveError;
    }
  }),
);
const variantSelect = document.querySelector("#variant, .detail-copy input[name=variantId]");
function updateSelection() {
  for (const group of document.querySelectorAll("[data-purchase-for]")) {
    group.disabled = group.hidden = group.dataset.purchaseFor !== variantSelect.value;
  }
  const choice = document.querySelector("[data-purchase-for]:not([hidden]) input:checked");
  const option = variantSelect.selectedOptions?.[0] || variantSelect;
  const price = document.querySelector("[data-variant-price]");
  price.textContent = choice?.dataset.price || option.dataset.price;
  if (!choice?.value && option.dataset.reference) {
    const strike = document.createElement("s");
    strike.textContent = option.dataset.reference;
    price.append(" ", strike);
  }
  document.querySelector("[data-variant-sku]").textContent = option.dataset.sku
    ? `SKU: ${option.dataset.sku}`
    : "";
}
if (variantSelect) {
  variantSelect.addEventListener("change", updateSelection);
  document.querySelectorAll("[data-purchase-for]").forEach((group) => group.addEventListener("change", updateSelection));
  updateSelection();
}
document.querySelectorAll("[data-gallery-image]").forEach((button) =>
  button.addEventListener("click", () => {
    const image = button.querySelector("img");
    if (!image) return;
    document
      .querySelector("[data-gallery-main]")
      .replaceChildren(image.cloneNode());
    document
      .querySelectorAll("[data-gallery-image]")
      .forEach((item) =>
        item.setAttribute("aria-pressed", String(item === button)),
      );
  }),
);
const cartRoot = document.querySelector("[data-cart-items]");
const checkoutButton = document.querySelector("[data-start-checkout]");
const checkoutError = document.querySelector("[data-checkout-error]");
const cartTotal = document.querySelector("[data-cart-total]");
let catalog = null,
  quote = null,
  stockIssues = new Map(),
  loading = null,
  starting = false,
  removed = null;
function report(message) {
  checkoutError.textContent = message;
  checkoutError.hidden = false;
}
function mutate(cart) {
  try {
    saveCart(cart);
    stockIssues.clear();
    checkoutError.hidden = true;
  } catch {
    report(text.saveError);
  }
  if (!cart.length) {
    quote = null;
    renderCart();
  } else {
    loadCart();
  }
}

function buildVariantLookup() {
  if (quote) {
    const map = new Map();
    for (const line of quote.lines || []) {
      const meta = quote.items?.[line.variantId];
      map.set(line.variantId, {
        title: meta?.title || text.unavailable,
        handle: meta?.handle || null,
        options: meta?.options || [],
        lineTotal: Number(line.total),
        subscriptionPlanId: line.subscriptionPlanId ?? undefined,
        subscriptionIntervalMonths: line.subscriptionIntervalMonths ?? undefined,
        outOfStock: false,
      });
    }
    return {
      formatContext: { locale: quote.locale, currency: quote.currency },
      variants: map,
      authoritativeTotal: Number(quote.total),
    };
  }
  if (catalog) {
    const map = new Map(
      catalog.products.flatMap((p) =>
        p.variants.map((v) => [
          v.id,
          {
            title: p.title,
            handle: p.handle,
            options: v.options || [],
            unitPrice: Number(v.price),
            subscriptionOnly: p.oneTimePurchaseAllowed === false,
            outOfStock: Boolean(v.outOfStock),
          },
        ]),
      ),
    );
    return {
      formatContext: { locale: catalog.locale, currency: catalog.currency },
      variants: map,
      authoritativeTotal: null,
    };
  }
  return null;
}

function renderCart() {
  if (!cartRoot) return;
  const cart = readCart();
  const focus = rememberCartFocus(cartRoot);
  if (!cart.length) {
    cartRoot.replaceChildren();
    if (removed)
      cartRoot.append(
        undoControl(
          removed.label,
          () => {
            const rows = readCart();
            if (!rows.some((x) => x.variantId === removed.item.variantId))
              rows.splice(removed.index, 0, removed.item);
            removed = null;
            mutate(rows);
          },
          nb,
        ),
      );
    const empty = document.createElement("p");
    empty.className = "empty-state";
    empty.textContent = text.empty;
    cartRoot.append(empty);
    checkoutButton.disabled = true;
    cartTotal.textContent = "";
    restoreCartFocus(cartRoot, focus);
    return;
  }
  const lookup = buildVariantLookup();
  if (!lookup) return;
  const { variants, formatContext, authoritativeTotal } = lookup;
  cartRoot.replaceChildren();
  if (removed)
    cartRoot.append(
      undoControl(
        removed.label,
        () => {
          const rows = readCart();
          if (!rows.some((x) => x.variantId === removed.item.variantId))
            rows.splice(removed.index, 0, removed.item);
          removed = null;
          mutate(rows);
        },
        nb,
      ),
    );
  let total = 0;
  let canCheckout = true;
  for (const item of cart) {
    const found = variants.get(item.variantId),
      row = document.createElement("div");
    row.className = "cart-row";
    const name = document.createElement("div"),
      title = document.createElement(found?.handle ? "a" : "span");
    title.textContent = found?.title || text.unavailable;
    if (found?.handle) {
      const target = new URL(
        route(`/products/${encodeURIComponent(found.handle)}`),
        location.origin,
      );
      target.searchParams.set("variant", item.variantId);
      title.href = target.pathname + target.search;
    }
    name.append(title);
    const months = item.subscriptionIntervalMonths;
    if (months) {
      const cadence = document.createElement("small");
      cadence.textContent = nb
        ? months === 1 ? "Månedlig abonnement" : months === 12 ? "Årsabonnement" : `Abonnement hver ${months}. måned`
        : months === 1 ? "Monthly subscription" : months === 12 ? "Annual subscription" : `Subscription every ${months} months`;
      name.append(cadence);
    }
    if (found?.options?.length) {
      const options = document.createElement("small");
      options.textContent = found.options
        .map((o) => `${o.name}: ${o.value}`)
        .join(" · ");
      name.append(options);
    }
    const lineAmount = found
      ? Number.isFinite(found.lineTotal)
        ? found.lineTotal
        : found.unitPrice * item.quantity
      : null;
    const detail = document.createElement("span");
    detail.textContent =
      found && Number.isFinite(lineAmount)
        ? money(lineAmount, formatContext)
        : text.removeToContinue;
    function removeLine() {
      removed = {
        item: { ...item },
        label: title.textContent,
        index: cart.indexOf(item),
      };
      trackEvent("remove_from_cart", {
        variantId: item.variantId,
        quantity: item.quantity,
      });
      mutate(cart.filter((i) => i.variantId !== item.variantId));
    }
    const quantity = quantityControl(
      item.quantity,
      title.textContent,
      item.variantId,
      (next) => {
        if (next === 0) removeLine();
        else {
          item.quantity = next;
          mutate(cart);
        }
      },
      nb,
    );
    const remove = document.createElement("button");
    remove.type = "button";
    remove.textContent = text.remove;
    remove.setAttribute("aria-label", `${text.remove} ${title.textContent}`);
    remove.dataset.cartFocus = item.variantId + ":remove";
    remove.addEventListener("click", removeLine);
    row.append(name, detail, quantity, remove);
    const issue = stockIssues.get(item.variantId);
    const changed = found && (found.subscriptionOnly || found.subscriptionPlanId !== item.subscriptionPlanId ||
      found.subscriptionIntervalMonths !== months);
    if (!found || found.outOfStock || issue || changed) canCheckout = false;
    if (found?.outOfStock || issue || changed) {
      const warning = document.createElement("p");
      warning.className = "cart-stock-error";
      warning.setAttribute("role", "status");
      warning.textContent =
        found?.outOfStock || issue?.maximumQuantity === 0
          ? text.outOfStock
          : issue ? text.stockLimit(issue.maximumQuantity) : text.renewalChanged;
      row.append(warning);
    }
    cartRoot.append(row);
    if (Number.isFinite(lineAmount)) total += lineAmount;
  }
  const finalTotal = Number.isFinite(authoritativeTotal)
    ? authoritativeTotal
    : total;
  checkoutButton.disabled = starting || !canCheckout;
  cartTotal.textContent = `${text.total}: ${money(finalTotal, formatContext)}`;
  const recurring = quote?.lines.filter((line) => line.subscriptionPlanId);
  if (canCheckout && recurring?.length) {
    const amount = money(recurring.reduce((sum, line) => sum + Number(line.total), 0), formatContext);
    const months = recurring[0].subscriptionIntervalMonths;
    const renewal = document.createElement("small");
    renewal.textContent = nb
      ? `Deretter ${amount} ${months === 1 ? "hver måned" : months === 12 ? "hvert år" : `hver ${months}. måned`}`
      : `Then ${amount} ${months === 1 ? "monthly" : months === 12 ? "yearly" : `every ${months} months`}`;
    cartTotal.append(renewal);
  }
  restoreCartFocus(cartRoot, focus);
}
async function loadCart() {
  if (!cartRoot || loading) return loading;
  const cart = readCart();
  if (!cart.length) {
    quote = null;
    checkoutError.hidden = true;
    renderCart();
    return;
  }
  checkoutButton.disabled = true;
  cartRoot.textContent = text.loading;
  cartTotal.textContent = "";
  checkoutError.hidden = true;
  loading = (async () => {
    try {
      const quoteResponse = await fetch(route("/reai/cart-quote"), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ lines: checkoutLines(cart) }),
        cache: "no-store",
      });
      if (quoteResponse.ok) {
        quote = await quoteResponse.json();
        stockIssues.clear();
        renderCart();
        return;
      }
      if (quoteResponse.status >= 500 && cart.some((item) => item.subscriptionIntervalMonths)) {
        throw new Error("Subscription quote unavailable");
      }
      if (quoteResponse.status === 409) {
        const details = await quoteResponse.json().catch(() => ({}));
        stockIssues = new Map(
          (details.stockIssues || []).map((i) => [i.variantId, i]),
        );
      }
      quote = null;
      const response = await fetch(route("/catalog.json"), {
        cache: "no-store",
      });
      if (!response.ok) throw new Error("Catalog unavailable");
      catalog = await response.json();
      renderCart();
    } catch {
      quote = null;
      catalog = null;
      cartRoot.textContent = text.cartError;
      const retry = document.createElement("button");
      retry.type = "button";
      retry.className = "text-button";
      retry.textContent = text.retry;
      retry.addEventListener("click", loadCart);
      cartRoot.append(retry);
      checkoutButton.disabled = true;
    } finally {
      loading = null;
    }
  })();
  return loading;
}
if (cartRoot && !dialog) loadCart();
checkoutButton?.addEventListener("click", async () => {
  if (checkoutButton.disabled || starting) return;
  starting = true;
  checkoutButton.disabled = true;
  checkoutButton.textContent = text.opening;
  checkoutError.hidden = true;
  trackEvent("checkout_view");
  try {
    const response = await fetch(route("/checkout/start"), {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Idempotency-Key": checkoutIdempotencyKey(),
      },
      body: JSON.stringify({ lines: checkoutLines(readCart()), ...checkoutAnalytics() }),
    });
    const result = await response.json();
    if (!response.ok || !result.checkoutUrl) {
      stockIssues = new Map(
        (result.stockIssues || []).map((i) => [i.variantId, i]),
      );
      throw new Error(result.error || text.checkoutError);
    }
    clearCheckoutKey();
    location.assign(result.checkoutUrl);
  } catch (error) {
    report(error.message || text.checkoutError);
    checkoutError.focus();
    starting = false;
    checkoutButton.textContent = text.checkout;
    renderCart();
  }
});
window.addEventListener("storage", (event) => {
  if (event.key === CART_KEY) {
    clearCheckoutKey();
    updateCount();
    loadCart();
  }
});
document
  .querySelectorAll("[data-newsletter], [data-stock-signup]")
  .forEach((signup) =>
    signup.addEventListener("submit", async (event) => {
      event.preventDefault();
      const form = event.currentTarget,
        button = form.querySelector("button"),
        status = form.querySelector("[data-newsletter-status]");
      if (
        button.disabled ||
        !form.reportValidity() ||
        !form.elements.consent.checked
      )
        return;
      button.disabled = true;
      status.textContent = text.signingUp;
      try {
        const turnstileToken = await humanToken(form);
        const response = await fetch(
          route(
            form.hasAttribute("data-stock-signup")
              ? "/stock/subscribe"
              : "/newsletter/subscribe",
          ),
          {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              email: form.elements.email.value.trim(),
              consent: form.elements.consent.checked,
              website: form.elements.website?.value || "",
              locale: document.body.dataset.storeLocale,
              ...(form.hasAttribute("data-stock-signup")
                ? { variantId: form.elements.variantId.value }
                : {}),
              ...(turnstileToken ? { turnstileToken } : {}),
            }),
          },
        );
        spendHumanToken(form);
        const result = await response.json();
        if (!response.ok || result.accepted !== true)
          throw new Error("Signup unavailable");
        status.textContent = text.signupSuccess;
        form.reset();
      } catch {
        status.textContent = text.signupError;
      } finally {
        button.disabled = false;
      }
    }),
  );
