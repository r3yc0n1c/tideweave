export const OpInput = 0x01;
export const OpSnapshot = 0x02;
export const OpEvent = 0x03;
export const OpDebugMetrics = 0x04;

export const InputFlagGliding = 1 << 0;
export const InputFlagPulse = 1 << 1;
export const InputFlagSpeaking = 1 << 2;

export const PlayerFlagGliding = 1 << 0;
export const PlayerFlagSpeaking = 1 << 1;
export const PlayerFlagDrifting = 1 << 2;

export const MaxPlayers = 4;
export const ShrineCount = 5;
export const MaxRipples = 16;
export const MaxVortices = 4;
export const BoidCount = 100;

const SnapshotHeaderSize = 10;
const PlayerSize = 10;
const RippleSize = 8;
const VortexSize = 7;
const BoidSize = 6;
const EventSize = 7;
const DebugMetricsSize = 9;

const WorldWidth = 2400;
const WorldHeight = 1600;
const MaxSpeed = 250;
const MaxRadius = 600;
const Tau = Math.PI * 2;

function clamp(value: number, lo: number, hi: number): number {
  return value < lo ? lo : value > hi ? hi : value;
}

function roundHalfAwayFromZero(value: number): number {
  return value < 0 ? -Math.round(-value) : Math.round(value);
}

export function quantX(x: number): number {
  return roundHalfAwayFromZero(clamp(x / WorldWidth, 0, 1) * 65535);
}

export function dequantX(q: number): number {
  return (q / 65535) * WorldWidth;
}

export function quantY(y: number): number {
  return roundHalfAwayFromZero(clamp(y / WorldHeight, 0, 1) * 65535);
}

export function dequantY(q: number): number {
  return (q / 65535) * WorldHeight;
}

export function quantVel(v: number): number {
  return roundHalfAwayFromZero(clamp(v / MaxSpeed, -1, 1) * 127);
}

export function dequantVel(q: number): number {
  return (q / 127) * MaxSpeed;
}

export function quantHeading(angle: number): number {
  let a = angle % Tau;
  if (a < 0) a += Tau;
  return clamp(roundHalfAwayFromZero((a / Tau) * 255), 0, 255);
}

export function dequantHeading(q: number): number {
  return (q / 255) * Tau;
}

export function quantRadius(radius: number): number {
  return roundHalfAwayFromZero(clamp(radius / MaxRadius, 0, 1) * 65535);
}

export function dequantRadius(q: number): number {
  return (q / 65535) * MaxRadius;
}

export function speciesForIndex(index: number): number {
  if (index < 0 || index > 99) {
    throw new RangeError(`boid index out of range: ${index}`);
  }
  if (index <= 64) return 0;
  if (index <= 82) return 1;
  if (index <= 94) return 2;
  return 3;
}

export interface PlayerState {
  slotId: number;
  x: number;
  y: number;
  vx: number;
  vy: number;
  heading: number;
  flags: number;
  gliding: boolean;
  speaking: boolean;
  drifting: boolean;
  cosmeticId: number;
}

export interface RippleState {
  x: number;
  y: number;
  radius: number;
  slot: number;
  resonant: boolean;
  chainCount: number;
  amp: number;
}

export interface VortexState {
  x: number;
  y: number;
  radius: number;
  spinStrength: number;
}

export interface BoidState {
  x: number;
  y: number;
  vx: number;
  vy: number;
  species: number;
}

export interface Snapshot {
  tick: number;
  phase: number;
  playerCount: number;
  rippleCount: number;
  vortexCount: number;
  boidCount: number;
  players: PlayerState[];
  shrines: number[];
  ripples: RippleState[];
  vortices: VortexState[];
  boids: BoidState[];
}

export interface GameEvent {
  type: number;
  x: number;
  y: number;
  param: number;
}

export interface DebugMetrics {
  stepMicros: number;
  goroutines: number;
  heapAllocKB: number;
}

export interface InputState {
  targetX: number;
  targetY: number;
  flags: number;
}

function viewOf(bytes: Uint8Array): DataView {
  return new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
}

export function encodeInput(input: InputState): Uint8Array<ArrayBuffer> {
  const bytes = new Uint8Array(6);
  const view = new DataView(bytes.buffer);
  view.setUint8(0, OpInput);
  view.setUint16(1, quantX(input.targetX), true);
  view.setUint16(3, quantY(input.targetY), true);
  view.setUint8(5, input.flags & 0xff);
  return bytes;
}

