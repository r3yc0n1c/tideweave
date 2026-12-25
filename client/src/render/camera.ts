export const WORLD_WIDTH = 2400;
export const WORLD_HEIGHT = 1600;

const SPRING_OMEGA = 10;

export interface Point {
  x: number;
  y: number;
}

export class Camera {
  x = WORLD_WIDTH / 2;
  y = WORLD_HEIGHT / 2;
  vx = 0;
  vy = 0;
  zoom = 1;
  viewWidth: number;
  viewHeight: number;

  constructor(viewWidth: number, viewHeight: number) {
    this.viewWidth = viewWidth;
    this.viewHeight = viewHeight;
    this.resize(viewWidth, viewHeight);
  }

  get visibleWidth(): number {
    return this.viewWidth / this.zoom;
  }

  get visibleHeight(): number {
    return this.viewHeight / this.zoom;
  }

  resize(viewWidth: number, viewHeight: number): void {
    this.viewWidth = viewWidth;
    this.viewHeight = viewHeight;
    this.zoom = Math.max(
      viewWidth / WORLD_WIDTH,
      viewHeight / WORLD_HEIGHT,
    );
    this.clamp();
  }

  snapTo(targetX: number, targetY: number): void {
    this.x = targetX;
    this.y = targetY;
    this.vx = 0;
    this.vy = 0;
    this.clamp();
  }

  follow(targetX: number, targetY: number, dt: number): void {
    const step = Math.min(Math.max(dt, 0), 0.1);
    if (step === 0) return;
    const k = SPRING_OMEGA * SPRING_OMEGA;
    const c = 2 * SPRING_OMEGA;
    this.vx += (k * (targetX - this.x) - c * this.vx) * step;
    this.vy += (k * (targetY - this.y) - c * this.vy) * step;
    this.x += this.vx * step;
    this.y += this.vy * step;
    this.clamp();
  }

  worldToScreen(wx: number, wy: number): Point {
    return {
      x: (wx - this.x) * this.zoom + this.viewWidth / 2,
      y: (wy - this.y) * this.zoom + this.viewHeight / 2,
    };
  }

  screenToWorld(sx: number, sy: number): Point {
    return {
      x: (sx - this.viewWidth / 2) / this.zoom + this.x,
      y: (sy - this.viewHeight / 2) / this.zoom + this.y,
    };
  }

  private clamp(): void {
    const halfW = this.visibleWidth / 2;
    const halfH = this.visibleHeight / 2;
    this.x = Math.min(Math.max(this.x, halfW), WORLD_WIDTH - halfW);
    this.y = Math.min(Math.max(this.y, halfH), WORLD_HEIGHT - halfH);
    if (this.x === halfW || this.x === WORLD_WIDTH - halfW) this.vx = 0;
    if (this.y === halfH || this.y === WORLD_HEIGHT - halfH) this.vy = 0;
  }
}
