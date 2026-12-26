import type { Camera } from "../render/camera";

export interface InputPacket {
  targetX: number;
  targetY: number;
  gliding: boolean;
  pulse: boolean;
}

export interface InputControllerOptions {
  camera: Camera;
  getBoatPosition: () => { x: number; y: number };
  onInput?: (packet: InputPacket) => void;
}

export const INPUT_TICK_MS = 50;
const TAP_MAX_MS = 180;
const DRAG_THRESHOLD_PX = 12;
const KEY_LOOKAHEAD = 220;

type Direction = "up" | "down" | "left" | "right";

function isPulseKey(key: string): boolean {
  const k = key.toLowerCase();
  return k === " " || k === "space" || k === "spacebar";
}

function directionForKey(key: string): Direction | undefined {
  switch (key.toLowerCase()) {
    case "w":
    case "keyw":
    case "arrowup":
      return "up";
    case "s":
    case "keys":
    case "arrowdown":
      return "down";
    case "a":
    case "keya":
    case "arrowleft":
      return "left";
    case "d":
    case "keyd":
    case "arrowright":
      return "right";
    default:
      return undefined;
  }
}

export class InputController {
  private readonly keys = new Set<Direction>();
  private pointerActive = false;
  private pointerDownAt = 0;
  private pointerStartX = 0;
  private pointerStartY = 0;
  private pointerMoved = false;
  private pointerTarget: { x: number; y: number } | null = null;
  private lastEmitAt = Number.NEGATIVE_INFINITY;
  private lastPointerUpAt = Number.NEGATIVE_INFINITY;

  constructor(private readonly options: InputControllerOptions) {}

  pointerDown(screenX: number, screenY: number, now: number): void {
    this.pointerActive = true;
    this.pointerDownAt = now;
    this.pointerStartX = screenX;
    this.pointerStartY = screenY;
    this.pointerMoved = false;
    this.pointerTarget = this.options.camera.screenToWorld(screenX, screenY);
  }

  pointerMove(screenX: number, screenY: number): void {
    if (!this.pointerActive) return;
    const dx = screenX - this.pointerStartX;
    const dy = screenY - this.pointerStartY;
    if (Math.hypot(dx, dy) >= DRAG_THRESHOLD_PX) this.pointerMoved = true;
    this.pointerTarget = this.options.camera.screenToWorld(screenX, screenY);
  }

  pointerUp(now: number): void {
    if (!this.pointerActive) return;
    const isTap = !this.pointerMoved && now - this.pointerDownAt < TAP_MAX_MS;
    this.pointerActive = false;
    this.pointerMoved = false;
    this.lastPointerUpAt = now;
    if (isTap) this.emit(now, true);
  }

  cancelPointer(): void {
    this.pointerActive = false;
    this.pointerMoved = false;
  }

  click(now: number): void {
    this.emit(now, true);
  }

  keyDown(key: string, now: number): void {
    if (isPulseKey(key)) {
      this.emit(now, true);
      return;
    }
    const direction = directionForKey(key);
    if (direction) this.keys.add(direction);
  }

  keyUp(key: string): void {
    const direction = directionForKey(key);
    if (direction) this.keys.delete(direction);
  }

  clearInput(): void {
    this.keys.clear();
    this.cancelPointer();
  }

  update(now: number): void {
    if (now - this.lastEmitAt < INPUT_TICK_MS) return;
    this.emit(now, false);
  }

  bind(canvas: HTMLCanvasElement, target: Window = window): () => void {
    canvas.style.touchAction = "none";
    let activePointerId: number | null = null;

    const point = (event: PointerEvent) => {
      const rect = canvas.getBoundingClientRect();
      return { x: event.clientX - rect.left, y: event.clientY - rect.top };
    };

    const onPointerDown = (event: PointerEvent) => {
      if (activePointerId !== null) return;
      if (event.pointerType === "mouse" && event.button !== 0) return;
      activePointerId = event.pointerId;
      canvas.setPointerCapture?.(event.pointerId);
      const p = point(event);
      this.pointerDown(p.x, p.y, performance.now());
    };

    const onPointerMove = (event: PointerEvent) => {
      if (event.pointerId !== activePointerId) return;
      const p = point(event);
      this.pointerMove(p.x, p.y);
    };

    const onPointerUp = (event: PointerEvent) => {
      if (event.pointerId !== activePointerId) return;
      activePointerId = null;
      canvas.releasePointerCapture?.(event.pointerId);
      this.pointerUp(performance.now());
    };

    const onPointerCancel = (event: PointerEvent) => {
      if (event.pointerId !== activePointerId) return;
      activePointerId = null;
      this.cancelPointer();
    };

    const onClick = (event: MouseEvent) => {
      const now = performance.now();
      if (event.detail !== 0 && now - this.lastPointerUpAt < 500) return;
      this.click(now);
    };

    const onKeyDown = (event: KeyboardEvent) => {
      const key = event.code || event.key;
      if (isPulseKey(key) || isPulseKey(event.key)) {
        event.preventDefault();
        if (!event.repeat) this.keyDown(" ", performance.now());
        return;
      }
      if (directionForKey(key) || directionForKey(event.key)) {
        if (key.startsWith("Arrow") || event.key.startsWith("Arrow")) event.preventDefault();
        this.keyDown(key, performance.now());
      }
    };

    const onKeyUp = (event: KeyboardEvent) => {
      const key = event.code || event.key;
      if (directionForKey(key) || directionForKey(event.key)) {
        this.keyUp(key);
      }
    };

    const onBlur = () => this.clearInput();

    canvas.addEventListener("pointerdown", onPointerDown);
    canvas.addEventListener("pointermove", onPointerMove);
    canvas.addEventListener("pointerup", onPointerUp);
    canvas.addEventListener("pointercancel", onPointerCancel);
    canvas.addEventListener("click", onClick);
    target.addEventListener("keydown", onKeyDown);
    target.addEventListener("keyup", onKeyUp);
    target.addEventListener("blur", onBlur);

    return () => {
      canvas.removeEventListener("pointerdown", onPointerDown);
      canvas.removeEventListener("pointermove", onPointerMove);
      canvas.removeEventListener("pointerup", onPointerUp);
      canvas.removeEventListener("pointercancel", onPointerCancel);
      canvas.removeEventListener("click", onClick);
      target.removeEventListener("keydown", onKeyDown);
      target.removeEventListener("keyup", onKeyUp);
      target.removeEventListener("blur", onBlur);
    };
  }

  private keyboardVector(): { x: number; y: number } | null {
    const x = (this.keys.has("right") ? 1 : 0) - (this.keys.has("left") ? 1 : 0);
    const y = (this.keys.has("down") ? 1 : 0) - (this.keys.has("up") ? 1 : 0);
    if (x === 0 && y === 0) return null;
    const length = Math.hypot(x, y);
    return { x: x / length, y: y / length };
  }

  private emit(now: number, pulse: boolean): void {
    const boat = this.options.getBoatPosition();
    const direction = this.keyboardVector();
    let targetX = this.pointerTarget?.x ?? boat.x;
    let targetY = this.pointerTarget?.y ?? boat.y;
    let gliding = false;

    if (direction) {
      targetX = boat.x + direction.x * KEY_LOOKAHEAD;
      targetY = boat.y + direction.y * KEY_LOOKAHEAD;
      gliding = true;
    } else if (this.pointerActive) {
      gliding = this.pointerMoved || now - this.pointerDownAt >= TAP_MAX_MS;
    }

    this.lastEmitAt = now;
    this.options.onInput?.({
      targetX,
      targetY,
      gliding,
      pulse,
    });
  }
}
