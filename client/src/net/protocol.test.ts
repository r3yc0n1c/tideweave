import { describe, expect, it } from "vitest";
import {
  InputFlagGliding,
  InputFlagPulse,
  OpDebugMetrics,
  OpEvent,
  OpInput,
  OpSnapshot,
  decodeDebugMetrics,
  decodeEvent,
  decodeSnapshot,
  dequantX,
  dequantY,
  encodeInput,
  quantX,
  quantY,
  speciesForIndex,
} from "./protocol";

const GOLDEN_SNAPSHOT_HEX =
  "0219000000020202016400b10a14200decd6010302fcff0200817f6007097fff000000002000406a331dccffbfff8fffff436863351460888881102aca61ef257c483c4bfdda01b2ef8dd5167e3b417fc4f91e5f8cbdcdf10f3ac6d419f82815b01e13171179c42734dfcd81c1d7071547c3d39c45e6246b9f3e0ae61fd602691f157ccbc549e51cc766a85edbcfddbcf5cf3504027038ca08e908e31c8f0c1cfc9d0069db0d9aafd5c82adbb6e266c01ef3bcd6b4c7e4190b75451de5bfb796436e07247e76947ee1332e710e1e033aa22f11cef9eac570e696073b02a2d53e0cc6f7b225ced5d35f5860d2d00549c93675cc0441bedca2174436e7bd35c115298d66a71233597a98cadf37239487870dde81bac3bce5329fa59d683c05026c488dcad442a7a4220a15ed1170db101c70ab1b1ed52e3f8d1059d5f97169b04b211a463f2817cfd4412dcfeafa3badc9d0c2f0dc7fb275dce60bd470aad735d7ae6fd06eefc2b89fcfc5e52fc882e5dff7edb2e97a9ee00c4a4f9537210261eec5acf320e5e502b7de296271586bc42da8e4fcbcdfc4e2a9f1ab16ca8dd8ae6afe20cea4115f05176c82275ee4eac5666ad515f82a62017018f4de251018f8173a35657eded1ca96ffdbfce13e9e078f3620172024915d197a38e17e0c32453642bf472a42966c44d60d7952d88d0e4fe16a5484093671e39c6743c3c72041523af9791ccd6dadf0077cf5dc3b350173e3a30bc732cd3464ef21659fd4acc3e0adddb5804c3181c0d89618c8c10d946729078f1e2ca8e927be307fe4f80cdb8d51bb0bf62d1af7250015fec969952404dce45f85fce2b427a5b51a05c8390f36fcee547a7345f007e9af7c3413fd973ba6da16e8308fd58b11d7d53117410444be4c1e24234f686f603cfce1ea3c469f03e3";

function hexToBytes(hex: string): Uint8Array {
  const bytes = new Uint8Array(hex.length / 2);
  for (let i = 0; i < bytes.length; i++) {
    bytes[i] = Number.parseInt(hex.slice(i * 2, i * 2 + 2), 16);
  }
  return bytes;
}

function expectClose(actual: number, expected: number, tolerance: number): void {
  expect(Math.abs(actual - expected)).toBeLessThan(tolerance);
}

