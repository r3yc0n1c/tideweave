import type { Camera } from "./camera";
import { WORLD_HEIGHT, WORLD_WIDTH } from "./camera";
import type { LakeConstellation, LakeFrame, LakeRipple, LakeVortex } from "./canvas";
import { curlFlow } from "../practice/pond";
import type { DebugMetrics } from "../net/protocol";

export const DEBUG_GRID_COLS = 30;
export const DEBUG_GRID_ROWS = 20;

const CELL_W = WORLD_WIDTH / DEBUG_GRID_COLS;
const CELL_H = WORLD_HEIGHT / DEBUG_GRID_ROWS;
const RIPPLE_RELAY_DISTANCE = 45;
const RIPPLE_SIGMA = 28;
const VORTEX_CORE_RADIUS = 75;

export interface DebugKeyEvent {
  code: string;
  key?: string;
  target: unknown;
  repeat?: boolean;
  preventDefault(): void;
}

export interface DebugTelemetrySample {
  wsBytesPerSecond: number;
  snapshotJitterMs: number;
  iceTransport: string;
}

export interface DebugOverlayOptions {
  initialEnabled?: boolean;
  onToggle?: (enabled: boolean) => void;
  getTelemetry?: () => DebugTelemetrySample;
}

export function parseDebugEnabled(search: string): boolean {
  return new URLSearchParams(search).get("debug") === "1";
}

function clampCell(value: number, cellSize: number, max: number): number {
  const idx = Math.floor(value / cellSize);
  return idx < 0 ? 0 : idx > max ? max : idx;
}

export function computeOccupancyGrid(
  boids: readonly { x: number; y: number }[],
): Uint16Array {
  const grid = new Uint16Array(DEBUG_GRID_COLS * DEBUG_GRID_ROWS);
  for (const b of boids) {
    if (!Number.isFinite(b.x) || !Number.isFinite(b.y)) continue;
    const col = clampCell(b.x, CELL_W, DEBUG_GRID_COLS - 1);
    const row = clampCell(b.y, CELL_H, DEBUG_GRID_ROWS - 1);
    grid[row * DEBUG_GRID_COLS + col]++;
  }
  return grid;
}

function isTextEntryTarget(target: unknown): boolean {
  if (!target || typeof target !== "object") return false;
  const el = target as { tagName?: unknown; isContentEditable?: unknown };
  if (el.isContentEditable === true) return true;
  if (typeof el.tagName !== "string") return false;
  const tag = el.tagName.toUpperCase();
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT";
}

function sampleFlow(
  x: number,
  y: number,
  time: number,
  vortices: readonly LakeVortex[],
): { vx: number; vy: number } {
  const curl = curlFlow(x, y, time);
  let vx = curl.vx;
  let vy = curl.vy;

  for (const v of vortices) {
    if (v.radius <= 0) continue;
    const dx = x - v.x;
    const dy = y - v.y;
    const d2 = dx * dx + dy * dy;
    if (d2 <= 1e-6 || d2 >= v.radius * v.radius) continue;
    const r = Math.sqrt(d2);
    const core = Math.min(VORTEX_CORE_RADIUS, v.radius);
    const profile = r <= core ? r / core : core / r;
    const speed = (v.strength ?? 140) * profile * 0.25;
    vx += (-dy / r) * speed;
    vy += (dx / r) * speed;
  }
  return { vx, vy };
}

export class DebugOverlay {
  enabled: boolean;
  private readonly onToggle?: (enabled: boolean) => void;
  private readonly getTelemetry?: () => DebugTelemetrySample;
  private fps = 0;
  private lastFrameMs: number | null = null;
  private metrics: DebugMetrics = { stepMicros: 0, goroutines: 0, heapAllocKB: 0 };
  private metricsSeen = false;

  constructor(options: DebugOverlayOptions = {}) {
    this.enabled = options.initialEnabled ?? false;
    this.onToggle = options.onToggle;
    this.getTelemetry = options.getTelemetry;
  }

  setEnabled(enabled: boolean): void {
    if (this.enabled === enabled) return;
    this.enabled = enabled;
    this.onToggle?.(enabled);
  }

  handleKeyDown(event: DebugKeyEvent): boolean {
    if (event.repeat) return false;
    if (event.code !== "Backquote" && event.key !== "`") return false;
    if (isTextEntryTarget(event.target)) return false;
    event.preventDefault();
    this.setEnabled(!this.enabled);
    return true;
  }

  setServerMetrics(metrics: DebugMetrics): void {
    this.metrics = metrics;
    this.metricsSeen = true;
  }

