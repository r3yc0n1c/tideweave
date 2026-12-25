export interface SpriteEntry {
  src: string;
  pivot: [number, number];
  scale: number;
  rotationOffset: number;
  blend?: GlobalCompositeOperation;
  tint?: string;
}

export type SpriteManifest = Record<string, SpriteEntry>;

export interface LoadedSprite {
  entry: SpriteEntry;
  image: CanvasImageSource;
  width: number;
  height: number;
}

function isFiniteNumber(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value);
}

export function parseManifest(raw: unknown): SpriteManifest {
  const out: SpriteManifest = {};
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return out;

  for (const [key, value] of Object.entries(raw as Record<string, unknown>)) {
    if (!value || typeof value !== "object" || Array.isArray(value)) continue;
    const e = value as Record<string, unknown>;
    if (typeof e.src !== "string" || e.src.length === 0) continue;
    if (
      !Array.isArray(e.pivot) ||
      e.pivot.length !== 2 ||
      !isFiniteNumber(e.pivot[0]) ||
      !isFiniteNumber(e.pivot[1])
    ) {
      continue;
    }
    if (!isFiniteNumber(e.scale) || e.scale <= 0) continue;

    const entry: SpriteEntry = {
      src: e.src,
      pivot: [e.pivot[0], e.pivot[1]],
      scale: e.scale,
      rotationOffset: isFiniteNumber(e.rotationOffset) ? e.rotationOffset : 0,
    };
    if (typeof e.blend === "string") entry.blend = e.blend as GlobalCompositeOperation;
    if (typeof e.tint === "string") entry.tint = e.tint;
    out[key] = entry;
  }
  return out;
}

function loadImage(src: string): Promise<HTMLImageElement | null> {
  return new Promise((resolve) => {
    if (typeof Image === "undefined") {
      resolve(null);
      return;
    }
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = () => resolve(null);
    img.src = src;
  });
}

export class SpriteAtlas {
  private readonly sprites = new Map<string, LoadedSprite>();
  private readonly tintCache = new Map<string, HTMLCanvasElement>();

  async loadManifest(url = "/assets/manifest.json"): Promise<void> {
    this.sprites.clear();
    this.tintCache.clear();
    try {
      const res = await fetch(url);
      if (!res.ok) return;
      const manifest = parseManifest(await res.json());

      const sources = new Set<string>();
      for (const entry of Object.values(manifest)) sources.add(entry.src);

      const loaded = await Promise.all(
        [...sources].map(async (src) => [src, await loadImage(src)] as const),
      );
      const bySrc = new Map<string, HTMLImageElement | null>(loaded);

      for (const [key, entry] of Object.entries(manifest)) {
        const img = bySrc.get(entry.src);
        if (!img) continue;
        this.sprites.set(key, {
          entry,
          image: img,
          width: Math.max(1, img.naturalWidth || img.width || 1),
          height: Math.max(1, img.naturalHeight || img.height || 1),
        });
      }
    } catch {
      // Fallback to procedural rendering when the manifest is unavailable.
    }
  }

  has(key: string): boolean {
    return this.sprites.has(key);
  }

  getSprite(key: string): LoadedSprite | undefined {
    return this.sprites.get(key);
  }

  getTintedCanvas(key: string, tint?: string): HTMLCanvasElement | null {
    const sprite = this.sprites.get(key);
    if (!sprite) return null;
    const color = tint ?? sprite.entry.tint;
    if (!color) return null;

    const cacheKey = `${key}\u0000${color}`;
    const cached = this.tintCache.get(cacheKey);
    if (cached) return cached;
    if (typeof document === "undefined") return null;

    const canvas = document.createElement("canvas");
    canvas.width = sprite.width;
    canvas.height = sprite.height;
    const ctx = canvas.getContext("2d");
    if (!ctx) return null;

    ctx.drawImage(sprite.image, 0, 0, canvas.width, canvas.height);
    // Multiply keeps source shading; destination-in restores the sprite alpha mask.
    ctx.globalCompositeOperation = "multiply";
    ctx.fillStyle = color;
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.globalCompositeOperation = "destination-in";
    ctx.drawImage(sprite.image, 0, 0, canvas.width, canvas.height);
    this.tintCache.set(cacheKey, canvas);
    return canvas;
  }
}

export function drawSprite(
  ctx: CanvasRenderingContext2D,
  atlas: SpriteAtlas,
  key: string,
  x: number,
  y: number,
  rotation: number,
  alpha = 1,
  scaleMult = 1,
  runtimeTint?: string,
): boolean {
  const sprite = atlas.getSprite(key);
  if (!sprite) return false;

  ctx.save();
  try {
    const entry = sprite.entry;
    ctx.translate(x, y);
    ctx.rotate(rotation + entry.rotationOffset);
    ctx.globalAlpha *= alpha;
    ctx.globalCompositeOperation = entry.blend ?? "source-over";

    const tinted =
      runtimeTint || entry.tint ? atlas.getTintedCanvas(key, runtimeTint) : null;
    const image = tinted ?? sprite.image;
    const w = sprite.width * entry.scale * scaleMult;
    const h = sprite.height * entry.scale * scaleMult;
    ctx.drawImage(image, -entry.pivot[0] * w, -entry.pivot[1] * h, w, h);
    return true;
  } finally {
    ctx.restore();
  }
}
