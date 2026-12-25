import { WORLD_HEIGHT, WORLD_WIDTH } from "../render/camera";

export const PRACTICE_BOID_COUNT = 30;

const MAX_RIPPLES = 16;
const MAX_VORTICES = 4;
const BOAT_ACCEL = 9;
const BOAT_DAMPING = 3.2;
const MAX_BOAT_SPEED = 320;

export interface Boid {
  x: number;
  y: number;
  vx: number;
  vy: number;
}

export interface Ripple {
  x: number;
  y: number;
  radius: number;
  life: number;
  amp: number;
}

export interface Vortex {
  x: number;
  y: number;
  radius: number;
  strength: number;
  life: number;
}

function mulberry32(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function clamp(value: number, lo: number, hi: number): number {
  return value < lo ? lo : value > hi ? hi : value;
}

// Divergence-free 2D curl noise from a time-varying stream function.
export function curlFlow(
  x: number,
  y: number,
  t: number,
): { vx: number; vy: number } {
  const ax = 0.0042;
  const by = 0.0051;
  const px = ax * x + t * 0.35;
  const py = by * y - t * 0.27;
  const amp1 = 26;
  const vx1 = -by * Math.sin(px) * Math.sin(py) * amp1;
  const vy1 = -ax * Math.cos(px) * Math.cos(py) * amp1;

  const cx = 0.0071;
  const cy = 0.0036;
  const qx = cx * x - cy * y + t * 0.19;
  const amp2 = 16;
  const vx2 = -cy * Math.cos(qx) * amp2;
  const vy2 = cx * Math.cos(qx) * amp2;

  return { vx: vx1 + vx2, vy: vy1 + vy2 };
}

export class PracticePond {
  readonly boat = { x: WORLD_WIDTH / 2, y: WORLD_HEIGHT / 2, vx: 0, vy: 0 };
  readonly boids: Boid[] = [];
  readonly ripples: Ripple[] = [];
  readonly vortices: Vortex[] = [];
  time = 0;

  constructor(seed = 1) {
    const rand = mulberry32(seed);
    for (let i = 0; i < PRACTICE_BOID_COUNT; i++) {
      this.boids.push({
        x: rand() * WORLD_WIDTH,
        y: rand() * WORLD_HEIGHT,
        vx: (rand() - 0.5) * 40,
        vy: (rand() - 0.5) * 40,
      });
    }
  }

  pulse(): void {
    this.ripples.push({
      x: this.boat.x,
      y: this.boat.y,
      radius: 12,
      life: 1.6,
      amp: 1,
    });
    if (this.ripples.length > MAX_RIPPLES) this.ripples.shift();
  }

  addVortex(x: number, y: number): void {
    this.vortices.push({
      x: clamp(x, 0, WORLD_WIDTH),
      y: clamp(y, 0, WORLD_HEIGHT),
      radius: 140,
      strength: 140,
      life: 6,
    });
    if (this.vortices.length > MAX_VORTICES) this.vortices.shift();
  }

  step(dt: number, target?: { x: number; y: number }): void {
    const step = Math.min(Math.max(dt, 0), 0.1);
    if (step === 0) return;
    this.time += step;

    this.stepBoat(step, target);
    this.stepVortices(step);
    this.stepBoids(step);
    this.stepRipples(step);
  }

  private stepBoat(step: number, target?: { x: number; y: number }): void {
    const b = this.boat;
    const tx = target ? clamp(target.x, 20, WORLD_WIDTH - 20) : b.x;
    const ty = target ? clamp(target.y, 20, WORLD_HEIGHT - 20) : b.y;
    b.vx += ((tx - b.x) * BOAT_ACCEL - b.vx * BOAT_DAMPING) * step;
    b.vy += ((ty - b.y) * BOAT_ACCEL - b.vy * BOAT_DAMPING) * step;
    const speed = Math.hypot(b.vx, b.vy);
    if (speed > MAX_BOAT_SPEED) {
      const s = MAX_BOAT_SPEED / speed;
      b.vx *= s;
      b.vy *= s;
    }
    b.x = clamp(b.x + b.vx * step, 16, WORLD_WIDTH - 16);
    b.y = clamp(b.y + b.vy * step, 16, WORLD_HEIGHT - 16);
  }

  private stepVortices(step: number): void {
    for (let i = this.vortices.length - 1; i >= 0; i--) {
      const v = this.vortices[i];
      v.life -= step;
      v.strength = Math.max(0, v.strength - 22 * step);
      if (v.life <= 0 || v.strength <= 0) this.vortices.splice(i, 1);
    }
  }

  private stepBoids(step: number): void {
    for (let i = 0; i < this.boids.length; i++) {
      const b = this.boids[i];
      const flow = curlFlow(b.x, b.y, this.time);
      let ax = (flow.vx - b.vx) * 1.4;
      let ay = (flow.vy - b.vy) * 1.4;

      for (const v of this.vortices) {
        const dx = b.x - v.x;
        const dy = b.y - v.y;
        const d2 = dx * dx + dy * dy;
        if (d2 > 1 && d2 < v.radius * v.radius) {
          const t = 1 - Math.sqrt(d2) / v.radius;
          const swirl = (v.strength * t) / Math.sqrt(d2);
          ax += (-dy * swirl - dx * swirl * 0.15) * 0.04;
          ay += (dx * swirl - dy * swirl * 0.15) * 0.04;
        }
      }

      for (let j = 0; j < this.boids.length; j++) {
        if (i === j) continue;
        const o = this.boids[j];
        const dx = b.x - o.x;
        const dy = b.y - o.y;
        const d2 = dx * dx + dy * dy;
        if (d2 > 0.01 && d2 < 900) {
          const push = (1 - Math.sqrt(d2) / 30) * 60;
          ax += (dx / Math.sqrt(d2)) * push;
          ay += (dy / Math.sqrt(d2)) * push;
        }
      }

      b.vx = clamp(b.vx + ax * step, -90, 90);
      b.vy = clamp(b.vy + ay * step, -90, 90);
      b.x = clamp(b.x + b.vx * step, 0, WORLD_WIDTH);
      b.y = clamp(b.y + b.vy * step, 0, WORLD_HEIGHT);
    }
  }

  private stepRipples(step: number): void {
    for (let i = this.ripples.length - 1; i >= 0; i--) {
      const r = this.ripples[i];
      r.radius += 130 * step;
      r.life -= step;
      if (r.life <= 0) this.ripples.splice(i, 1);
    }
  }
}
