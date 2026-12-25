import { WORLD_HEIGHT, WORLD_WIDTH } from "./camera";
import { SpriteAtlas, drawSprite } from "./assets";

const TAU = Math.PI * 2;

export type SpeciesId = 0 | 1 | 2 | 3;

export interface SpeciesVisual {
  species: SpeciesId;
  bodyLength: number;
  bodyRadius: number;
  bodyColor: string;
  finColor: string;
  glowColor: string;
  glowScale: number;
  glowAlpha: number;
  waveFreq: number;
  waveAmp: number;
  finSweep: number;
  alpha: number;
  halo: boolean;
  iridescent: boolean;
}

const SPECIES_VISUALS: readonly SpeciesVisual[] = [
  {
    species: 0,
    bodyLength: 28,
    bodyRadius: 6.5,
    bodyColor: "#f59e0b",
    finColor: "#fcd34d",
    glowColor: "#fbbf24",
    glowScale: 1.15,
    glowAlpha: 0.5,
    waveFreq: 3.2,
    waveAmp: 2.4,
    finSweep: 1.0,
    alpha: 1,
    halo: true,
    iridescent: false,
  },
  {
    species: 1,
    bodyLength: 18,
    bodyRadius: 3.6,
    bodyColor: "#67e8f9",
    finColor: "#cffafe",
    glowColor: "#22d3ee",
    glowScale: 0.7,
    glowAlpha: 0.28,
    waveFreq: 8.5,
    waveAmp: 1.8,
    finSweep: 1.4,
    alpha: 0.62,
    halo: false,
    iridescent: false,
  },
  {
    species: 2,
    bodyLength: 42,
    bodyRadius: 11,
    bodyColor: "#c7d2fe",
    finColor: "#818cf8",
    glowColor: "#e0e7ff",
    glowScale: 2.1,
    glowAlpha: 0.8,
    waveFreq: 1.6,
    waveAmp: 3.6,
    finSweep: 0.75,
    alpha: 1,
    halo: true,
    iridescent: false,
  },
  {
    species: 3,
    bodyLength: 30,
    bodyRadius: 5.4,
    bodyColor: "#c084fc",
    finColor: "#fde68a",
    glowColor: "#e879f9",
    glowScale: 1.5,
    glowAlpha: 0.65,
    waveFreq: 5.2,
    waveAmp: 2.8,
    finSweep: 1.25,
    alpha: 0.95,
    halo: true,
    iridescent: true,
  },
];

export function getSpeciesVisual(species: number): SpeciesVisual {
  const index = Number.isFinite(species)
    ? Math.min(3, Math.max(0, Math.trunc(species)))
    : 0;
  return SPECIES_VISUALS[index];
}

export function lotusBloomFactor(progress: number): number {
  if (!Number.isFinite(progress)) return 0;
  return Math.min(1, Math.max(0, progress / 255));
}

export const SHRINE_POSITIONS: readonly { x: number; y: number }[] = Array.from(
  { length: 5 },
  (_, i) => ({ x: 300 + i * 450, y: 500 + ((i * 7) % 3) * 300 }),
);

export interface KoiLike {
  x: number;
  y: number;
  vx: number;
  vy: number;
  species?: number;
}

