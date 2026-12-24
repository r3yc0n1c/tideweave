# Tideweave v1 — Engineering Backlog

**Workflow:** Cut one branch per ticket (`feat/TW-XXX-short-slug` from `main`), write failing tests first (TDD), verify acceptance criteria, then merge.

## Execution Roadmap

| Slice | Tickets | Goal |
| :--- | :--- | :--- |
| **0. Bootstrap** | `TW-001` – `TW-002` | Monorepo scaffold, `Makefile`, `/healthz`, config & graceful shutdown |
| **1. Sim Engine** | `TW-101` – `TW-106` | Curl noise, Spatial Hash, 4-species Boids, Relays, Rankine Vortices, Shrines + Prim's MST (`0 allocs/op`) |
| **2. Netcode & Canvas** | `TW-201` – `TW-205` | Binary codec, 20 Hz room hub, Hermite client, Practice Pond, Tech Inspector |
| **3. Assets, Feel & Audio** | `TW-301` – `TW-304` | CC0 manifest, unified controls, 5-phase + species/vortex/MST visuals, pentatonic + arpeggio synth |
| **4. Auth & Persistence** | `TW-401` – `TW-404` | Neon migrations, Google OIDC + JWT/WS tickets, 3-widget HUD, profile + postcard export |
| **5. P2P Voice Chat** | `TW-501` – `TW-504` | WS signaling, Metered TURN proxy, WebRTC Perfect Negotiation, VAD + Spatial audio |
| **6. Resilience & $0 Deploy** | `TW-601` – `TW-603` | 30s mobile grace slot, Dockerfile, Render + Cloudflare Pages + README benchmarks |

---

## Slice 0 — Repository Bootstrap

### `TW-001` — Monorepo scaffold, `Makefile`, and Go + Vite toolchains
- **Priority:** P0 | **Estimate:** 1 pt | **Depends on:** None
- **Scope:** `Makefile`, `.env.example`, `.gitignore`, `server/go.mod`, `server/cmd/server/main.go`, `client/` (Vite + TypeScript + Tailwind v4), `docs/protocol.md`.
- **Acceptance Criteria:**
  - `GET /healthz` returns `200 {"status":"ok"}` with CORS restricted to `FRONTEND_ORIGIN`.
  - `make dev` runs Go (`:51337`) and Vite (`:31337`) concurrently and cleanly terminates both on `SIGINT`.
  - `make test` executes `go test ./...` and `pnpm --dir client typecheck`.
- **Verify:** `make test && curl -sf http://localhost:8080/healthz`

### `TW-002` — Config validation, `slog` logging & graceful shutdown
- **Priority:** P1 | **Estimate:** 1 pt | **Depends on:** `TW-001`
- **Scope:** `server/cmd/server/main.go`, `server/internal/config/config.go`
- **Acceptance Criteria:**
  - Validates required env vars on startup (fails fast in prod mode; sensible dev defaults locally).
  - Handles `SIGINT`/`SIGTERM` with a 10s `http.Server.Shutdown` drain and JSON `log/slog` output.
- **Verify:** `go test -v ./internal/config/...`

---

## Slice 1 — Pure Deterministic Simulation Engine (`server/internal/sim`)

### `TW-101` — Seeded 2D Simplex Curl Noise field
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-001`
- **Scope:** `server/internal/sim/curl.go`, `server/internal/sim/curl_test.go`
- **Acceptance Criteria:**
  - Zero external dependencies; deterministic for a given `seed int64`.
  - Numerical divergence $\left|\frac{\partial v_x}{\partial x} + \frac{\partial v_y}{\partial y}\right| < 10^{-3}$ verified across 1,000 sampled points.
  - `BenchmarkCurlVelocity` reports `0 B/op, 0 allocs/op`.
- **Verify:** `go test -v -bench=BenchmarkCurl -benchmem ./internal/sim`

### `TW-102` — Intrusive flat-array Spatial Hash Grid (`30 × 20`)
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-001`
- **Scope:** `server/internal/sim/grid.go`, `server/internal/sim/grid_test.go`
- **Acceptance Criteria:**
  - Fixed `[600]int16` heads and `[100]int16` next pointers; `Reset()`, `Insert()`, `ForEachNeighbor()`.
  - Unit test proves grid neighbor lookup matches brute-force $O(N^2)$ scan identically across interior and boundary positions.
  - `BenchmarkGridRebuildAndQuery` reports `0 B/op, 0 allocs/op`.
