import "./style.css";
import { Camera } from "./render/camera";
import { LakeRenderer } from "./render/canvas";
import { DebugOverlay, parseDebugEnabled } from "./render/debugOverlay";
import { PracticePond } from "./practice/pond";
import { WsClient } from "./net/wsClient";

const API_ORIGIN = import.meta.env.VITE_API_ORIGIN ?? "http://localhost:51337";
const pill = document.getElementById("status-pill");
const joinControls = document.getElementById("join-controls");
const canvas = document.getElementById("lake") as HTMLCanvasElement | null;

if (!canvas) throw new Error("Missing #lake canvas");

const renderer = new LakeRenderer(canvas);
const camera = new Camera(canvas.clientWidth || window.innerWidth, canvas.clientHeight || window.innerHeight);
const pond = new PracticePond(204);
camera.snapTo(pond.boat.x, pond.boat.y);

let debugWs: WsClient | null = null;
const overlay = new DebugOverlay({
  initialEnabled: parseDebugEnabled(window.location.search),
  onToggle: (enabled) => {
    if (enabled) ensureDebugSocket();
    debugWs?.sendDebugToggle(enabled);
  },
  getTelemetry: () => ({
    wsBytesPerSecond: debugWs?.bytesPerSecond ?? 0,
    snapshotJitterMs: debugWs?.snapshotJitterMs ?? 0,
    iceTransport: "n/a",
  }),
});

function ensureDebugSocket(): void {
  if (debugWs) return;
  const url = new URL("/ws", API_ORIGIN);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  url.searchParams.set("room", "quick");
  url.searchParams.set("user_id", `debug-${Math.random().toString(36).slice(2, 8)}`);
  const ws = new WsClient(url.toString(), {
    onOpen: () => {
      if (overlay.enabled) ws.sendDebugToggle(true);
    },
    onDebugMetrics: (metrics) => overlay.setServerMetrics(metrics),
    onClose: () => {
      if (debugWs === ws) debugWs = null;
    },
  });
  debugWs = ws;
  ws.connect();
}

window.addEventListener("keydown", (event) => {
  overlay.handleKeyDown(event);
});
if (overlay.enabled) ensureDebugSocket();

let target: { x: number; y: number } | null = null;
let pointerDownAt = 0;
let pointerStartX = 0;
let pointerStartY = 0;
let pointerMoved = false;
let lastVortexAt = 0;

function resize(): void {
  renderer.resize();
  camera.resize(canvas!.clientWidth || window.innerWidth, canvas!.clientHeight || window.innerHeight);
}
window.addEventListener("resize", resize);

function screenPoint(e: PointerEvent): { x: number; y: number } {
  const rect = canvas!.getBoundingClientRect();
  return camera.screenToWorld(e.clientX - rect.left, e.clientY - rect.top);
}

canvas.addEventListener("pointerdown", (e) => {
  canvas.setPointerCapture(e.pointerId);
  pointerDownAt = performance.now();
  pointerStartX = e.clientX;
  pointerStartY = e.clientY;
  pointerMoved = false;
  target = screenPoint(e);
});

canvas.addEventListener("pointermove", (e) => {
  if (!canvas.hasPointerCapture(e.pointerId)) return;
  if (Math.hypot(e.clientX - pointerStartX, e.clientY - pointerStartY) > 12) {
    pointerMoved = true;
  }
  target = screenPoint(e);
  if (pointerMoved) {
    const now = performance.now();
    if (now - lastVortexAt > 220) {
      lastVortexAt = now;
      const p = screenPoint(e);
      pond.addVortex(p.x, p.y);
    }
  }
});

function endPointer(e: PointerEvent): void {
  if (!canvas!.hasPointerCapture(e.pointerId)) return;
  canvas!.releasePointerCapture(e.pointerId);
  const elapsed = performance.now() - pointerDownAt;
  if (!pointerMoved && elapsed < 180) {
    pond.pulse();
  }
  target = null;
}
canvas.addEventListener("pointerup", endPointer);
canvas.addEventListener("pointercancel", endPointer);

let lastFrame = performance.now();
function frame(now: number): void {
  const dt = Math.min((now - lastFrame) / 1000, 0.1);
  lastFrame = now;
  pond.step(dt, target ?? undefined);
  camera.follow(pond.boat.x, pond.boat.y, dt);
  renderer.render(pond, camera, overlay);
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);

async function checkHealth(): Promise<void> {
  try {
    const res = await fetch(`${API_ORIGIN}/healthz`);
    if (res.ok) {
      if (pill) pill.hidden = true;
      if (joinControls) joinControls.hidden = false;
      return;
    }
  } catch {
    // Backend still waking up; retry shortly.
  }
  setTimeout(checkHealth, 2500);
}

void checkHealth();
