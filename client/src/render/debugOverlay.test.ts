import { describe, expect, it, vi } from "vitest";
import {
  DEBUG_GRID_COLS,
  DEBUG_GRID_ROWS,
  DebugOverlay,
  computeOccupancyGrid,
  parseDebugEnabled,
  type DebugKeyEvent,
} from "./debugOverlay";

function keyEvent(code: string, target: unknown = null): DebugKeyEvent {
  return {
    code,
    key: code === "Backquote" ? "`" : code,
    target,
    repeat: false,
    preventDefault: vi.fn(),
  };
}

describe("DebugOverlay", () => {
  it("parses ?debug=1 from the URL query", () => {
    expect(parseDebugEnabled("?debug=1")).toBe(true);
    expect(parseDebugEnabled("?room=A7K9M2&debug=1")).toBe(true);
    expect(parseDebugEnabled("?debug=0")).toBe(false);
    expect(parseDebugEnabled("?debug=true")).toBe(false);
    expect(parseDebugEnabled("")).toBe(false);
  });

  it("toggles on Backquote and ignores text inputs", () => {
    const onToggle = vi.fn();
    const overlay = new DebugOverlay({ onToggle });
    expect(overlay.enabled).toBe(false);

    expect(overlay.handleKeyDown(keyEvent("KeyD"))).toBe(false);
    expect(overlay.enabled).toBe(false);

    for (const target of [
      { tagName: "INPUT" },
      { tagName: "TEXTAREA" },
      { tagName: "DIV", isContentEditable: true },
    ]) {
      expect(overlay.handleKeyDown(keyEvent("Backquote", target))).toBe(false);
      expect(overlay.enabled).toBe(false);
    }
    expect(onToggle).not.toHaveBeenCalled();

    const first = keyEvent("Backquote");
    expect(overlay.handleKeyDown(first)).toBe(true);
    expect(overlay.enabled).toBe(true);
    expect(first.preventDefault).toHaveBeenCalled();
    expect(onToggle).toHaveBeenLastCalledWith(true);

    expect(overlay.handleKeyDown(keyEvent("Backquote"))).toBe(true);
    expect(overlay.enabled).toBe(false);
    expect(onToggle).toHaveBeenLastCalledWith(false);
  });

  it("starts enabled from query and sends state on explicit toggle", () => {
    const onToggle = vi.fn();
    const overlay = new DebugOverlay({ initialEnabled: true, onToggle });
    expect(overlay.enabled).toBe(true);
    overlay.setEnabled(true);
    expect(onToggle).not.toHaveBeenCalled();
    overlay.setEnabled(false);
    expect(onToggle).toHaveBeenCalledWith(false);
  });
});

describe("computeOccupancyGrid", () => {
  it("tallies boids into 30x20 cells and clamps out-of-range coordinates", () => {
    const counts = computeOccupancyGrid([
      { x: 0, y: 0 },
      { x: 79.9, y: 79.9 },
      { x: 80, y: 80 },
      { x: -50, y: -50 },
      { x: 99999, y: 99999 },
      { x: 2400, y: 1600 },
    ]);

    expect(counts).toHaveLength(DEBUG_GRID_COLS * DEBUG_GRID_ROWS);
    expect(counts[0]).toBe(3);
    expect(counts[1 * DEBUG_GRID_COLS + 1]).toBe(1);
    expect(counts[(DEBUG_GRID_ROWS - 1) * DEBUG_GRID_COLS + DEBUG_GRID_COLS - 1]).toBe(2);
    expect(counts.reduce((sum, n) => sum + n, 0)).toBe(6);
  });
});
