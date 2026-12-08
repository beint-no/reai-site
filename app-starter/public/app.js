const statusEl = document.querySelector("[data-health-status]");
if (statusEl) {
  fetch("/api/health")
    .then((res) => (res.ok ? res.json() : Promise.reject(new Error(`HTTP ${res.status}`))))
    .then((data) => {
      statusEl.textContent = data.ok ? "Backend tilkoblet." : "Backend ikke klar.";
    })
    .catch(() => {
      statusEl.textContent = "Kunne ikke kontakte backend.";
    });
}