export function drawKoi(
  ctx: CanvasRenderingContext2D,
  boid: KoiLike,
  boidIndex: number,
  time: number,
  atlas: SpriteAtlas | null,
): void {
  const visual = getSpeciesVisual(boid.species ?? boidIndex % 4);
  const heading = Math.atan2(boid.vy, boid.vx);
  const baseRadius = visual.bodyRadius;
  const spacing = visual.bodyLength / 4;
  const phase = time * visual.waveFreq + boidIndex * 1.37;

  if (visual.halo) {
    const trail = visual.iridescent ? visual.bodyLength * 0.35 : 0;
    const hx = boid.x - Math.cos(heading) * trail;
    const hy = boid.y - Math.sin(heading) * trail;
    const drew = atlas
      ? drawSprite(
          ctx,
          atlas,
          "glow_soft",
          hx,
          hy,
          0,
          visual.glowAlpha,
          visual.glowScale,
          visual.glowColor,
        )
      : false;
    if (!drew) {
      ctx.save();
      ctx.globalCompositeOperation = "lighter";
      ctx.globalAlpha *= visual.glowAlpha;
      ctx.fillStyle = visual.glowColor;
      ctx.beginPath();
      ctx.arc(hx, hy, baseRadius * visual.glowScale * 2.2, 0, TAU);
      ctx.fill();
      ctx.restore();
    }
  }

  const hue = (time * 70 + boidIndex * 37) % 360;
  const bodyColor = visual.iridescent
    ? `hsl(${hue.toFixed(0)} 85% 68%)`
    : visual.bodyColor;
  const finColor = visual.iridescent
    ? `hsl(${((hue + 60) % 360).toFixed(0)} 90% 72%)`
    : visual.finColor;

  const lateral = (i: number): number =>
    Math.sin(phase + i * 1.05) * visual.waveAmp * (i / 3);
  const along = (i: number): number => spacing * (1.5 - i);

  ctx.save();
  ctx.translate(boid.x, boid.y);
  ctx.rotate(heading);
  ctx.globalAlpha *= visual.alpha;

  // Swept fins behind the segmented body.
  ctx.fillStyle = finColor;
  const pectX = along(1);
  const pectY = lateral(1);
  const sweep = baseRadius * (1.5 + visual.finSweep);
  ctx.beginPath();
  ctx.moveTo(pectX, pectY + baseRadius * 0.5);
  ctx.quadraticCurveTo(pectX - spacing * 0.8, pectY + sweep, pectX - spacing * 0.35, pectY + baseRadius * 0.3);
  ctx.closePath();
  ctx.fill();
  ctx.beginPath();
  ctx.moveTo(pectX, pectY - baseRadius * 0.5);
  ctx.quadraticCurveTo(pectX - spacing * 0.8, pectY - sweep, pectX - spacing * 0.35, pectY - baseRadius * 0.3);
  ctx.closePath();
  ctx.fill();

  const tailX = along(3);
  const tailY = lateral(3);
  const tailSweep = baseRadius * (1.2 + visual.finSweep);
  ctx.beginPath();
  ctx.moveTo(tailX, tailY);
  ctx.quadraticCurveTo(
    tailX - spacing * 0.8,
    tailY - tailSweep,
    tailX - spacing * 1.25,
    tailY - baseRadius * 0.55,
  );
  ctx.quadraticCurveTo(
    tailX - spacing * 0.9,
    tailY,
    tailX - spacing * 1.25,
    tailY + baseRadius * 0.55,
  );
  ctx.quadraticCurveTo(tailX - spacing * 0.8, tailY + tailSweep, tailX, tailY);
  ctx.closePath();
  ctx.fill();

  // Four tapered circles as an undulating spine.
  ctx.fillStyle = bodyColor;
  for (let i = 0; i < 4; i++) {
    const r = baseRadius * (1 - i * 0.16) * (i === 3 ? 0.55 : 1);
    ctx.beginPath();
    ctx.arc(along(i), lateral(i), r, 0, TAU);
    ctx.fill();
  }

  // Eye glint on the head.
  ctx.fillStyle = "rgba(255, 255, 255, 0.8)";
  ctx.beginPath();
  ctx.arc(along(0) + baseRadius * 0.35, lateral(0) - baseRadius * 0.35, Math.max(1, baseRadius * 0.18), 0, TAU);
  ctx.fill();
  ctx.restore();
}

export function drawLotusShrine(
  ctx: CanvasRenderingContext2D,
  atlas: SpriteAtlas | null,
  x: number,
  y: number,
  progress: number,
  time = 0,
): void {
  const open = lotusBloomFactor(progress);
  const glowAlpha = 0.15 + open * 0.55;

  ctx.save();
  ctx.translate(x, y);

  const drewGlow = atlas
    ? drawSprite(
        ctx,
        atlas,
        "glow_soft",
        0,
        0,
        time * 0.05,
        glowAlpha,
        0.9 + open * 1.3,
        "#fde68a",
      )
    : false;
  if (!drewGlow) {
    ctx.save();
    ctx.globalCompositeOperation = "lighter";
    ctx.globalAlpha *= glowAlpha;
    ctx.fillStyle = "#fde68a";
    ctx.beginPath();
    ctx.arc(0, 0, 34 + open * 42, 0, TAU);
    ctx.fill();
    ctx.restore();
  }

  // Concentric mossy carved stone ring.
  ctx.fillStyle = "#1e293b";
  ctx.beginPath();
  ctx.arc(0, 0, 48, 0, TAU);
  ctx.fill();
  ctx.strokeStyle = "rgba(74, 222, 128, 0.35)";
  ctx.lineWidth = 4;
  ctx.beginPath();
  ctx.arc(0, 0, 45, 0, TAU);
  ctx.stroke();
  ctx.strokeStyle = "rgba(148, 163, 184, 0.35)";
  ctx.lineWidth = 2;
  ctx.beginPath();
  ctx.arc(0, 0, 34, 0, TAU);
  ctx.stroke();
  ctx.lineWidth = 2;
  for (let k = 0; k < 12; k++) {
    const a = (k / 12) * TAU;
    ctx.beginPath();
    ctx.moveTo(Math.cos(a) * 36, Math.sin(a) * 36);
    ctx.lineTo(Math.cos(a) * 43, Math.sin(a) * 43);
    ctx.stroke();
  }

  // 8 rotated Bezier petals, smoothly opening with progress.
  const petalLen = 8 + open * 44;
  const petalWidth = 5 + open * 11;
  const petalFill = `hsl(${(190 - open * 145).toFixed(0)} ${(40 + open * 55).toFixed(0)}% ${(32 + open * 30).toFixed(0)}%)`;
  for (let i = 0; i < 8; i++) {
    ctx.save();
    ctx.rotate((i / 8) * TAU + Math.sin(time * 0.6 + i) * 0.03 * open);
    ctx.fillStyle = petalFill;
    ctx.beginPath();
    ctx.moveTo(0, 0);
    ctx.bezierCurveTo(
      petalLen * 0.35,
      -petalWidth * 0.5,
      petalLen * 0.9,
      -petalWidth * 0.5,
      petalLen,
      0,
    );
    ctx.bezierCurveTo(
      petalLen * 0.9,
      petalWidth * 0.5,
      petalLen * 0.35,
      petalWidth * 0.5,
      0,
      0,
    );
    ctx.closePath();
    ctx.fill();
    ctx.restore();
  }

  ctx.fillStyle = `rgba(254, 240, 138, ${(0.2 + open * 0.7).toFixed(3)})`;
  ctx.beginPath();
  ctx.arc(0, 0, 4 + open * 8, 0, TAU);
  ctx.fill();
  ctx.restore();
}