describe("binary protocol codec", () => {
  it("decodes the Go golden 0x02 SNAPSHOT byte-for-byte", () => {
    const bytes = hexToBytes(GOLDEN_SNAPSHOT_HEX);
    expect(bytes).toHaveLength(658);

    const snap = decodeSnapshot(bytes);
    expect(snap.tick).toBe(25);
    expect(snap.phase).toBe(2);
    expect(snap.playerCount).toBe(2);
    expect(snap.rippleCount).toBe(2);
    expect(snap.vortexCount).toBe(1);
    expect(snap.boidCount).toBe(100);

    expect(snap.players).toHaveLength(2);
    expect(snap.players[0]).toMatchObject({
      slotId: 0,
      gliding: true,
      speaking: false,
      drifting: false,
      cosmeticId: 3,
    });
    expectClose(snap.players[0].x, 100.25, 0.05);
    expectClose(snap.players[0].y, 200.5, 0.05);
    expectClose(snap.players[0].vx, 25.5, 2.1);
    expectClose(snap.players[0].vy, -40.25, 2.1);

    expect(snap.players[1]).toMatchObject({
      slotId: 2,
      gliding: true,
      speaking: true,
      drifting: true,
      cosmeticId: 9,
    });
    expectClose(snap.players[1].x, 2399.9, 0.05);
    expectClose(snap.players[1].y, 0.05, 0.05);
    expectClose(snap.players[1].vx, -250, 2.1);
    expectClose(snap.players[1].vy, 250, 2.1);

    expect(snap.shrines).toEqual([127, 255, 0, 0, 0]);
    expect(snap.ripples).toHaveLength(2);
    expect(snap.ripples[0]).toMatchObject({ slot: 1, resonant: true, chainCount: 3, amp: 204 });
    expectClose(snap.ripples[0].x, 300, 0.05);
    expectClose(snap.ripples[0].y, 400, 0.05);
    expectClose(snap.ripples[0].radius, 120.5, 0.01);
    expect(snap.ripples[1]).toMatchObject({ slot: 3, resonant: false, chainCount: 8, amp: 104 });
    expectClose(snap.ripples[1].radius, 600, 0.01);

    expect(snap.vortices).toHaveLength(1);
    expect(snap.vortices[0].spinStrength).toBe(-127);
    expectClose(snap.vortices[0].x, 500.5, 0.05);
    expectClose(snap.vortices[0].y, 600.5, 0.05);
    expectClose(snap.vortices[0].radius, 320, 0.01);

    expect(snap.boids).toHaveLength(100);
    expect(snap.boids[0].species).toBe(0);
    expect(snap.boids[64].species).toBe(0);
    expect(snap.boids[65].species).toBe(1);
    expect(snap.boids[82].species).toBe(1);
    expect(snap.boids[83].species).toBe(2);
    expect(snap.boids[94].species).toBe(2);
    expect(snap.boids[95].species).toBe(3);
    expect(snap.boids[99].species).toBe(3);
    expect(speciesForIndex(0)).toBe(0);
    expect(speciesForIndex(65)).toBe(1);
    expect(speciesForIndex(83)).toBe(2);
    expect(speciesForIndex(95)).toBe(3);
  });

  it("rejects malformed snapshot frames", () => {
    const bytes = hexToBytes(GOLDEN_SNAPSHOT_HEX);
    expect(() => decodeSnapshot(bytes.slice(0, -1))).toThrow();
    const wrongOp = bytes.slice();
    wrongOp[0] = OpInput;
    expect(() => decodeSnapshot(wrongOp)).toThrow();
  });

  it("round-trips 0x01 INPUT quantization and layout", () => {
    const targetX = 1234.5;
    const targetY = 987.25;
    const flags = InputFlagGliding | InputFlagPulse;
    const bytes = encodeInput({ targetX, targetY, flags });
    expect(bytes).toHaveLength(6);

    const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    expect(view.getUint8(0)).toBe(OpInput);
    expect(view.getUint16(1, true)).toBe(quantX(targetX));
    expect(view.getUint16(3, true)).toBe(quantY(targetY));
    expect(view.getUint8(5)).toBe(flags);
    expectClose(dequantX(view.getUint16(1, true)), targetX, 0.05);
    expectClose(dequantY(view.getUint16(3, true)), targetY, 0.05);
  });

  it("decodes 0x03 EVENT and 0x04 DEBUG_METRICS frames", () => {
    const eventFrame = new Uint8Array(7);
    const eventView = new DataView(eventFrame.buffer);
    eventView.setUint8(0, OpEvent);
    eventView.setUint8(1, 5);
    eventView.setUint16(2, quantX(1200), true);
    eventView.setUint16(4, quantY(800), true);
    eventView.setUint8(6, 7);
    const event = decodeEvent(eventFrame);
    expect(event.type).toBe(5);
    expectClose(event.x, 1200, 0.05);
    expectClose(event.y, 800, 0.05);
    expect(event.param).toBe(7);

    const metricsFrame = new Uint8Array(9);
    const metricsView = new DataView(metricsFrame.buffer);
    metricsView.setUint8(0, OpDebugMetrics);
    metricsView.setUint32(1, 123456, true);
    metricsView.setUint16(5, 42, true);
    metricsView.setUint16(7, 8192, true);
    expect(decodeDebugMetrics(metricsFrame)).toEqual({
      stepMicros: 123456,
      goroutines: 42,
      heapAllocKB: 8192,
    });
  });

  it("keeps snapshot opcode constant aligned", () => {
    expect(OpSnapshot).toBe(2);
  });
});
