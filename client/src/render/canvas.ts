import { Camera, WORLD_HEIGHT, WORLD_WIDTH } from "./camera";
import type { DebugOverlay } from "./debugOverlay";
import { SpriteAtlas, drawSprite } from "./assets";
import {
  SHRINE_POSITIONS,
  drawKoi,
  drawLotusShrine,
  drawShoreline,
} from "./creatures";

const DPR_CAP = 2;
const TAU = Math.PI * 2;

export interface LakeBoat {
  x: number;
  y: number;
  vx: number;
  vy: number;
  cosmeticId?: number;
}

export interface LakeBoid {
  x: number;
  y: number;
  vx: number;
  vy: number;
  species?: number;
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
  shrines?: readonly number[];
  time?: number;
  constellation?: LakeConstellation;
}

export class LakeRenderer {
  private ctx: CanvasRenderingContext2D;
  private readonly atlas = new SpriteAtlas();
  private boatHeading = 0;
  dpr = 1;

  constructor(private canvas: HTMLCanvasElement) {
    const ctx = canvas.getContext("2d");
    if (!ctx) throw new Error("Canvas 2D context unavailable");
    this.ctx = ctx;
    this.resize();
    void this.atlas.loadManifest();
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

    const time = frame.time ?? 0;
    const atlas = this.atlas;
    drawShoreline(ctx, atlas, time);

    for (const r of frame.ripples) {
      const alpha = Math.max(0, r.life / 1.6) * 0.7;
      ctx.strokeStyle = `rgba(186, 230, 253, ${alpha})`;
      ctx.lineWidth = 6;
      ctx.beginPath();
      ctx.arc(r.x, r.y, r.radius, 0, Math.PI * 2);
      ctx.stroke();
    }

    for (const v of frame.vortices) {
      const lifeAlpha = Math.min(1, v.life / 2);
      const rotation = time * 1.6 + v.x * 0.01;
      if (
        drawSprite(
          ctx,
          atlas,
          "vortex_twirl",
          v.x,
          v.y,
          rotation,
          lifeAlpha * 0.6,
          v.radius / 128,
        )
      ) {
        continue;
      }
      const alpha = lifeAlpha * 0.45;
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

    for (let i = 0; i < SHRINE_POSITIONS.length; i++) {
      const pos = SHRINE_POSITIONS[i];
      drawLotusShrine(ctx, atlas, pos.x, pos.y, frame.shrines?.[i] ?? 0, time);
    }

    for (let i = 0; i < frame.boids.length; i++) {
      drawKoi(ctx, frame.boids[i], i, time, atlas);
    }

    const boat = frame.boat;
    if (Math.hypot(boat.vx, boat.vy) > 5) {
      this.boatHeading = Math.atan2(boat.vy, boat.vx);
    }
    const boatRotation = this.boatHeading;
    const skiffKey = boat.cosmeticId === 1 ? "skiff_jade" : "skiff_amber";
    if (!drawSprite(ctx, atlas, skiffKey, boat.x, boat.y, boatRotation, 1, 1)) {
      ctx.save();
      ctx.translate(boat.x, boat.y);
      ctx.rotate(boatRotation);
      ctx.shadowColor = "rgba(251, 191, 36, 0.8)";
      ctx.shadowBlur = 18;
      ctx.fillStyle = "#f59e0b";
      ctx.beginPath();
      ctx.ellipse(0, 0, 26, 12, 0, 0, TAU);
      ctx.fill();
      ctx.shadowBlur = 0;
      ctx.fillStyle = "#fef3c7";
      ctx.beginPath();
      ctx.arc(6, 0, 4.5, 0, TAU);
      ctx.fill();
      ctx.restore();
    }

    const bowX = boat.x + Math.cos(boatRotation) * 24;
    const bowY = boat.y + Math.sin(boatRotation) * 24;
    if (!drawSprite(ctx, atlas, "glow_soft", bowX, bowY, 0, 0.75, 0.6, "#fbbf24")) {
      ctx.save();
      ctx.globalCompositeOperation = "lighter";
      ctx.fillStyle = "rgba(251, 191, 36, 0.35)";
      ctx.beginPath();
      ctx.arc(bowX, bowY, 18, 0, TAU);
      ctx.fill();
      ctx.restore();
    }

    overlay?.render(ctx, frame, cam, this.dpr);
  }
}