export function decodeSnapshot(bytes: Uint8Array): Snapshot {
  if (bytes.length < SnapshotHeaderSize) {
    throw new Error(`snapshot too short: ${bytes.length}`);
  }
  const view = viewOf(bytes);
  if (view.getUint8(0) !== OpSnapshot) {
    throw new Error(`unexpected snapshot opcode: ${view.getUint8(0)}`);
  }

  const playerCount = view.getUint8(6);
  const rippleCount = view.getUint8(7);
  const vortexCount = view.getUint8(8);
  const boidCount = view.getUint8(9);
  if (
    playerCount > MaxPlayers ||
    rippleCount > MaxRipples ||
    vortexCount > MaxVortices ||
    boidCount > BoidCount
  ) {
    throw new Error("snapshot count out of range");
  }

  const expected =
    SnapshotHeaderSize +
    playerCount * PlayerSize +
    ShrineCount +
    rippleCount * RippleSize +
    vortexCount * VortexSize +
    boidCount * BoidSize;
  if (bytes.length !== expected) {
    throw new Error(`snapshot length ${bytes.length}, want ${expected}`);
  }

  let o = SnapshotHeaderSize;
  const players: PlayerState[] = [];
  for (let i = 0; i < playerCount; i++) {
    const flags = view.getUint8(o + 8);
    players.push({
      slotId: view.getUint8(o),
      x: dequantX(view.getUint16(o + 1, true)),
      y: dequantY(view.getUint16(o + 3, true)),
      vx: dequantVel(view.getInt8(o + 5)),
      vy: dequantVel(view.getInt8(o + 6)),
      heading: dequantHeading(view.getUint8(o + 7)),
      flags,
      gliding: (flags & PlayerFlagGliding) !== 0,
      speaking: (flags & PlayerFlagSpeaking) !== 0,
      drifting: (flags & PlayerFlagDrifting) !== 0,
      cosmeticId: view.getUint8(o + 9),
    });
    o += PlayerSize;
  }

  const shrines: number[] = [];
  for (let i = 0; i < ShrineCount; i++) {
    shrines.push(view.getUint8(o));
    o += 1;
  }

  const ripples: RippleState[] = [];
  for (let i = 0; i < rippleCount; i++) {
    const meta = view.getUint8(o + 6);
    ripples.push({
      x: dequantX(view.getUint16(o, true)),
      y: dequantY(view.getUint16(o + 2, true)),
      radius: dequantRadius(view.getUint16(o + 4, true)),
      slot: meta & 0x03,
      resonant: (meta & (1 << 2)) !== 0,
      chainCount: (meta >> 3) & 0x0f,
      amp: view.getUint8(o + 7),
    });
    o += RippleSize;
  }

  const vortices: VortexState[] = [];
  for (let i = 0; i < vortexCount; i++) {
    vortices.push({
      x: dequantX(view.getUint16(o, true)),
      y: dequantY(view.getUint16(o + 2, true)),
      radius: dequantRadius(view.getUint16(o + 4, true)),
      spinStrength: view.getInt8(o + 6),
    });
    o += VortexSize;
  }

  const boids: BoidState[] = [];
  for (let i = 0; i < boidCount; i++) {
    boids.push({
      x: dequantX(view.getUint16(o, true)),
      y: dequantY(view.getUint16(o + 2, true)),
      vx: dequantVel(view.getInt8(o + 4)),
      vy: dequantVel(view.getInt8(o + 5)),
      species: speciesForIndex(i),
    });
    o += BoidSize;
  }

  return {
    tick: view.getUint32(1, true),
    phase: view.getUint8(5),
    playerCount,
    rippleCount,
    vortexCount,
    boidCount,
    players,
    shrines,
    ripples,
    vortices,
    boids,
  };
}

export function decodeEvent(bytes: Uint8Array): GameEvent {
  if (bytes.length !== EventSize) {
    throw new Error(`event length ${bytes.length}, want ${EventSize}`);
  }
  const view = viewOf(bytes);
  if (view.getUint8(0) !== OpEvent) {
    throw new Error(`unexpected event opcode: ${view.getUint8(0)}`);
  }
  return {
    type: view.getUint8(1),
    x: dequantX(view.getUint16(2, true)),
    y: dequantY(view.getUint16(4, true)),
    param: view.getUint8(6),
  };
}

export function decodeDebugMetrics(bytes: Uint8Array): DebugMetrics {
  if (bytes.length !== DebugMetricsSize) {
    throw new Error(`metrics length ${bytes.length}, want ${DebugMetricsSize}`);
  }
  const view = viewOf(bytes);
  if (view.getUint8(0) !== OpDebugMetrics) {
    throw new Error(`unexpected metrics opcode: ${view.getUint8(0)}`);
  }
  return {
    stepMicros: view.getUint32(1, true),
    goroutines: view.getUint16(5, true),
    heapAllocKB: view.getUint16(7, true),
  };
}