  render(
    ctx: CanvasRenderingContext2D,
    frame: LakeFrame,
    cam: Camera,
    dpr = 1,
  ): void {
    if (!this.enabled) return;
    this.updateFps(performance.now());

    const z = cam.zoom * dpr;
    ctx.save();
    ctx.setTransform(
      z,
      0,
      0,
      z,
      dpr * (cam.viewWidth / 2 - cam.x * cam.zoom),
      dpr * (cam.viewHeight / 2 - cam.y * cam.zoom),
    );
    this.drawOccupancy(ctx, frame.boids);
    this.drawFlow(ctx, frame);
    this.drawRippleRings(ctx, frame.ripples);
    this.drawMst(ctx, frame.constellation);
    ctx.restore();

    ctx.save();
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    this.drawMstLabels(ctx, frame.constellation, cam);
    this.drawTelemetry(ctx);
    ctx.restore();
  }

  private updateFps(now: number): void {
    const last = this.lastFrameMs;
    this.lastFrameMs = now;
    if (last === null) return;
    const dt = now - last;
    if (dt <= 0 || dt > 1000) return;
    const instant = 1000 / dt;
    this.fps = this.fps === 0 ? instant : this.fps + (instant - this.fps) * 0.1;
  }

  private drawOccupancy(
    ctx: CanvasRenderingContext2D,
    boids: readonly { x: number; y: number }[],
  ): void {
    const grid = computeOccupancyGrid(boids);
    let max = 0;
    for (const count of grid) if (count > max) max = count;
    if (max === 0) return;

    for (let row = 0; row < DEBUG_GRID_ROWS; row++) {
      for (let col = 0; col < DEBUG_GRID_COLS; col++) {
        const count = grid[row * DEBUG_GRID_COLS + col];
        if (count === 0) continue;
        const alpha = 0.08 + 0.26 * (count / max);
        ctx.fillStyle = `rgba(251, 146, 60, ${alpha.toFixed(3)})`;
        ctx.fillRect(col * CELL_W, row * CELL_H, CELL_W, CELL_H);
      }
    }

    ctx.strokeStyle = "rgba(148, 163, 184, 0.12)";
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (let col = 1; col < DEBUG_GRID_COLS; col++) {
      const x = col * CELL_W;
      ctx.moveTo(x, 0);
      ctx.lineTo(x, WORLD_HEIGHT);
    }
    for (let row = 1; row < DEBUG_GRID_ROWS; row++) {
      const y = row * CELL_H;
      ctx.moveTo(0, y);
      ctx.lineTo(WORLD_WIDTH, y);
    }
    ctx.stroke();
  }

  private drawFlow(ctx: CanvasRenderingContext2D, frame: LakeFrame): void {
    const cols = 15;
    const rows = 10;
    const time = frame.time ?? 0;
    ctx.save();
    ctx.strokeStyle = "rgba(103, 232, 249, 0.55)";
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    for (let row = 0; row < rows; row++) {
      for (let col = 0; col < cols; col++) {
        const x = ((col + 0.5) * WORLD_WIDTH) / cols;
        const y = ((row + 0.5) * WORLD_HEIGHT) / rows;
        const flow = sampleFlow(x, y, time, frame.vortices);
        const speed = Math.hypot(flow.vx, flow.vy);
        if (speed < 0.5) continue;
        const ux = flow.vx / speed;
        const uy = flow.vy / speed;
        const len = Math.min(22, 5 + speed * 0.35);
        const sx = x - ux * len * 0.5;
        const sy = y - uy * len * 0.5;
        const ex = x + ux * len * 0.5;
        const ey = y + uy * len * 0.5;
        ctx.moveTo(sx, sy);
        ctx.lineTo(ex, ey);
        ctx.moveTo(ex, ey);
        ctx.lineTo(ex - ux * 4 - uy * 2.5, ey - uy * 4 + ux * 2.5);
        ctx.moveTo(ex, ey);
        ctx.lineTo(ex - ux * 4 + uy * 2.5, ey - uy * 4 - ux * 2.5);
      }
    }
    ctx.stroke();
    ctx.restore();
  }

