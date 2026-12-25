import { describe, expect, it } from "vitest";
import { Camera, WORLD_HEIGHT, WORLD_WIDTH } from "./camera";

const MOBILE = { width: 390, height: 844 };
const DESKTOP = { width: 1920, height: 1080 };

describe("Camera", () => {
  for (const [name, viewport] of [
    ["mobile", MOBILE],
    ["desktop", DESKTOP],
  ] as const) {
    describe(name, () => {
      it("screenToWorld and worldToScreen are inverses", () => {
        const cam = new Camera(viewport.width, viewport.height);
        cam.snapTo(1100, 700);
        for (const [sx, sy] of [
          [0, 0],
          [viewport.width, viewport.height],
          [viewport.width * 0.37, viewport.height * 0.61],
        ]) {
          const w = cam.screenToWorld(sx, sy);
          const s = cam.worldToScreen(w.x, w.y);
          expect(s.x).toBeCloseTo(sx, 6);
          expect(s.y).toBeCloseTo(sy, 6);
        }
      });

      it("clamps viewport inside world at extreme targets", () => {
        const cam = new Camera(viewport.width, viewport.height);
        cam.snapTo(-5000, -5000);
        let tl = cam.screenToWorld(0, 0);
        let br = cam.screenToWorld(viewport.width, viewport.height);
        expect(tl.x).toBeCloseTo(0, 5);
        expect(tl.y).toBeCloseTo(0, 5);
        expect(br.x).toBeLessThanOrEqual(WORLD_WIDTH + 1e-6);
        expect(br.y).toBeLessThanOrEqual(WORLD_HEIGHT + 1e-6);

        cam.snapTo(99999, 99999);
        tl = cam.screenToWorld(0, 0);
        br = cam.screenToWorld(viewport.width, viewport.height);
        expect(tl.x).toBeGreaterThanOrEqual(-1e-6);
        expect(tl.y).toBeGreaterThanOrEqual(-1e-6);
        expect(br.x).toBeCloseTo(WORLD_WIDTH, 5);
        expect(br.y).toBeCloseTo(WORLD_HEIGHT, 5);

        const w = cam.worldToScreen(WORLD_WIDTH / 2, WORLD_HEIGHT / 2);
        expect(Number.isFinite(w.x)).toBe(true);
        expect(Number.isFinite(w.y)).toBe(true);
      });

      it("spring-follows toward target and stays finite", () => {
        const cam = new Camera(viewport.width, viewport.height);
        cam.snapTo(WORLD_WIDTH / 2, WORLD_HEIGHT / 2);
        const startX = cam.x;
        const startY = cam.y;
        const targetX = Math.min(
          Math.max(1500, cam.visibleWidth / 2),
          WORLD_WIDTH - cam.visibleWidth / 2,
        );
        const targetY = Math.min(
          Math.max(900, cam.visibleHeight / 2),
          WORLD_HEIGHT - cam.visibleHeight / 2,
        );
        for (let i = 0; i < 120; i++) cam.follow(1500, 900, 1 / 60);
        expect(Number.isFinite(cam.x)).toBe(true);
        expect(Number.isFinite(cam.y)).toBe(true);
        expect(Math.abs(cam.x - targetX)).toBeLessThan(5);
        expect(Math.abs(cam.y - targetY)).toBeLessThan(5);
        expect(Math.hypot(cam.x - startX, cam.y - startY)).toBeGreaterThan(1);
      });
    });
  }
});
