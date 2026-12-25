import {
  OpDebugMetrics,
  OpEvent,
  OpSnapshot,
  decodeDebugMetrics,
  decodeEvent,
  decodeSnapshot,
  encodeInput,
  type DebugMetrics,
  type GameEvent,
  type InputState,
  type Snapshot,
} from "./protocol";
import { SnapshotBuffer } from "./interpolator";

export interface ShrinePoint {
  x: number;
  y: number;
}

export interface StarPoint {
  x: number;
  y: number;
  kind: number;
}

export interface Constellation {
  stars: StarPoint[];
  edges: [number, number][];
}

export interface PeerInfo {
  slot: number;
  userId: string;
}

export interface RoomStateMessage {
  op: "room_state";
  roomCode: string;
  selfSlot: number;
  selfUserId: string;
  shrines: ShrinePoint[];
  constellation: Constellation;
  peers: PeerInfo[];
}

export interface ConstellationUpdateMessage {
  op: "constellation_update";
  stars: StarPoint[];
  edges: [number, number][];
}

export interface PeerJoinMessage {
  op: "peer_join";
  slot?: number;
  userId?: string;
  peer?: PeerInfo;
  [key: string]: unknown;
}

export interface PeerLeaveMessage {
  op: "peer_leave";
  slot?: number;
  userId?: string;
  peer?: PeerInfo;
  [key: string]: unknown;
}

export interface SdpMessage {
  op: "sdp";
  from?: string;
  to: string;
  payload: unknown;
}

export interface IceMessage {
  op: "ice";
  from?: string;
  to: string;
  payload: unknown;
}

export interface DebugToggleMessage {
  op: "debug_toggle";
  enabled: boolean;
}

export type ServerMessage =
  | RoomStateMessage
  | ConstellationUpdateMessage
  | PeerJoinMessage
  | PeerLeaveMessage
  | SdpMessage
  | IceMessage
  | DebugToggleMessage;

export interface WsClientHandlers {
  onOpen?: () => void;
  onClose?: (event: CloseEvent) => void;
  onError?: (error: Event | Error) => void;
  onSnapshot?: (snapshot: Snapshot, bytes: Uint8Array) => void;
  onEvent?: (event: GameEvent) => void;
  onDebugMetrics?: (metrics: DebugMetrics) => void;
  onText?: (message: ServerMessage) => void;
}

interface TrafficSample {
  time: number;
  bytes: number;
}

const TRAFFIC_WINDOW_MS = 1000;
const textEncoder = new TextEncoder();

export class WsClient {
  readonly snapshotBuffer = new SnapshotBuffer();
  private readonly traffic: TrafficSample[] = [];
  private ws: WebSocket | null = null;

  constructor(
    private readonly url: string,
    private readonly handlers: WsClientHandlers = {},
  ) {}

  get connected(): boolean {
    return this.ws !== null && this.ws.readyState === WebSocket.OPEN;
  }

  get snapshotJitterMs(): number {
    return this.snapshotBuffer.snapshotJitterMs;
  }

  get bytesPerSecond(): number {
    const cutoff = performance.now() - TRAFFIC_WINDOW_MS;
    while (this.traffic.length > 0 && this.traffic[0].time < cutoff) {
      this.traffic.shift();
    }
    let total = 0;
    for (const sample of this.traffic) total += sample.bytes;
    return total;
  }

  connect(): void {
    if (this.ws !== null) return;
    const ws = new WebSocket(this.url);
    ws.binaryType = "arraybuffer";
    this.ws = ws;

    ws.onopen = () => {
      if (this.ws === ws) this.handlers.onOpen?.();
    };
    ws.onclose = (event) => {
      if (this.ws === ws) this.ws = null;
      this.handlers.onClose?.(event);
    };
    ws.onerror = (event) => {
      this.handlers.onError?.(event);
    };
    ws.onmessage = (event) => {
      this.handleMessage(event.data);
    };
  }

  close(code = 1000, reason = ""): void {
    const ws = this.ws;
    if (!ws) return;
    this.ws = null;
    ws.close(code, reason);
  }

  sendInput(input: InputState): boolean {
    return this.sendBytes(encodeInput(input));
  }

  sendDebugToggle(enabled: boolean): boolean {
    return this.sendJson({ op: "debug_toggle", enabled });
  }

  sendSdp(to: string, payload: unknown): boolean {
    return this.sendJson({ op: "sdp", to, payload });
  }

  sendIce(to: string, payload: unknown): boolean {
    return this.sendJson({ op: "ice", to, payload });
  }

  private sendJson(message: { op: string; [key: string]: unknown }): boolean {
    return this.sendText(JSON.stringify(message));
  }

  private sendText(text: string): boolean {
    const ws = this.ws;
    if (!ws || ws.readyState !== WebSocket.OPEN) return false;
    try {
      ws.send(text);
      this.recordTraffic(textEncoder.encode(text).byteLength, performance.now());
      return true;
    } catch (error) {
      this.handlers.onError?.(error instanceof Error ? error : new Error(String(error)));
      return false;
    }
  }

  private sendBytes(bytes: Uint8Array<ArrayBuffer>): boolean {
    const ws = this.ws;
    if (!ws || ws.readyState !== WebSocket.OPEN) return false;
    try {
      ws.send(bytes);
      this.recordTraffic(bytes.byteLength, performance.now());
      return true;
    } catch (error) {
      this.handlers.onError?.(error instanceof Error ? error : new Error(String(error)));
      return false;
    }
  }

  private recordTraffic(bytes: number, now: number): void {
    this.traffic.push({ time: now, bytes });
  }

  private handleMessage(data: unknown): void {
    const now = performance.now();
    if (typeof data === "string") {
      this.recordTraffic(textEncoder.encode(data).byteLength, now);
      this.handleText(data);
      return;
    }
    if (data instanceof ArrayBuffer) {
      this.handleBinary(new Uint8Array(data), now);
      return;
    }
    if (ArrayBuffer.isView(data)) {
      this.handleBinary(new Uint8Array(data.buffer, data.byteOffset, data.byteLength), now);
    }
  }

  private handleBinary(bytes: Uint8Array, now: number): void {
    this.recordTraffic(bytes.byteLength, now);
    if (bytes.length === 0) return;
    try {
      switch (bytes[0]) {
        case OpSnapshot: {
          const snapshot = decodeSnapshot(bytes);
          this.snapshotBuffer.push(snapshot, now);
          this.handlers.onSnapshot?.(snapshot, bytes);
          break;
        }
        case OpEvent:
          this.handlers.onEvent?.(decodeEvent(bytes));
          break;
        case OpDebugMetrics:
          this.handlers.onDebugMetrics?.(decodeDebugMetrics(bytes));
          break;
      }
    } catch (error) {
      this.handlers.onError?.(error instanceof Error ? error : new Error(String(error)));
    }
  }

  private handleText(data: string): void {
    let parsed: unknown;
    try {
      parsed = JSON.parse(data);
    } catch (error) {
      this.handlers.onError?.(error instanceof Error ? error : new Error(String(error)));
      return;
    }
    if (
      typeof parsed !== "object" ||
      parsed === null ||
      typeof (parsed as { op?: unknown }).op !== "string"
    ) {
      return;
    }
    this.handlers.onText?.(parsed as ServerMessage);
  }
}
