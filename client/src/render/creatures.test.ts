import { describe, expect, it } from "vitest";
import { getSpeciesVisual, lotusBloomFactor } from "./creatures";

describe("getSpeciesVisual", () => {
  it("returns distinct, finite profiles for all four species", () => {
    const profiles = [0, 1, 2, 3].map((s) => getSpeciesVisual(s));
    expect(profiles.map((p) => p.species)).toEqual([0, 1, 2, 3]);

    const signatures = new Set(
      profiles.map(
        (p) =>
          `${p.bodyLength}|${p.bodyRadius}|${p.bodyColor}|${p.finColor}|${p.glowColor}|${p.waveFreq}`,
      ),
    );
    expect(signatures.size).toBe(4);

    for (const p of profiles) {
      for (const value of [
        p.bodyLength,
        p.bodyRadius,
        p.waveFreq,
        p.waveAmp,
        p.glowScale,
        p.glowAlpha,
        p.finSweep,
        p.alpha,
      ]) {
        expect(Number.isFinite(value)).toBe(true);
        expect(value).toBeGreaterThan(0);
      }
    }

    // Species-specific character checks.
    const minnow = profiles[1];
    const elder = profiles[2];
    expect(minnow.alpha).toBeLessThan(1);
    expect(minnow.waveFreq).toBeGreaterThan(profiles[0].waveFreq);
    expect(elder.bodyLength).toBeGreaterThan(profiles[0].bodyLength);
    expect(elder.waveFreq).toBeLessThan(profiles[0].waveFreq);
    expect(profiles[3].iridescent).toBe(true);
  });

  it("clamps and defaults out-of-range indices safely", () => {
    expect(getSpeciesVisual(-4).species).toBe(0);
    expect(getSpeciesVisual(99).species).toBe(3);
    expect(getSpeciesVisual(Number.NaN).species).toBe(0);
    expect(getSpeciesVisual(Number.POSITIVE_INFINITY).species).toBe(0);
    expect(getSpeciesVisual(1.9).species).toBe(1);
  });
});

describe("lotusBloomFactor", () => {
  it("maps progress 0 to dormant bud and 255 to full bloom monotonically", () => {
    expect(lotusBloomFactor(0)).toBe(0);
    expect(lotusBloomFactor(255)).toBe(1);

    let prev = -1;
    for (let p = 0; p <= 255; p++) {
      const factor = lotusBloomFactor(p);
      expect(Number.isFinite(factor)).toBe(true);
      expect(factor).toBeGreaterThanOrEqual(0);
      expect(factor).toBeLessThanOrEqual(1);
      expect(factor).toBeGreaterThanOrEqual(prev);
      prev = factor;
    }
    expect(lotusBloomFactor(-20)).toBe(0);
    expect(lotusBloomFactor(999)).toBe(1);
    expect(lotusBloomFactor(Number.NaN)).toBe(0);
  });
});
