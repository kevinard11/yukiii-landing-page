const retry = document.getElementById("retry");
const status = document.getElementById("retry-status");
const offlineDialog = document.getElementById("offline-dialog");

async function checkReadiness() {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 4000);
  try {
    const response = await fetch("/apps/minesweeper/ready", {
      cache: "no-store",
      signal: controller.signal,
    });
    return response.status === 204;
  } catch {
    return false;
  } finally {
    clearTimeout(timeout);
  }
}

retry.addEventListener("click", async () => {
  retry.disabled = true;
  status.textContent = "Memeriksa layanan…";
  if (!await checkReadiness()) {
    status.textContent = "";
    retry.disabled = false;
    offlineDialog.showModal();
    return;
  }
  const destination = new URL(retry.dataset.retryUrl, location.origin);
  destination.searchParams.set("retry", String(Date.now()));
  location.replace(destination);
});

document.getElementById("offline-close").addEventListener("click", () => offlineDialog.close());
