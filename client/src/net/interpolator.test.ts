import { describe, expect, it } from "vitest";
import { SnapshotBuffer } from "./interpolator";
import type { Snapshot } from "./protocol";

function snapshot(overrides: Partial<Snapshot> = {}): Snapshot {
  return {
    tick: 0,
    phase: 0,
    playerCount: 1,
    rippleCount: 1,
    vortexCount: 1,
    boidCount: 1,
    players: [
      {
        slotId: 0,
        x: 100,
        y: 200,
        vx: 60,
        vy: -20,
        heading: 0,
        flags: 0,
        gliding: false,
        speaking: false,
        drifting: false,
        cosmeticId: 0,
      },
    ],
    shrines: [0, 0, 0, 0, 0],
    ripples: [
      { x: 300, y: 400, radius: 100, slot: 0, resonant: false, chainCount: 0, amp: 255 },
    ],
    vortices: [{ x: 500, y: 600, radius: 100, spinStrength: 10 }],
    boids: [{ x: 10, y: 20, vx: 30, vy: 40, species: 0 }],
    ...overrides,
  };
}

describe("SnapshotBuffer", () => {
  it("hits exact endpoints and analytical midpoint with non-zero velocities", () => {
    const buffer = new SnapshotBuffer();
    const p0 = snapshot();
    const p1 = snapshot({
      tick: 1,
      players: [
        {
          slotId: 0,
          x: 200,
          y: 300,
          vx: 80,
          vy: 10,
          heading: 0,
          flags: 0,
          gliding: false,
          speaking: false,
          drifting: false,
          cosmeticId: 0,
        },
      ],
      shrines: [100, 0, 0, 0, 0],
      ripples: [
        { x: 300, y: 400, radius: 200, slot: 0, resonant: false, chainCount: 0, amp: 255 },
      ],
      vortices: [{ x: 500, y: 600, radius: 300, spinStrength: 10 }],
      boids: [{ x: 20, y: 40, vx: 50, vy: -10, species: 0 }],
    });

    buffer.push(p0, 0);
    buffer.push(p1, 50);

    const start = buffer.sample(100);
    expect(start).not.toBeNull();
    expect(start!.players[0].x).toBe(100);
    expect(start!.players[0].y).toBe(200);
    expect(start!.boids[0].x).toBe(10);
    expect(start!.boids[0].y).toBe(20);

    const end = buffer.sample(150);
    expect(end).not.toBeNull();
    expect(end!.players[0].x).toBe(200);
    expect(end!.players[0].y).toBe(300);
    expect(end!.boids[0].x).toBe(20);
    expect(end!.boids[0].y).toBe(40);

    const mid = buffer.sample(125);
    expect(mid).not.toBeNull();
    expect(mid!.players[0].x).toBeCloseTo(149.875, 10);
    expect(mid!.players[0].y).toBeCloseTo(249.8125, 10);
    expect(mid!.boids[0].x).toBeCloseTo(14.875, 10);
    expect(mid!.boids[0].y).toBeCloseTo(30.3125, 10);
    expect(mid!.shrines[0]).toBeCloseTo(50, 10);
    expect(mid!.ripples[0].radius).toBeCloseTo(150, 10);
    expect(mid!.vortices[0].radius).toBeCloseTo(200, 10);
  });

  it("clamps cleanly when packets stall", () => {
    const buffer = new SnapshotBuffer();
    const p0 = snapshot();
    const p1 = snapshot({
      tick: 1,
      players: [{ ...snapshot().players[0], x: 200, y: 300, vx: 80, vy: 10 }],
      shrines: [100, 0, 0, 0, 0],
      ripples: [
        { x: 300, y: 400, radius: 200, slot: 0, resonant: false, chainCount: 0, amp: 255 },
      ],
      vortices: [{ x: 500, y: 600, radius: 300, spinStrength: 10 }],
      boids: [{ x: 20, y: 40, vx: 50, vy: -10, species: 0 }],
    });

    buffer.push(p0, 0);
    buffer.push(p1, 50);

    const stalled = buffer.sample(5000);
    expect(stalled).not.toBeNull();
    expect(stalled!.players[0].x).toBe(200);
    expect(stalled!.players[0].y).toBe(300);
    expect(stalled!.boids[0].x).toBe(20);
    expect(stalled!.boids[0].y).toBe(40);
    expect(stalled!.ripples[0].radius).toBe(200);
    expect(stalled!.shrines[0]).toBe(100);
    expect(Number.isFinite(stalled!.players[0].x)).toBe(true);
  });

  it("tracks snapshot arrival jitter", () => {
    const buffer = new SnapshotBuffer();
    buffer.push(snapshot({ tick: 0 }), 0);
    buffer.push(snapshot({ tick: 1 }), 50);
    buffer.push(snapshot({ tick: 2 }), 100);
    expect(buffer.snapshotJitterMs).toBeCloseTo(0, 6);
    buffer.push(snapshot({ tick: 3 }), 170);
    expect(buffer.snapshotJitterMs).toBeGreaterThan(0);
  });
});
