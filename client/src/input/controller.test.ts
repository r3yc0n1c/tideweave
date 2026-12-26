import { describe, expect, it } from "vitest";
import { Camera } from "../render/camera";
import { InputController, type InputPacket } from "./controller";

function setup(boat = { x: 1200, y: 800 }) {
  const camera = new Camera(2400, 1600);
  camera.snapTo(1200, 800);
  const packets: InputPacket[] = [];
  const controller = new InputController({
    camera,
    getBoatPosition: () => boat,
    onInput: (packet) => packets.push(packet),
  });
  return { boat, camera, controller, packets };
}

describe("InputController", () => {
  it("quick tap emits one pulse edge and resets on next tick", () => {
    const { controller, packets } = setup();

    controller.pointerDown(1300, 800, 0);
    controller.pointerUp(100);

    expect(packets).toHaveLength(1);
    expect(packets[0].pulse).toBe(true);
    expect(packets[0].gliding).toBe(false);
    expect(packets[0].targetX).toBeCloseTo(1300, 5);
    expect(packets[0].targetY).toBeCloseTo(800, 5);

    controller.update(150);
    expect(packets).toHaveLength(2);
    expect(packets[1].pulse).toBe(false);
    expect(packets[1].gliding).toBe(false);
  });

  it("long drag sets gliding without stray pulse on pointerup", () => {
    const { controller, packets } = setup();

    controller.pointerDown(1200, 800, 0);
    controller.pointerMove(1250, 800);
    controller.update(60);
    expect(packets[packets.length - 1]).toMatchObject({
      gliding: true,
      pulse: false,
    });

    controller.pointerUp(210);
    controller.update(270);
    expect(packets.some((p) => p.pulse)).toBe(false);
    expect(packets[packets.length - 1].gliding).toBe(false);
  });

  it("long stationary hold is not a tap", () => {
    const { controller, packets } = setup();

    controller.pointerDown(1300, 800, 0);
    controller.update(220);
    expect(packets[packets.length - 1].gliding).toBe(true);

    controller.pointerUp(230);
    controller.update(290);
    expect(packets.some((p) => p.pulse)).toBe(false);
  });

  it("WASD diagonal normalizes target offset and Space pulses", () => {
    const { boat, controller, packets } = setup();

    controller.keyDown("w", 0);
    controller.keyDown("d", 0);
    controller.update(50);
    const diagonal = packets[packets.length - 1];
    const dx = diagonal.targetX - boat.x;
    const dy = diagonal.targetY - boat.y;
    expect(diagonal.gliding).toBe(true);
    expect(dx).toBeGreaterThan(0);
    expect(dy).toBeLessThan(0);
    expect(Math.abs(dx)).toBeCloseTo(Math.abs(dy), 5);
    const diagonalDistance = Math.hypot(dx, dy);

    controller.keyUp("w");
    controller.keyDown("d", 60);
    controller.update(110);
    const horizontal = packets[packets.length - 1];
    expect(horizontal.targetX - boat.x).toBeCloseTo(diagonalDistance, 5);
    expect(horizontal.targetY - boat.y).toBeCloseTo(0, 5);

    controller.keyDown(" ", 120);
    const pulse = packets[packets.length - 1];
    expect(pulse.pulse).toBe(true);
    expect(pulse.gliding).toBe(true);
    controller.update(170);
    expect(packets[packets.length - 1].pulse).toBe(false);
  });

  it("click pulses without a preceding pointer sequence", () => {
    const { controller, packets } = setup();

    controller.click(100);
    expect(packets[packets.length - 1].pulse).toBe(true);
  });
});