- **Verify:** `go test -v -bench=BenchmarkGrid -benchmem ./internal/sim`

### `TW-103` — 4-Species Particle-Life Boids + shoreline & curl blending
- **Priority:** P0 | **Estimate:** 3 pt | **Depends on:** `TW-101`, `TW-102`
- **Scope:** `server/internal/sim/species.go`, `server/internal/sim/boids.go`, `server/internal/sim/world.go`, `server/internal/sim/boids_test.go`
- **Acceptance Criteria:**
  - Static index mapping (`0..64` Lantern Koi, `65..82` Glass Minnows, `83..94` Elder Moon-Koi, `95..99` Prism Spirits) driven by `[4][4]float32` interaction matrix.
  - Glass Minnows flee hard pulses and drift toward slow gliding boats; Prism Spirits track Lantern Koi; Elder Moon-Koi resist solo ripples.
  - 1,200-tick run (60s) produces zero NaNs, stays in bounds, and is byte-identical across repeated seeded runs.
- **Verify:** `go test -v -run TestBoids\|TestSpecies ./internal/sim`

### `TW-104` — Spring-damper boats, Constructive Interference & Ripple Relay Chains
- **Priority:** P0 | **Estimate:** 3 pt | **Depends on:** `TW-103`
- **Scope:** `server/internal/sim/player.go`, `server/internal/sim/ripple.go`, `server/internal/sim/ripple_test.go`
- **Acceptance Criteria:**
  - Critically damped steering converges smoothly without overshoot.
  - Enforces `0.75 s` pulse cooldown and `MaxRipples = 16` ring wrap.
  - Overlapping ripples from 2 distinct `OwnerSlot`s trigger `Resonant = true`, emit `EventResonanceHit`, and apply $1.6\times$ shrine-angled herding boost; same-player ripples do NOT trigger resonance.
  - Pulsing while another player's wavefront is within `45` units increments `ChainCount` (`1..8`), scales reach/force, unlocks Elder Moon-Koi herding at `chain >= 2`, and emits `EventRelayChain`.
- **Verify:** `go test -v -run TestRipple\|TestRelay\|TestBoat ./internal/sim`

### `TW-105` — Rankine Vortex Sculpting (gesture detection + swirl field)
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-104`
- **Scope:** `server/internal/sim/vortex.go`, `server/internal/sim/vortex_test.go`
- **Acceptance Criteria:**
  - Fixed `[24]Vec2` turn buffer per player detects $|\sum\Delta\theta| \ge 1.5\pi$ (CW or CCW) above `65` u/s speed and spawns a `Vortex` at the loop centroid with `3.5 s` cooldown.
  - Rankine velocity profile is finite at $r = 0$ (solid-body core inside $R_v = 75$, $1/r$ outside, smooth zero cutoff at `320` units) and applies full steering authority to Elder Moon-Koi.
  - Unit test confirms circular input spawns signed CW/CCW vortex, straight-line input does not, and zero NaNs at $r = 0$.
- **Verify:** `go test -v -run TestVortex ./internal/sim`

### `TW-106` — Lotus shrines, Prim's MST Constellation & `0 allocs/op` full-step proof
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-105`
- **Scope:** `server/internal/sim/shrine.go`, `server/internal/sim/constellation.go`, `server/internal/sim/world_bench_test.go`
- **Acceptance Criteria:**
  - Shrines weight progress by `speciesShrineValue` (`1× / 1.5× / 4× / 5×`), emit `EventShrineBloom`, cycle `Phase` (`0..4`), and reset after all 5 bloom + 6s hold.
  - Shrine blooms and `chainCount >= 3` relays append a `Star` (`MaxStars = 32`) and recompute the Euclidean MST via fixed-array Prim's algorithm (verified acyclic, connected, minimal total edge weight).
  - `BenchmarkWorldStep` (4 active players, 8 ripples, 2 vortices, 100 boids) runs in `< 500 µs/op` with **`0 B/op`, `0 allocs/op`**.
