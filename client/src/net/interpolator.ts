import type {
  BoidState,
  PlayerState,
  RippleState,
  Snapshot,
  VortexState,
} from "./protocol";

const DEFAULT_DELAY_MS = 100;
const MAX_SNAPSHOTS = 32;

interface TimedSnapshot {
  time: number;
  snapshot: Snapshot;
}

function clonePlayer(p: PlayerState): PlayerState {
  return { ...p };
}

function cloneBoid(b: BoidState): BoidState {
  return { ...b };
}

function cloneRipple(r: RippleState): RippleState {
  return { ...r };
}

function cloneVortex(v: VortexState): VortexState {
  return { ...v };
}

function cloneSnapshot(s: Snapshot): Snapshot {
  return {
    ...s,
    players: s.players.map(clonePlayer),
    shrines: s.shrines.slice(),
    ripples: s.ripples.map(cloneRipple),
    vortices: s.vortices.map(cloneVortex),
    boids: s.boids.map(cloneBoid),
  };
}

function hermite(
  p0: number,
  v0: number,
  p1: number,
  v1: number,
  u: number,
  dtSeconds: number,
): number {
  const u2 = u * u;
  const u3 = u2 * u;
  const h00 = 2 * u3 - 3 * u2 + 1;
  const h10 = u3 - 2 * u2 + u;
  const h01 = -2 * u3 + 3 * u2;
  const h11 = u3 - u2;
  return h00 * p0 + h10 * dtSeconds * v0 + h01 * p1 + h11 * dtSeconds * v1;
}

function lerp(a: number, b: number, u: number): number {
  return a + (b - a) * u;
}

function interpolatePlayers(
  a: PlayerState[],
  b: PlayerState[],
  u: number,
  dt: number,
): PlayerState[] {
  const bySlot = new Map<number, PlayerState>();
  for (const p of a) bySlot.set(p.slotId, p);

  return b.map((p1) => {
    const p0 = bySlot.get(p1.slotId);
    if (!p0) return clonePlayer(p1);
    const meta = u < 0.5 ? p0 : p1;
    return {
      slotId: p1.slotId,
      x: hermite(p0.x, p0.vx, p1.x, p1.vx, u, dt),
      y: hermite(p0.y, p0.vy, p1.y, p1.vy, u, dt),
      vx: lerp(p0.vx, p1.vx, u),
      vy: lerp(p0.vy, p1.vy, u),
      heading: meta.heading,
      flags: meta.flags,
      gliding: meta.gliding,
      speaking: meta.speaking,
      drifting: meta.drifting,
      cosmeticId: meta.cosmeticId,
    };
  });
}

function interpolateBoids(a: BoidState[], b: BoidState[], u: number, dt: number): BoidState[] {
  return b.map((b1, i) => {
    const b0 = a[i];
    if (!b0) return cloneBoid(b1);
    return {
      x: hermite(b0.x, b0.vx, b1.x, b1.vx, u, dt),
      y: hermite(b0.y, b0.vy, b1.y, b1.vy, u, dt),
      vx: lerp(b0.vx, b1.vx, u),
      vy: lerp(b0.vy, b1.vy, u),
      species: b1.species,
    };
  });
}

function interpolateRipples(a: RippleState[], b: RippleState[], u: number): RippleState[] {
  return b.map((r1, i) => {
    const r0 = a[i];
    if (!r0) return cloneRipple(r1);
    return { ...r1, radius: lerp(r0.radius, r1.radius, u) };
  });
}

function interpolateVortices(a: VortexState[], b: VortexState[], u: number): VortexState[] {
  return b.map((v1, i) => {
    const v0 = a[i];
    if (!v0) return cloneVortex(v1);
    return { ...v1, radius: lerp(v0.radius, v1.radius, u) };
  });
}

function interpolateShrines(a: number[], b: number[], u: number): number[] {
  return b.map((b1, i) => {
    const a1 = a[i];
    return a1 === undefined ? b1 : lerp(a1, b1, u);
  });
}

function interpolateSnapshots(s0: Snapshot, s1: Snapshot, u: number, dt: number): Snapshot {
  return {
    tick: s1.tick,
    phase: u < 0.5 ? s0.phase : s1.phase,
    playerCount: s1.playerCount,
    rippleCount: s1.rippleCount,
    vortexCount: s1.vortexCount,
    boidCount: s1.boidCount,
    players: interpolatePlayers(s0.players, s1.players, u, dt),
    shrines: interpolateShrines(s0.shrines, s1.shrines, u),
    ripples: interpolateRipples(s0.ripples, s1.ripples, u),
    vortices: interpolateVortices(s0.vortices, s1.vortices, u),
    boids: interpolateBoids(s0.boids, s1.boids, u, dt),
  };
}

export class SnapshotBuffer {
  private readonly delayMs: number;
  private readonly snapshots: TimedSnapshot[] = [];
  private lastArrivalMs: number | null = null;
  private lastDeltaMs: number | null = null;
  private jitterMs = 0;

  constructor(delayMs = DEFAULT_DELAY_MS) {
    this.delayMs = delayMs;
  }

  get snapshotJitterMs(): number {
    return this.jitterMs;
  }

  push(snapshot: Snapshot, arrivalMs = performance.now()): void {
    if (this.lastArrivalMs !== null) {
      const delta = arrivalMs - this.lastArrivalMs;
      if (this.lastDeltaMs !== null) {
        const d = Math.abs(delta - this.lastDeltaMs);
        this.jitterMs += (d - this.jitterMs) / 16;
      }
      this.lastDeltaMs = delta;
    }
    this.lastArrivalMs = arrivalMs;

    this.snapshots.push({ time: arrivalMs, snapshot });
    if (this.snapshots.length > MAX_SNAPSHOTS) {
      this.snapshots.splice(0, this.snapshots.length - MAX_SNAPSHOTS);
    }
  }

  sample(nowMs = performance.now()): Snapshot | null {
    const count = this.snapshots.length;
    if (count === 0) return null;

    const target = nowMs - this.delayMs;
    const first = this.snapshots[0];
    if (target <= first.time) return cloneSnapshot(first.snapshot);

    const last = this.snapshots[count - 1];
    if (target >= last.time) return cloneSnapshot(last.snapshot);

    for (let i = 0; i < count - 1; i++) {
      const s0 = this.snapshots[i];
      const s1 = this.snapshots[i + 1];
      if (target >= s0.time && target <= s1.time) {
        const span = s1.time - s0.time;
        const u = span > 0 ? (target - s0.time) / span : 1;
        return interpolateSnapshots(s0.snapshot, s1.snapshot, u, span / 1000);
      }
    }
    return cloneSnapshot(last.snapshot);
  }
}
