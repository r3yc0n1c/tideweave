import "./style.css";

const API_ORIGIN = import.meta.env.VITE_API_ORIGIN ?? "http://localhost:51337";
const pill = document.getElementById("status-pill");

async function checkHealth(): Promise<void> {
  try {
    const res = await fetch(`${API_ORIGIN}/healthz`);
    if (res.ok && pill) {
      pill.textContent = "Lake awake — server connected";
      return;
    }
  } catch {
    // Backend still waking up; retry shortly.
  }
  setTimeout(checkHealth, 2500);
}

void checkHealth();
