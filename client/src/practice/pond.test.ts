import { describe, expect, it } from "vitest";
import { PracticePond, PRACTICE_BOID_COUNT } from "./pond";

function allFinite(pond: PracticePond): boolean {
  const values = [
    pond.boat.x,
    pond.boat.y,
    pond.boat.vx,
    pond.boat.vy,
    ...pond.boids.flatMap((b) => [b.x, b.y, b.vx, b.vy]),
    ...pond.ripples.flatMap((r) => [r.x, r.y, r.radius, r.life]),
    ...pond.vortices.flatMap((v) => [v.x, v.y, v.radius, v.strength, v.life]),
  ];
  return values.every(Number.isFinite);
}

describe("PracticePond", () => {
  it("spawns 30 boids and runs 120 steps without NaNs", () => {
    const pond = new PracticePond(1234);
    expect(pond.boids).toHaveLength(PRACTICE_BOID_COUNT);
    expect(PRACTICE_BOID_COUNT).toBe(30);
    for (let i = 0; i < 120; i++) {
      pond.step(1 / 60, { x: 1000 + i, y: 700 });
    }
    expect(allFinite(pond)).toBe(true);
    for (const b of pond.boids) {
      expect(b.x).toBeGreaterThanOrEqual(0);
      expect(b.x).toBeLessThanOrEqual(2400);
      expect(b.y).toBeGreaterThanOrEqual(0);
      expect(b.y).toBeLessThanOrEqual(1600);
    }
  });

  it("spawns a ripple at the boat on pulse", () => {
    const pond = new PracticePond(7);
    pond.step(1 / 60, { x: 1200, y: 800 });
    const before = pond.ripples.length;
    pond.pulse();
    expect(pond.ripples.length).toBeGreaterThan(before);
    const ripple = pond.ripples[pond.ripples.length - 1];
    expect(ripple.x).toBeCloseTo(pond.boat.x, 5);
    expect(ripple.y).toBeCloseTo(pond.boat.y, 5);
  });

  it("adds a gesture vortex and advances it", () => {
    const pond = new PracticePond(7);
    pond.addVortex(900, 600);
    expect(pond.vortices).toHaveLength(1);
    const spin = pond.vortices[0].strength;
    for (let i = 0; i < 30; i++) pond.step(1 / 60, { x: 1200, y: 800 });
    expect(allFinite(pond)).toBe(true);
    expect(Math.abs(pond.vortices[0].strength)).toBeLessThanOrEqual(Math.abs(spin));
  });
});
