import { Camera, WORLD_HEIGHT, WORLD_WIDTH } from "./camera";
import type { DebugOverlay } from "./debugOverlay";

const DPR_CAP = 2;

export interface LakeBoat {
  x: number;
  y: number;
  vx: number;
  vy: number;
}

export interface LakeBoid {
  x: number;
  y: number;
  vx: number;
  vy: number;
}

export interface LakeRipple {
  x: number;
  y: number;
  radius: number;
  life: number;
  resonant?: boolean;
  chainCount?: number;
}

export interface LakeVortex {
  x: number;
  y: number;
  radius: number;
  life: number;
  strength?: number;
}

export interface LakeConstellation {
  stars: readonly { x: number; y: number }[];
  edges: readonly (readonly [number, number])[];
}

// Mode-agnostic frame: PracticePond, interpolated snapshots, or inspector views.
export interface LakeFrame {
  boat: LakeBoat;
  boids: readonly LakeBoid[];
  ripples: readonly LakeRipple[];
  vortices: readonly LakeVortex[];
  time?: number;
  constellation?: LakeConstellation;
}

export class LakeRenderer {
  private ctx: CanvasRenderingContext2D;
  dpr = 1;

  constructor(private canvas: HTMLCanvasElement) {
    const ctx = canvas.getContext("2d");
    if (!ctx) throw new Error("Canvas 2D context unavailable");
    this.ctx = ctx;
    this.resize();
  }

  resize(): void {
    this.dpr = Math.min(window.devicePixelRatio || 1, DPR_CAP);
    const w = Math.max(1, this.canvas.clientWidth);
    const h = Math.max(1, this.canvas.clientHeight);
    this.canvas.width = Math.round(w * this.dpr);
    this.canvas.height = Math.round(h * this.dpr);
  }

  render(frame: LakeFrame, cam: Camera, overlay?: DebugOverlay): void {
    const ctx = this.ctx;
    const w = cam.viewWidth;
    const h = cam.viewHeight;
    ctx.setTransform(this.dpr, 0, 0, this.dpr, 0, 0);

    const bg = ctx.createLinearGradient(0, 0, 0, h);
    bg.addColorStop(0, "#0b1c2c");
    bg.addColorStop(0.55, "#102b3f");
    bg.addColorStop(1, "#08131f");
    ctx.fillStyle = bg;
    ctx.fillRect(0, 0, w, h);

    const z = cam.zoom * this.dpr;
    ctx.setTransform(
      z,
      0,
      0,
      z,
      this.dpr * (w / 2 - cam.x * cam.zoom),
      this.dpr * (h / 2 - cam.y * cam.zoom),
    );

    ctx.strokeStyle = "rgba(125, 211, 252, 0.08)";
    ctx.lineWidth = 2;
    const grid = 200;
    ctx.beginPath();
    for (let x = 0; x <= WORLD_WIDTH; x += grid) {
      ctx.moveTo(x, 0);
      ctx.lineTo(x, WORLD_HEIGHT);
    }
    for (let y = 0; y <= WORLD_HEIGHT; y += grid) {
      ctx.moveTo(0, y);
      ctx.lineTo(WORLD_WIDTH, y);
    }
    ctx.stroke();

    ctx.strokeStyle = "rgba(125, 211, 252, 0.28)";
    ctx.lineWidth = 16;
    ctx.strokeRect(0, 0, WORLD_WIDTH, WORLD_HEIGHT);

    for (const r of frame.ripples) {
      const alpha = Math.max(0, r.life / 1.6) * 0.7;
      ctx.strokeStyle = `rgba(186, 230, 253, ${alpha})`;
      ctx.lineWidth = 6;
      ctx.beginPath();
      ctx.arc(r.x, r.y, r.radius, 0, Math.PI * 2);
      ctx.stroke();
    }

    for (const v of frame.vortices) {
      const alpha = Math.min(1, v.life / 2) * 0.45;
      ctx.strokeStyle = `rgba(56, 189, 248, ${alpha})`;
      ctx.lineWidth = 5;
      for (let arm = 0; arm < 3; arm++) {
        ctx.beginPath();
        for (let i = 0; i <= 24; i++) {
          const t = i / 24;
          const a = (arm / 3) * Math.PI * 2 + t * Math.PI * 2.4;
          const rad = v.radius * t;
          const px = v.x + Math.cos(a) * rad;
          const py = v.y + Math.sin(a) * rad;
          if (i === 0) ctx.moveTo(px, py);
          else ctx.lineTo(px, py);
        }
        ctx.stroke();
      }
    }

    for (const b of frame.boids) {
      const angle = Math.atan2(b.vy, b.vx);
      ctx.save();
      ctx.translate(b.x, b.y);
      ctx.rotate(angle);
      ctx.fillStyle = "rgba(251, 191, 36, 0.75)";
      ctx.beginPath();
      ctx.ellipse(0, 0, 9, 4, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();
    }

    const boat = frame.boat;
    const heading = Math.atan2(boat.vy, boat.vx);
    ctx.save();
    ctx.translate(boat.x, boat.y);
    if (Math.hypot(boat.vx, boat.vy) > 5) ctx.rotate(heading);
    ctx.shadowColor = "rgba(251, 191, 36, 0.8)";
    ctx.shadowBlur = 18;
    ctx.fillStyle = "#f59e0b";
    ctx.beginPath();
    ctx.ellipse(0, 0, 26, 12, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.shadowBlur = 0;
    ctx.fillStyle = "#fef3c7";
    ctx.beginPath();
    ctx.arc(6, 0, 4.5, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();

    overlay?.render(ctx, frame, cam, this.dpr);
  }
}