interface ShoreStone {
  x: number;
  y: number;
  rx: number;
  ry: number;
  rotation: number;
  shade: string;
}

interface ShoreLily {
  x: number;
  y: number;
  scale: number;
  rotation: number;
  phase: number;
}

function seededRandom(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function perimeterPoint(t: number, inset: number): { x: number; y: number } {
  const left = inset;
  const right = WORLD_WIDTH - inset;
  const top = inset;
  const bottom = WORLD_HEIGHT - inset;
  const w = right - left;
  const h = bottom - top;
  const perimeter = 2 * (w + h);
  let d = ((t % 1) + 1) % 1 * perimeter;
  if (d < w) return { x: left + d, y: top };
  d -= w;
  if (d < h) return { x: right, y: top + d };
  d -= h;
  if (d < w) return { x: right - d, y: bottom };
  d -= w;
  return { x: left, y: bottom - d };
}

const SHORE_STONES: readonly ShoreStone[] = (() => {
  const rand = seededRandom(0x301);
  const stones: ShoreStone[] = [];
  for (let i = 0; i < 56; i++) {
    const p = perimeterPoint(i / 56 + (rand() - 0.5) * 0.012, 26 + rand() * 22);
    const lightness = 22 + rand() * 12;
    stones.push({
      x: p.x,
      y: p.y,
      rx: 9 + rand() * 13,
      ry: 6 + rand() * 8,
      rotation: rand() * Math.PI,
      shade: `hsl(${210 + rand() * 18} 22% ${lightness.toFixed(0)}%)`,
    });
  }
  return stones;
})();

const SHORE_LILIES: readonly ShoreLily[] = (() => {
  const rand = seededRandom(0x302);
  const lilies: ShoreLily[] = [];
  for (let c = 0; c < 9; c++) {
    const center = perimeterPoint(c / 9 + rand() * 0.04, 64 + rand() * 36);
    const count = 2 + Math.floor(rand() * 3);
    for (let i = 0; i < count; i++) {
      lilies.push({
        x: center.x + (rand() - 0.5) * 70,
        y: center.y + (rand() - 0.5) * 70,
        scale: 0.7 + rand() * 0.5,
        rotation: rand() * Math.PI * 2,
        phase: rand() * Math.PI * 2,
      });
    }
  }
  return lilies;
})();

export function drawShoreline(
  ctx: CanvasRenderingContext2D,
  atlas: SpriteAtlas | null,
  time = 0,
): void {
  for (const stone of SHORE_STONES) {
    ctx.save();
    ctx.translate(stone.x, stone.y);
    ctx.rotate(stone.rotation);
    ctx.fillStyle = "rgba(2, 6, 23, 0.4)";
    ctx.beginPath();
    ctx.ellipse(2, 3, stone.rx + 2, stone.ry + 2, 0, 0, TAU);
    ctx.fill();
    ctx.fillStyle = stone.shade;
    ctx.beginPath();
    ctx.ellipse(0, 0, stone.rx, stone.ry, 0, 0, TAU);
    ctx.fill();
    ctx.strokeStyle = "rgba(148, 163, 184, 0.22)";
    ctx.lineWidth = 1.5;
    ctx.stroke();
    ctx.fillStyle = "rgba(186, 230, 253, 0.12)";
    ctx.beginPath();
    ctx.ellipse(-stone.rx * 0.25, -stone.ry * 0.3, stone.rx * 0.45, stone.ry * 0.35, 0, 0, TAU);
    ctx.fill();
    ctx.restore();
  }

  for (const lily of SHORE_LILIES) {
    const bob = Math.sin(time * 0.7 + lily.phase) * 1.5;
    const drew = atlas
      ? drawSprite(
          ctx,
          atlas,
          "lily_pad_01",
          lily.x,
          lily.y + bob,
          lily.rotation,
          0.9,
          lily.scale,
        )
      : false;
    if (drew) continue;

    ctx.save();
    ctx.translate(lily.x, lily.y + bob);
    ctx.rotate(lily.rotation);
    const r = 18 * lily.scale;
    ctx.fillStyle = "rgba(52, 211, 153, 0.5)";
    ctx.beginPath();
    ctx.moveTo(0, 0);
    ctx.arc(0, 0, r, 0.3, TAU - 0.3);
    ctx.closePath();
    ctx.fill();
    ctx.restore();
  }
}