  private drawRippleRings(
    ctx: CanvasRenderingContext2D,
    ripples: readonly LakeRipple[],
  ): void {
    ctx.save();
    ctx.lineWidth = 2;
    for (const r of ripples) {
      ctx.setLineDash([8, 6]);
      ctx.strokeStyle = r.resonant
        ? "rgba(251, 191, 36, 0.75)"
        : "rgba(186, 230, 253, 0.55)";
      ctx.beginPath();
      ctx.arc(r.x, r.y, r.radius, 0, Math.PI * 2);
      ctx.stroke();

      ctx.setLineDash([3, 7]);
      ctx.strokeStyle = "rgba(125, 211, 252, 0.28)";
      for (const radius of [r.radius - RIPPLE_SIGMA, r.radius + RIPPLE_SIGMA]) {
        if (radius <= 0) continue;
        ctx.beginPath();
        ctx.arc(r.x, r.y, radius, 0, Math.PI * 2);
        ctx.stroke();
      }

      ctx.setLineDash([4, 8]);
      ctx.strokeStyle =
        (r.chainCount ?? 0) > 0
          ? "rgba(251, 191, 36, 0.7)"
          : "rgba(251, 146, 60, 0.4)";
      ctx.beginPath();
      ctx.arc(r.x, r.y, r.radius + RIPPLE_RELAY_DISTANCE, 0, Math.PI * 2);
      ctx.stroke();
    }
    ctx.setLineDash([]);
    ctx.restore();
  }

  private drawMst(
    ctx: CanvasRenderingContext2D,
    constellation: LakeConstellation | undefined,
  ): void {
    if (!constellation) return;
    ctx.save();
    ctx.strokeStyle = "rgba(253, 224, 71, 0.55)";
    ctx.lineWidth = 2;
    ctx.beginPath();
    for (const [ai, bi] of constellation.edges) {
      const a = constellation.stars[ai];
      const b = constellation.stars[bi];
      if (!a || !b) continue;
      ctx.moveTo(a.x, a.y);
      ctx.lineTo(b.x, b.y);
    }
    ctx.stroke();

    ctx.fillStyle = "rgba(254, 240, 138, 0.9)";
    for (const star of constellation.stars) {
      ctx.beginPath();
      ctx.arc(star.x, star.y, 4, 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.restore();
  }

  private drawMstLabels(
    ctx: CanvasRenderingContext2D,
    constellation: LakeConstellation | undefined,
    cam: Camera,
  ): void {
    if (!constellation) return;
    ctx.font = "10px ui-monospace, SFMono-Regular, Menlo, monospace";
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";
    ctx.lineWidth = 3;
    ctx.strokeStyle = "rgba(2, 6, 23, 0.85)";
    ctx.fillStyle = "rgba(254, 240, 138, 0.95)";
    for (const [ai, bi] of constellation.edges) {
      const a = constellation.stars[ai];
      const b = constellation.stars[bi];
      if (!a || !b) continue;
      const length = Math.hypot(b.x - a.x, b.y - a.y);
      const p = cam.worldToScreen((a.x + b.x) / 2, (a.y + b.y) / 2);
      const label = length.toFixed(0);
      ctx.strokeText(label, p.x, p.y);
      ctx.fillText(label, p.x, p.y);
    }
  }

  private drawTelemetry(ctx: CanvasRenderingContext2D): void {
    const telemetry = this.getTelemetry?.() ?? {
      wsBytesPerSecond: 0,
      snapshotJitterMs: 0,
      iceTransport: "n/a",
    };
    const server = this.metricsSeen
      ? `${this.metrics.stepMicros}us`
      : "n/a";
    const go = this.metricsSeen ? String(this.metrics.goroutines) : "n/a";
    const heap = this.metricsSeen ? `${this.metrics.heapAllocKB}KB` : "n/a";
    const lines = [
      `TIDE INSPECTOR ${DEBUG_GRID_COLS}x${DEBUG_GRID_ROWS}`,
      `fps ${this.fps.toFixed(0)} stepMicros ${server}`,
      `wsKB/s ${(telemetry.wsBytesPerSecond / 1024).toFixed(1)} snapshotJitterMs ${telemetry.snapshotJitterMs.toFixed(1)}`,
      `goroutines ${go} heapKB ${heap}`,
      `iceTransport ${telemetry.iceTransport || "n/a"}`,
    ];

    ctx.font = "11px ui-monospace, SFMono-Regular, Menlo, monospace";
    ctx.textAlign = "left";
    ctx.textBaseline = "top";
    let maxWidth = 0;
    for (const line of lines) maxWidth = Math.max(maxWidth, ctx.measureText(line).width);
    const pad = 8;
    const lineHeight = 14;
    const x = 12;
    const y = 12;
    const width = Math.ceil(maxWidth + pad * 2);
    const height = lines.length * lineHeight + pad * 2;

    ctx.fillStyle = "rgba(2, 6, 23, 0.72)";
    ctx.fillRect(x, y, width, height);
    ctx.strokeStyle = "rgba(125, 211, 252, 0.35)";
    ctx.lineWidth = 1;
    ctx.strokeRect(x, y, width, height);
    ctx.fillStyle = "rgba(224, 242, 254, 0.92)";
    for (let i = 0; i < lines.length; i++) {
      ctx.fillText(lines[i], x + pad, y + pad + i * lineHeight);
    }
  }
}
