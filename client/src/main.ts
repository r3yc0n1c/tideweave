import "./style.css";
import { Camera } from "./render/camera";
import { LakeRenderer } from "./render/canvas";
import { DebugOverlay, parseDebugEnabled } from "./render/debugOverlay";
import { PracticePond } from "./practice/pond";
import { WsClient } from "./net/wsClient";
import { InputFlagGliding, InputFlagPulse } from "./net/protocol";
import { InputController } from "./input/controller";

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
const liveSockets: WsClient[] = [];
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

let practiceTarget: { x: number; y: number } | undefined;
let lastVortexAt = 0;

function resize(): void {
  renderer.resize();
  camera.resize(canvas!.clientWidth || window.innerWidth, canvas!.clientHeight || window.innerHeight);
}
window.addEventListener("resize", resize);

const input = new InputController({
  camera,
  getBoatPosition: () => pond.boat,
  onInput: (packet) => {
    const flags =
      (packet.gliding ? InputFlagGliding : 0) |
      (packet.pulse ? InputFlagPulse : 0);
    for (const ws of liveSockets) {
      ws.sendInput({ targetX: packet.targetX, targetY: packet.targetY, flags });
    }
    if (packet.pulse) pond.pulse();
    practiceTarget = packet.gliding
      ? { x: packet.targetX, y: packet.targetY }
      : undefined;
  },
});
input.bind(canvas);

let vortexPointerId: number | null = null;
let vortexStartX = 0;
let vortexStartY = 0;
let vortexDrag = false;

canvas.addEventListener("pointerdown", (e) => {
  if (vortexPointerId !== null) return;
  vortexPointerId = e.pointerId;
  vortexStartX = e.clientX;
  vortexStartY = e.clientY;
  vortexDrag = false;
});

canvas.addEventListener("pointermove", (e) => {
  if (e.pointerId !== vortexPointerId) return;
  if (Math.hypot(e.clientX - vortexStartX, e.clientY - vortexStartY) >= 12) {
    vortexDrag = true;
  }
  if (!vortexDrag) return;
  const now = performance.now();
  if (now - lastVortexAt <= 220) return;
  lastVortexAt = now;
  const rect = canvas!.getBoundingClientRect();
  const p = camera.screenToWorld(e.clientX - rect.left, e.clientY - rect.top);
  pond.addVortex(p.x, p.y);
});

function clearVortexPointer(e: PointerEvent): void {
  if (e.pointerId !== vortexPointerId) return;
  vortexPointerId = null;
  vortexDrag = false;
}
canvas.addEventListener("pointerup", clearVortexPointer);
canvas.addEventListener("pointercancel", clearVortexPointer);

let lastFrame = performance.now();
function frame(now: number): void {
  const dt = Math.min((now - lastFrame) / 1000, 0.1);
  lastFrame = now;
  input.update(now);
  pond.step(dt, practiceTarget);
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