- **Verify:** `go test -race -bench=BenchmarkWorldStep -benchmem ./internal/sim`

---

## Slice 2 — Binary Wire Protocol, Room Hub & Canvas Renderer

### `TW-201` — Little-endian binary protocol codec + `sync.Pool` buffers
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-106`
- **Scope:** `server/internal/proto/codec.go`, `server/internal/proto/codec_test.go`, `docs/protocol.md`
- **Acceptance Criteria:**
  - Encodes/decodes `0x01 INPUT`, `0x02 SNAPSHOT` (including `vortices[]` and ripple `chainCount`), `0x03 EVENT` (`1..6`), and `0x04 DEBUG_METRICS`.
  - Round-trip quantization tests verify position error `< 0.05` u and velocity error `< 2.1` u/s; fuzz test confirms zero panics on malformed input.
  - `BenchmarkEncodeSnapshot` achieves **`0 allocs/op`** using `sync.Pool`.
- **Verify:** `go test -race -bench=BenchmarkEncodeSnapshot -benchmem ./internal/proto`

### `TW-202` — In-memory Room Hub, 20 Hz goroutine loop & Quick Chill
- **Priority:** P0 | **Estimate:** 3 pt | **Depends on:** `TW-201`
- **Scope:** `server/internal/room/hub.go`, `server/internal/room/room.go`, `server/internal/room/ws.go`, `server/internal/room/room_test.go`
- **Acceptance Criteria:**
  - Collision-free 6-char Crockford Base32 room codes; `room=quick` joins oldest open `< 4`-player room or creates one.
  - Dedicated 20 Hz room goroutine broadcasts binary snapshots/events and sends `constellation_update` JSON only when a star spawns.
  - Slow outbound client channels drop stale snapshots without stalling the room tick; empty rooms self-GC after 60s with zero goroutine leaks under `-race`.
- **Verify:** `go test -race -v ./internal/room`

### `TW-203` — Client binary WS decoder + Cubic Hermite snapshot interpolator
- **Priority:** P0 | **Estimate:** 3 pt | **Depends on:** `TW-201`, `TW-202`
- **Scope:** `client/src/net/protocol.ts`, `client/src/net/interpolator.ts`, `client/src/net/wsClient.ts`, `client/src/net/interpolator.test.ts`
- **Acceptance Criteria:**
  - TypeScript `DataView` decoder matches `docs/protocol.md` byte-for-byte (verified against Go golden snapshot bytes in Vitest).
  - 100 ms snapshot buffer evaluates $C^1$ Cubic Hermite splines for 60 FPS motion of players, boids, ripples, and vortices.
- **Verify:** `pnpm --dir client test`

### `TW-204` — Canvas 2D lake renderer, spring camera & Offline Practice Pond
- **Priority:** P0 | **Estimate:** 3 pt | **Depends on:** `TW-203`
- **Scope:** `client/src/render/canvas.ts`, `client/src/render/camera.ts`, `client/src/practice/pond.ts`
- **Acceptance Criteria:**
  - Crisp `devicePixelRatio` scaling on desktop & mobile; smooth spring-follow camera clamped to `2400 × 1600`.
  - Immediately runs a local Practice Pond (30 boids, local curl noise, ripples, vortices) on load while polling `/healthz` every 2.5s; smoothly reveals Google Sign-In / Join controls once backend returns `200`.
- **Verify:** `pnpm --dir client typecheck && pnpm --dir client build`

### `TW-205` — Hidden Tech Inspector Overlay (`?debug=1` / `` ` ``)
- **Priority:** P1 | **Estimate:** 2 pt | **Depends on:** `TW-202`, `TW-204`
- **Scope:** `client/src/render/debugOverlay.ts`, `server/internal/room/room.go`
- **Acceptance Criteria:**
  - Off by default; toggled via backtick or `?debug=1`, sending `{"op":"debug_toggle","enabled":true}`.
  - Renders $30 \times 20$ Spatial Hash occupancy heat, combined Curl + Rankine Vortex flow arrows, ripple resonance/relay radii, MST edges, server `stepMicros`, client FPS, WS KB/s, snapshot jitter, and ICE transport mode.
