const root = document.querySelector("[data-merchant-checkout]");
if (root) {
  const id = root.dataset.checkoutId;
  const state = { revision: Number(root.dataset.revision || 0), customer: {} };
  const form = root.querySelector("[data-merchant-form]");
  const delivery = root.querySelector("[data-merchant-delivery]");
  const error = root.querySelector("[data-merchant-error]");
  const nb = document.body.dataset.locale === "nb";
  const message = (en, no) => (nb ? no : en);
  const renderOptions = (payload) => {
    const options = payload.options || [];
    if (!options.length) {
      const empty = document.createElement("p");
      empty.textContent = message("No physical delivery option is configured for this cart.", "Denne handlekurven har ingen fysisk leveringsmåte konfigurert.");
      delivery.replaceChildren(empty);
      return;
    }
    delivery.replaceChildren(
      ...options.map((option) => {
        const label = document.createElement("label");
        label.className = "merchant-option";
        const input = document.createElement("input");
        input.type = "radio";
        input.name = "optionToken";
        input.value = String(option.token ?? "");
        input.addEventListener("change", () => loadPickup(input.value));
        const copy = document.createElement("span");
        const title = document.createElement("b");
        title.textContent = String(option.name ?? "");
        const details = document.createElement("small");
        details.textContent = `${option.description ?? ""} · ${option.gross ?? ""} NOK`;
        copy.append(title, details);
        label.append(input, copy);
        return label;
      }),
    );
  };
  const loadPickup = async (optionToken) => {
    try {
      const response = await fetch(`/reai/checkout/merchant/options?checkout=${encodeURIComponent(id)}&optionToken=${encodeURIComponent(optionToken)}`, { headers: { Accept: "application/json" } });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error || "Delivery options unavailable");
      renderOptions(payload);
    } catch (e) { error.textContent = e.message; }
  };
  const loadOptions = async () => {
    if (!state.customer.email) return;
    const response = await fetch("/reai/checkout/merchant/options", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ checkout: id, revision: state.revision, customer: state.customer }) });
    const payload = await response.json();
    if (!response.ok) throw new Error(payload.error || "Delivery options unavailable");
    state.revision = payload.revision ?? state.revision;
    renderOptions(payload);
  };
  form.addEventListener("submit", async (event) => {
    event.preventDefault(); error.textContent = "";
    state.customer = Object.fromEntries(new FormData(form).entries());
    try { await loadOptions(); } catch (e) { error.textContent = e.message; }
  });
  root.querySelector("[data-merchant-prepare]")?.addEventListener("click", async () => {
    error.textContent = "";
    try {
      const response = await fetch("/reai/checkout/merchant/prepare", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ checkout: id, revision: state.revision }) });
      const payload = await response.json();
      if (!response.ok || !payload.paymentUrl) throw new Error(payload.error || "Payment could not be prepared");
      location.href = payload.paymentUrl;
    } catch (e) { error.textContent = e.message; }
  });
}
