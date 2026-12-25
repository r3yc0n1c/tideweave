import { afterEach, describe, expect, it, vi } from "vitest";
import { SpriteAtlas, drawSprite, parseManifest } from "./assets";

class FakeImage {
  width = 0;
  height = 0;
  naturalWidth = 0;
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;
  private url = "";

  set src(value: string) {
    this.url = value;
    queueMicrotask(() => {
      if (this.url.includes("missing")) {
        this.onerror?.();
      } else {
        this.width = 64;
        this.height = 64;
        this.naturalWidth = 64;
        this.onload?.();
      }
    });
  }
}

function fakeCtx() {
  return {
    save: vi.fn(),
    restore: vi.fn(),
    translate: vi.fn(),
    rotate: vi.fn(),
    drawImage: vi.fn(),
    fillRect: vi.fn(),
    globalAlpha: 1,
    globalCompositeOperation: "source-over" as GlobalCompositeOperation,
    fillStyle: "",
  };
}

function fakeCanvasFactory() {
  const ctx = fakeCtx();
  const createElement = vi.fn(() => ({
    width: 0,
    height: 0,
    getContext: () => ctx,
  }));
  return { ctx, createElement };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("parseManifest", () => {
  it("validates entries and defaults rotationOffset to 0", () => {
    const manifest = parseManifest({
      good: {
        src: "/assets/good.webp",
        pivot: [0.5, 0.4],
        scale: 0.6,
        blend: "lighter",
        tint: "#5eead4",
      },
      defaulted: { src: "/assets/b.webp", pivot: [0.5, 0.5], scale: 1 },
      badPivot: { src: "/assets/c.webp", pivot: [0.5], scale: 1 },
      badScale: { src: "/assets/d.webp", pivot: [0, 0], scale: 0 },
      badSrc: { src: 42, pivot: [0, 0], scale: 1 },
    });

    expect(manifest.good).toEqual({
      src: "/assets/good.webp",
      pivot: [0.5, 0.4],
      scale: 0.6,
      rotationOffset: 0,
      blend: "lighter",
      tint: "#5eead4",
    });
    expect(manifest.defaulted.rotationOffset).toBe(0);
    expect(manifest.badPivot).toBeUndefined();
    expect(manifest.badScale).toBeUndefined();
    expect(manifest.badSrc).toBeUndefined();
    expect(parseManifest(null)).toEqual({});
  });
});

describe("SpriteAtlas loading and fallback", () => {
  it("marks missing/404 images failed without rejecting and drawSprite returns false", async () => {
    vi.stubGlobal("Image", FakeImage);
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        json: async () => ({
          good: { src: "/assets/good.webp", pivot: [0.5, 0.5], scale: 1 },
          missing: { src: "/assets/missing.webp", pivot: [0.5, 0.5], scale: 1 },
        }),
      })),
    );

    const atlas = new SpriteAtlas();
    await expect(atlas.loadManifest()).resolves.toBeUndefined();
    expect(atlas.has("good")).toBe(true);
    expect(atlas.has("missing")).toBe(false);

    const ctx = fakeCtx();
    expect(drawSprite(ctx as unknown as CanvasRenderingContext2D, atlas, "missing", 10, 20, 0)).toBe(false);
    expect(ctx.save).not.toHaveBeenCalled();
    expect(drawSprite(ctx as unknown as CanvasRenderingContext2D, atlas, "good", 10, 20, 0)).toBe(true);
    expect(ctx.drawImage).toHaveBeenCalledOnce();
  });

  it("resolves cleanly when manifest fetch fails", async () => {
    vi.stubGlobal("Image", FakeImage);
    vi.stubGlobal("fetch", vi.fn(async () => { throw new Error("offline"); }));

    const atlas = new SpriteAtlas();
    await expect(atlas.loadManifest()).resolves.toBeUndefined();
    expect(atlas.has("good")).toBe(false);
    expect(drawSprite(fakeCtx() as unknown as CanvasRenderingContext2D, atlas, "good", 0, 0, 0)).toBe(false);
  });
});

describe("tinted sprite cache", () => {
  it("reuses the same offscreen canvas for repeated (key, tint) lookups", async () => {
    vi.stubGlobal("Image", FakeImage);
    const { createElement } = fakeCanvasFactory();
    vi.stubGlobal("document", { createElement });
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        json: async () => ({
          glow: { src: "/assets/glow.webp", pivot: [0.5, 0.5], scale: 1 },
          jade: {
            src: "/assets/glow.webp",
            pivot: [0.5, 0.5],
            scale: 1,
            tint: "#5eead4",
          },
        }),
      })),
    );

    const atlas = new SpriteAtlas();
    await atlas.loadManifest();

    const a = atlas.getTintedCanvas("glow", "#ff0000");
    const b = atlas.getTintedCanvas("glow", "#ff0000");
    expect(a).not.toBeNull();
    expect(a).toBe(b);
    expect(createElement).toHaveBeenCalledTimes(1);

    const c = atlas.getTintedCanvas("glow", "#00ff00");
    expect(c).not.toBe(a);
    expect(createElement).toHaveBeenCalledTimes(2);

    // Entry-defined tint uses the same cache path.
    expect(atlas.getTintedCanvas("jade")).toBe(atlas.getTintedCanvas("jade"));
    expect(createElement).toHaveBeenCalledTimes(3);
    expect(atlas.getTintedCanvas("glow")).toBeNull();
  });
});