- **Verify:** `pnpm --dir client typecheck` + manual `?debug=1` check

---

## Slice 3 — CC0 Assets, Controls, Visuals & Procedural Audio

### `TW-301` — Option A CC0 Sprite Manifest (`< 100 KB`) & Procedural Koi/Lotus Renderers
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-204`
- **Scope:** `client/public/assets/manifest.json`, `client/public/assets/*.webp`, `client/src/render/assets.ts`, `client/src/render/creatures.ts`
- **Acceptance Criteria:**
  - Pulls top-down wooden hull (`skiff_amber`, tinted runtime variant for `skiff_jade`), shoreline stones (`shore_rock`), lily/foliage (`lily_pad_01`), and radial halo (`glow_soft`) from **Kenney Pirate Pack**, **Particle Pack**, and **Foliage Sprites** (CC0), converted to WebP totaling `< 100 KB`.
  - Loads sprites via `manifest.json` (`pivot`, `scale`, `blend: "lighter"`) with procedural fallback if any sprite is missing.
  - Implements procedural **4-segment undulating koi** (`Math.sin(t * speed)` spine wave + additive `glow_soft` halo) visually differentiating all 4 species by length, fin sweep, and color—zero static fish PNGs required.
  - Implements procedural **continuous-bloom lotus shrine** (8 rotated Bézier petals interpolated smoothly by `shrine.progress / 255` from closed bud to wide golden bloom).
- **Verify:** `pnpm --dir client build` (confirm `du -sh client/public/assets` `< 100 KB`)

### `TW-302` — Unified single-pointer mobile/desktop controls + WASD
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-203`, `TW-204`
- **Scope:** `client/src/input/controller.ts`, `client/src/input/controller.test.ts`
- **Acceptance Criteria:**
  - Pointer down + drag projects screen coords to world `(targetX, targetY)` with `touch-action: none` (supports smooth circular dragging for Rankine Vortices).
  - Quick tap (`< 180 ms`, `< 12 px` drag), click, or `Space` sets `pulse` edge bit; optional `WASD`/Arrows map to the same vector.
  - Throttled to 20 Hz with immediate flush on pulse edge.
- **Verify:** `pnpm --dir client test`

### `TW-303` — 5-phase palettes, species silhouettes, vortices & MST constellation sky
- **Priority:** P1 | **Estimate:** 2 pt | **Depends on:** `TW-301`
- **Scope:** `client/src/render/palettes.ts`, `client/src/render/effects.ts`
- **Acceptance Criteria:**
  - Smoothly interpolates water & ambient light across 5 phases over 4s.
  - Visually differentiates all 4 species (warm amber Lantern Koi, translucent cyan Glass Minnows, large slow-glowing Elder Moon-Koi, prismatic trailing Prism Spirits).
  - Draws swirling Rankine Vortex ribbons, golden Resonance/Relay wave highlights, and twinkling Prim's MST constellation reflections under the water.
- **Verify:** `pnpm --dir client typecheck`

### `TW-304` — Procedural Web Audio pentatonic & relay arpeggio synth
- **Priority:** P1 | **Estimate:** 2 pt | **Depends on:** `TW-203`
- **Scope:** `client/src/audio/synth.ts`
- **Acceptance Criteria:**
  - Unlocks `AudioContext` on first user gesture (iOS Safari safe).
  - Synthesizes soft pentatonic chimes (`RIPPLE_SPAWN`), climbing C-major 9th arpeggios (`RELAY_CHAIN` pitch-mapped to `chainCount`), warm sub-whoosh (`VORTEX_SPAWN`), harmonic chords (`RESONANCE_HIT`), and bloom arpeggios (`SHRINE_BLOOM`).
  - Exposes `setDucking(active: boolean)` (`-6 dB` smooth ramp) and mute toggle.
- **Verify:** `pnpm --dir client typecheck` + manual mobile audio check

---

## Slice 4 — Google Auth, Neon Persistence & Minimal HUD

### `TW-401` — Neon Postgres migrations & `pgx/v5` store layer
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-002`
- **Scope:** `server/migrations/001_init.sql`, `server/internal/store/store.go`, `server/internal/store/store_test.go`
- **Acceptance Criteria:**
  - Applies `users`, `player_stats` (including `best_relay`), and `cosmetic_inventory` idempotently.
  - Implements `UpsertGoogleUser` (seeds starter cosmetics), `GetProfile`, `FlushSessionStats` (auto-unlocks milestone skins at 5/15/30 shrines and `best_relay >= 4`), and `EquipCosmetic`.
- **Verify:** `go test -v ./internal/store` (against Neon dev branch)

### `TW-402` — Pure Go Google OIDC + HMAC JWT + 15s `/api/ws-ticket`
- **Priority:** P0 | **Estimate:** 3 pt | **Depends on:** `TW-401`
- **Scope:** `server/internal/auth/oauth.go`, `server/internal/auth/jwt.go`, `server/internal/auth/ticket.go`, `server/internal/auth/auth_test.go`
- **Acceptance Criteria:**
  - PKCE + signed `state` Google OIDC flow verifying ID token and redirecting to `FRONTEND_ORIGIN/#token=<jwt>`.
  - Single-use 15s `/api/ws-ticket`; replayed or expired tickets return `401`.
  - `/ws` binds authenticated `userID` and equipped `cosmeticID` to the room slot.
- **Verify:** `go test -race -v ./internal/auth`

### `TW-403` — Minimal 3-widget corner HUD, Google login & room invite flow
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-402`, `TW-302`
- **Scope:** `client/src/ui/Hud.ts`, `client/src/ui/LoginOverlay.ts`, `client/src/api/client.ts`
- **Acceptance Criteria:**
  - Parses `#token=`, clears URL fragment via `history.replaceState`, fetches `/api/me`.
  - Supports **Quick Chill** and `?room=CODE` deep links (auto-joins room post-login).
  - Strictly 3 corner widgets: Top-Left (room code + `X/4` + copy link + peer drawer), Top-Right (Mic + Chimes + Profile/Skins drawer), Bottom-Center (5 lotus dots).
- **Verify:** `pnpm --dir client typecheck && pnpm --dir client build`

### `TW-404` — Profile drawer, cosmetic equipping & Constellation Postcard export
- **Priority:** P2 | **Estimate:** 1 pt | **Depends on:** `TW-403`, `TW-303`
- **Scope:** `client/src/ui/ProfileDrawer.ts`, `server/cmd/server/main.go`
- **Acceptance Criteria:**
  - Shows `shrines_lit`, `boids_guided`, `chill_minutes`, `best_relay`, and unlocked/locked skins.
  - Equipping an unlocked skin persists via `POST /api/cosmetics/equip`.
  - Includes a 1-tap **Save Constellation Postcard** button exporting a clean, HUD-free PNG of the current lake & MST constellation (`canvas.toDataURL('image/png')`).
- **Verify:** `go test ./internal/store && pnpm --dir client typecheck`

---

## Slice 5 — P2P WebRTC Voice Chat & Spatial Audio

### `TW-501` — Multiplexed WebRTC WS signaling & `/api/ice-servers` Metered proxy
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-202`, `TW-402`
- **Scope:** `server/internal/rtc/ice.go`, `server/internal/room/signaling.go`, `server/internal/rtc/ice_test.go`
- **Acceptance Criteria:**
  - Validates same-room membership on `sdp`/`ice` frames, stamps authoritative `from`, and relays strictly to `to`.
  - `GET /api/ice-servers` caches Metered Open Relay TURN credentials for 10 min server-side (never leaking `METERED_API_KEY`) with Google STUN fallback.
- **Verify:** `go test -race -v ./internal/rtc ./internal/room`

### `TW-502` — P2P WebRTC Audio Mesh with Perfect Negotiation
- **Priority:** P0 | **Estimate:** 3 pt | **Depends on:** `TW-501`
- **Scope:** `client/src/voice/mesh.ts`, `client/src/voice/mesh.test.ts`
- **Acceptance Criteria:**
  - Manages up to 3 `RTCPeerConnection`s with deterministic polite role (`localUserId < remoteUserId`), glare rollback, ICE restarts, and clean teardown on `peer_leave`.
  - Mic stays muted by default; lazily requests `getUserMedia` on first unmute tap.
- **Verify:** `pnpm --dir client test` + 2-device cellular/Wi-Fi voice smoke test

### `TW-503` — Voice Activity Detection (VAD), boat speaking ring & chime ducking
- **Priority:** P1 | **Estimate:** 2 pt | **Depends on:** `TW-502`, `TW-304`
- **Scope:** `client/src/voice/vad.ts`, `client/src/render/canvas.ts`
- **Acceptance Criteria:**
  - Drives local `speaking` flag in `0x01 INPUT`, glowing concentric boat rings, subtle voice-reactive lantern sparkles, and `-6 dB` chime ducking (restoring smoothly after 400 ms silence).
- **Verify:** Manual 2-browser voice test verifying speaking ring + chime ducking

### `TW-504` — Per-player mute & optional Web Audio Spatial Proximity mode
- **Priority:** P1 | **Estimate:** 2 pt | **Depends on:** `TW-502`, `TW-403`
- **Scope:** `client/src/voice/spatial.ts`, `client/src/ui/Hud.ts`
- **Acceptance Criteria:**
  - Defaults to Global Voice; toggling **Spatial Voice** routes remote streams through `PannerNode` (`distanceModel: 'inverse'`, `refDistance: 220`, `maxDistance: 1200`) updated at 20 Hz from interpolated boat coords.
  - Per-player mute silences individual remote `GainNode`s immediately.
- **Verify:** `pnpm --dir client typecheck` + manual spatial panning test

---

## Slice 6 — Mobile Resilience, Benchmarks & $0 Production Deploy

### `TW-601` — 30-second mobile backgrounding reconnect grace slot
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-202`, `TW-502`
- **Scope:** `server/internal/room/room.go`, `client/src/net/wsClient.ts`
- **Acceptance Criteria:**
  - Unexpected WS close moves slot to `drifting` for 30s; client `visibilitychange` auto-fetches a fresh `/api/ws-ticket` to reclaim the slot and renegotiate peers.
  - Unit test confirms reclaim within 30s preserves session stats and timeout after 30s flushes stats to Neon and frees slot.
- **Verify:** `go test -race -v -run TestGraceSlot ./internal/room`

### `TW-602` — Multi-stage production `Dockerfile` & Render + Cloudflare Pages deploy
- **Priority:** P0 | **Estimate:** 2 pt | **Depends on:** `TW-601`, `TW-403`
- **Scope:** `Dockerfile`, `client/public/_redirects`
- **Acceptance Criteria:**
  - Static `CGO_ENABLED=0` Go binary in `gcr.io/distroless/static-debian12:nonroot` (`< 20 MB`).
  - Verified live across desktop Chrome + mobile Safari/Android over 4G (TURN relay voice, Google OIDC, cold-start Practice Pond handoff).
- **Verify:** `docker build -t tideweave-server .` + live smoke test

### `TW-603` — Portfolio `README.md` with architecture diagram & verified benchmarks
- **Priority:** P1 | **Estimate:** 1 pt | **Depends on:** `TW-602`
- **Scope:** `README.md`
- **Acceptance Criteria:**
  - Documents Curl Noise, Spatial Hash Grid, Particle-Life Boids, Rankine Vortex, Relay Interference, Prim's MST, Hermite Interpolation, JSON vs. binary bandwidth comparison, WebRTC Perfect Negotiation, and real `go test -bench=. -benchmem` numbers.
  - Includes `?debug=1` Tech Inspector guide for interviewers.
- **Verify:** Benchmark commands reproduce cleanly from fresh clone
