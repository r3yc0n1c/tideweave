# Tideweave v1 — Technical Specification

## 1. Overview & Design Goals

**Tideweave** is a 1–4 player drop-in ambient co-op browser game played on a $2400 \times 1600$ twilight lake. Players glide lantern-skiffs across calm water, weaving ripples, spinning whirlpools, and chaining water-skipping relays to guide 4 distinct species of glowing fish into 5 dormant lotus shrines. Blooming shrines shifts the lake through 5 atmospheric phases (*Dusk, Twilight, Starlight, Aurora, Dawn*, then repeats) while etching a unique **Euclidean MST Constellation** across the water's reflection.

### Engineering Constraints
- **\$0/month production hosting** (zero credit card): Cloudflare Pages + Render Free + Neon Free Postgres + Metered Open Relay TURN.
- **Lightweight local dev:** `make dev` runs Go + Vite directly with zero local Docker containers.
- **Interview-grade Go core:** Pure deterministic `internal/sim` engine targeting **0 B/op, 0 allocs/op** per tick, 20 Hz per-room goroutine loop, custom binary wire protocol with `sync.Pool`, and multiplexed WebRTC signaling.
- **Desktop + Mobile parity:** Unified 1-pointer controls (zero extra buttons for vortices or relays), iOS Safari-safe stateless auth, 30-second mobile backgrounding grace slot, and offline Practice Pond hiding cold starts.

---

## 2. Repository Layout

```text
tideweave/
├── SPEC.md
├── BACKLOG.md
├── Makefile                  # dev | test | bench | lint | build
├── Dockerfile                # Multi-stage Go scratch/distroless build for Render
├── docs/
│   └── protocol.md           # Binary framing + WebRTC signaling contract
├── server/
│   ├── go.mod
│   ├── cmd/server/main.go    # HTTP router, graceful shutdown, env config
│   ├── internal/
│   │   ├── sim/              # Pure zero-I/O deterministic physics & math engine
│   │   ├── proto/            # Little-endian binary codec + sync.Pool buffers
│   │   ├── room/             # Hub, 20 Hz room goroutines, 30s grace slots, Quick Chill
│   │   ├── auth/             # Google OIDC, HMAC-SHA256 Bearer tokens, 15s WS tickets
│   │   ├── rtc/              # WebRTC signaling router + /api/ice-servers TURN proxy
│   │   └── store/            # pgx/v5 repository (users, stats, cosmetics)
│   └── migrations/
│       └── 001_init.sql
└── client/
    ├── package.json
    ├── vite.config.ts
    ├── public/assets/        # CC0 WebP sprites + manifest.json
    └── src/
        ├── net/              # WS client, binary decoder, Hermite snapshot buffer
        ├── voice/            # WebRTC mesh, Perfect Negotiation, VAD, PannerNode
        ├── audio/            # Procedural pentatonic Web Audio synth + voice ducking
        ├── render/           # Canvas 2D renderer, glow FX, MST sky, Tech Inspector
        ├── practice/         # Offline Practice Pond loop while Render wakes
        └── ui/               # Google sign-in modal + 3-widget corner HUD
```

---

## 3. Simulation Engine (`server/internal/sim`)

### World Constants
| Constant | Value | Notes |
| :--- | :--- | :--- |
| `WorldWidth`, `WorldHeight` | `2400.0`, `1600.0` | Fixed `float32` world coordinates |
| `TickRate`, `Dt` | `20 Hz`, `0.05` s | Authoritative fixed timestep |
| `MaxPlayers` | `4` | Fixed array `[4]Player` |
| `BoidCount` | `100` | Fixed array `[100]Boid` (static species index ranges) |
| `ShrineCount` | `5` | Fixed array `[5]Shrine` |
| `MaxRipples` | `16` | Fixed ring buffer `[16]Ripple` |
| `MaxVortices` | `4` | Fixed array `[4]Vortex` (1 active per player max) |
| `MaxStars` | `32` | Fixed ring buffer `[32]Star` + `[31]Edge` MST |
| `GridCols`, `GridRows`, `CellSize` | `30`, `20`, `80.0` | 600 cells matching boid perception radius |
| `MaxSpeed` | `250.0` u/s | Velocity clamp for `int8` wire quantization |

### Zero-Allocation Guarantee
`World` owns all state inline (`[100]Boid`, `[4]Player` each with `[24]Vec2` turn history, `[5]Shrine`, `[16]Ripple`, `[4]Vortex`, `[32]Star`, `[31]Edge`, `[600]int16` grid heads, `[100]int16` intrusive next-links, `[16]Event` per-tick scratch buffer). `World.Step(dt float32)` must execute with **`0 B/op`, `0 allocs/op`** and be **bit-for-bit deterministic** for any `(seed, input sequence)`.

### Core Mathematical Models

#### 3.1 Divergence-Free 2D Simplex Curl Noise
Compute 2D Simplex scalar potential $\psi(x, y, t)$ (scale $s = 0.0018$, time drift $0.08t$) and derive velocity via central finite differences ($\epsilon = 10^{-3}$):
$$\mathbf{v}_{\text{curl}}(x, y, t) = \left( \frac{\psi(x, y+\epsilon, t) - \psi(x, y-\epsilon, t)}{2\epsilon},\; -\frac{\psi(x+\epsilon, y, t) - \psi(x-\epsilon, y, t)}{2\epsilon} \right)$$
Guarantees $\nabla \cdot \mathbf{v}_{\text{curl}} = 0$ (continuous swirling eddies, zero entity sinks).
Time-drift convention (Go server and TS client must match): $\psi(x, y, t) = \text{simplex2}(x s + 0.08 t,\; y s + 0.08 t)$.

#### 3.2 Intrusive Flat-Array Spatial Hash Grid
Each tick:
1. Reset `cellHead[0..599]` to `-1`.
2. Insert each boid $i \in [0, 99]$ at `cell = cy*30 + cx`:
   `nextBoid[i] = cellHead[cell]; cellHead[cell] = int16(i)`
3. Inspect only the $3 \times 3$ neighborhood around `(cx, cy)`, cutting neighbor checks from $O(N^2)$ ($10{,}000$) to $\approx 400$/tick.

#### 3.3 4-Species Particle-Life Boids Ecology
Keep the fixed `[100]Boid` layout with deterministic index-to-species mapping (zero extra bytes per tick on the wire):

| Index Range | Species (`uint8`) | Speed Clamp | Mass / Ripple Response | Shrine Value | Ecological Role |
| :--- | :--- | :---: | :--- | :---: | :--- |
| `0..64` (65) | **Lantern Koi (`0`)** | `[40, 150]` | $1.0\times$ normal | $1.0\times$ | Classic flocking school. |
| `65..82` (18) | **Glass Minnow (`1`)** | `[55, 195]` | Spooked ($1.8\times$ flee) by hard pulses; gently attracted to slow gliding boats ($v < 90$) | $1.5\times$ | Rewards calm, zen gliding over spamming pulses. |
| `83..94` (12) | **Elder Moon-Koi (`2`)** | `[22, 95]` | Heavy inertia ($0.2\times$ solo ripple); full response to **Resonance**, **Relay $\ge 2$**, or **Vortex** | $4.0\times$ | High-value co-op target. |
| `95..99` (5) | **Prism Spirit (`3`)** | `[45, 175]` | Rides strong curl eddies ($1.8\times$), avoids boats directly, strongly attracted to Lantern Koi | $5.0\times$ | Bait using normal koi schools; triggers extra sparkle. |

Inter-species cohesion/repulsion uses a static `[4][4]float32` interaction matrix `SpeciesMatrix[self][other]` applied inside the existing spatial-hash neighbor loop:
$$\mathbf{a}_i = w_s \mathbf{F}_s + w_a \mathbf{F}_a + \mathbf{F}_{\text{matrix}} + w_b \mathbf{F}_b + w_{\text{flow}} \mathbf{v}_{\text{curl}} + \mathbf{F}_{\text{vortex}} + \mathbf{F}_r$$

#### 3.4 Constructive Ripple Interference & Ripple Relay Chains
- **Cooldown:** `0.75 s` per player. Wavefront speed $c = 220$ u/s, lifetime $T = 2.6$ s, width $\sigma = 28.0$, decay $\lambda = 0.9$:
  $$r_k(t) = c(t - t_k), \qquad A_k(d) = \exp\!\left(-\frac{(d - r_k)^2}{2\sigma^2}\right) e^{-\lambda (t - t_k)}$$
- **Constructive Interference (Resonance):** Sum $E(\mathbf{p}) = \sum_k A_k(\|\mathbf{p} - \mathbf{c}_k\|)$. When $\ge 2$ distinct `OwnerSlot` ripples each contribute $A_k > 0.25$ and $E(\mathbf{p}) > 1.15$, mark ripples resonant (golden wave), emit `RESONANCE_HIT` (rate-limited to 1 per 400 ms), and apply a $1.6\times$ herding boost toward the nearest unlit shrine.
- **Ripple Relay Chains ("Water-Skipping"):** When Player B triggers a pulse while another player's active ripple wavefront is within $\delta = 45$ units of B's boat ($|\|\mathbf{p}_B - \mathbf{c}_A\| - r_A(t)| < 45$), the new ripple phase-locks:
  - `chainCount = min(rippleA.ChainCount + 1, 8)`
  - Wave speed & lifetime scale by $1 + 0.12 \cdot \text{chainCount}$; push strength scales by $1 + 0.15 \cdot \text{chainCount}$ (unlocking full steering on Elder Moon-Koi at `chainCount >= 2`).
  - Emits `EVENT_RELAY_CHAIN` (`param = chainCount`) climbing a C-major 9th arpeggio; hitting `chainCount >= 3` ignites a **Constellation Star** at Player B's location.

#### 3.5 Rankine Vortex Sculpting (Gesture Whirlpool)
Each boat keeps a fixed `[24]Vec2` ring buffer of its last 24 velocity samples (`1.2 s`). Each tick, sum signed turning angles:
$$\Delta\theta_t = \operatorname{atan2}(v_{x,t-1}v_{y,t} - v_{y,t-1}v_{x,t},\; v_{x,t-1}v_{x,t} + v_{y,t-1}v_{y,t})$$
When $|\sum \Delta\theta| \ge 1.5\pi$, mean boat speed $> 65$ u/s, and per-player vortex cooldown (`3.5 s`) is ready:
- Spawn a **Rankine Vortex** at the ring buffer's path centroid with core radius $R_v = 75$, signed circulation $\Gamma = \operatorname{sign}(\sum\Delta\theta)\cdot 42000$, and lifetime `5.0 s`.
- Superpose tangential swirl velocity onto nearby boids (solid-body inside $R_v$, smooth $1/r$ decay outside, zero singularity, smooth cutoff at `320` units):
  $$v_\theta(r) = \begin{cases} \dfrac{\Gamma}{2\pi R_v^2}\,r & r \le R_v \\[6pt] \dfrac{\Gamma}{2\pi r} & r > R_v \end{cases}$$
- Emits `EVENT_VORTEX_SPAWN`. Counter-rotating vortices from 2 players naturally create a high-velocity fluid corridor between them.

#### 3.6 Critically Damped Spring-Damper Boat Steering
With stiffness $k = 14.0$ and damping $2\sqrt{k} \approx 7.48$:
$$\mathbf{a}_{\text{boat}} = k(\mathbf{p}_{\text{target}} - \mathbf{p}) - 2\sqrt{k}\,\mathbf{v}$$
Clamp boat speed to `220` u/s. Idle/drifting boats damp velocity by `0.92`/tick plus gentle curl drift.

#### 3.7 Shrine Blooming, Phase Cycle & Prim's MST Constellation
- 5 shrines with capture radius `110` units. Boids inside add `0.45 * speciesShrineValue` progress/sec (gentle `-0.08`/sec decay when empty).
- Blooming a shrine emits `SHRINE_BLOOM`, increments room players' session `shrines_lit`, shifts `phase = (phase + 1) % 5`, and ignites a **Constellation Star** at the shrine's coordinates.
- **Session Constellation (Prim's Algorithm):** On every star addition (shrine bloom or `chainCount >= 3` relay), recompute the **Euclidean Minimum Spanning Tree** across `stars[0..starCount-1]` ($V \le 32$) using fixed stack arrays (`[32]float32` `minDist`, `[32]int8` `parent`, `[32]bool` `inMST`)—completes in $< 3\,\mu\text{s}$ with **`0 allocs/op`**, guaranteeing clean non-overlapping star lines.

---

## 4. Multiplexed WebSocket Wire Protocol (`server/internal/proto`)

Endpoint: `GET /ws?ticket=<one_time_token>&room=<6char_code|quick>`.
- **Binary frames:** Simulation I/O (Little-Endian, pooled buffers via `sync.Pool`).
- **Text frames (JSON):** Room state, constellation updates, WebRTC signaling, debug toggle.

### Quantization Rules
- `X` ($[0, 2400]$) $\leftrightarrow$ `uint16`: `round(x / 2400 * 65535)`
- `Y` ($[0, 1600]$) $\leftrightarrow$ `uint16`: `round(y / 1600 * 65535)`
- `Vx, Vy` ($[-250, 250]$) $\leftrightarrow$ `int8`: `round(clamp(v / 250, -1, 1) * 127)`
- `Heading` ($[0, 2\pi)$) $\leftrightarrow$ `uint8`: `round((angle mod 2pi) / 2pi * 255)`
- `Radius` ($[0, 600]$) $\leftrightarrow$ `uint16`: `round(clamp(r / 600, 0, 1) * 65535)`

### Binary Frames

#### `0x01` `INPUT` (Client to Server, 6 bytes)
| Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `opcode` | `0x01` |
| 1..2 | `uint16` | `targetX` | Quantized target X |
| 3..4 | `uint16` | `targetY` | Quantized target Y |
| 5 | `uint8` | `flags` | Bit 0: `gliding`, Bit 1: `pulse`, Bit 2: `speaking` |

#### `0x02` `SNAPSHOT` (Server to Client, ~710 bytes @ 20 Hz)
| Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `opcode` | `0x02` |
| 1..4 | `uint32` | `tick` | Monotonic room tick |
| 5 | `uint8` | `phase` | `0..4` (*Dusk..Dawn*) |
| 6 | `uint8` | `playerCount` | `P` (`0..4`) |
| 7 | `uint8` | `rippleCount` | `R` (`0..16`) |
| 8 | `uint8` | `vortexCount` | `V` (`0..4`) |
| 9 | `uint8` | `boidCount` | `B` (`100`) |
| 10.. | $P \times 10\text{B}$ | `players[]` | `slotID(u8), x(u16), y(u16), vx(i8), vy(i8), heading(u8), flags(u8: b0 glide, b1 speak, b2 drifting), cosmeticID(u8)` |
| next | $5 \times 1\text{B}$ | `shrines[5]` | `progress(u8)` (`255` = bloomed) |
| next | $R \times 8\text{B}$ | `ripples[]` | `x(u16), y(u16), radius(u16), meta(u8: b0-1 slot, b2 resonant, b3-6 chain 0..8), amp(u8)` |
| next | $V \times 7\text{B}$ | `vortices[]` | `x(u16), y(u16), radius(u16), spinStrength(i8: sign=CW/CCW, mag=0..127)` |
| next | $B \times 6\text{B}$ | `boids[]` | `x(u16), y(u16), vx(i8), vy(i8)` *(species derived from index `0..99` — 0 extra bytes)* |

#### `0x03` `EVENT` (Server to Client, 7 bytes)
| Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `opcode` | `0x03` |
| 1 | `uint8` | `eventType` | `1=SHRINE_BLOOM`, `2=RESONANCE_HIT`, `3=PHASE_SHIFT`, `4=RIPPLE_SPAWN`, `5=RELAY_CHAIN`, `6=VORTEX_SPAWN` |
| 2..3 | `uint16` | `x` | Event world X |
| 4..5 | `uint16` | `y` | Event world Y |
| 6 | `uint8` | `param` | Note index `0..7`, relay `chainCount`, or phase `0..4` |

#### `0x04` `DEBUG_METRICS` (Server to Client, 9 bytes, opt-in at 2 Hz)
`opcode(u8=0x04), stepMicros(u32), goroutines(u16), heapAllocKB(u16)`.

### Text Frames (JSON Control, Constellation & WebRTC Signaling)
- `room_state` (Server to Client on join): `{ "op": "room_state", "roomCode": "A7K9M2", "selfSlot": 0, "selfUserId": "...", "shrines": [{"x":...,"y":...}], "constellation": {"stars":[...],"edges":[[0,1]]}, "peers": [...] }`
- `constellation_update` (Server to Client on star spawn): `{ "op": "constellation_update", "stars": [{"x":...,"y":...,"kind":0|1}], "edges": [[u,v], ...] }`
- `peer_join` / `peer_leave` (Server to Client): peer metadata updates.
- `sdp` / `ice` (Bidirectional relayed by `to` userId): `{ "op": "sdp"|"ice", "from": "<uid>", "to": "<uid>", "payload": ... }`.
- `debug_toggle` (Client to Server): `{ "op": "debug_toggle", "enabled": true }`.

---

## 5. Room Lifecycle, Auth, Voice & Database

### 5.1 Room Hub (`server/internal/room`)
- Ephemeral in-memory `map[string]*Room` (`sync.RWMutex`), 6-char Crockford Base32 invite codes, plus `room=quick` (joins oldest open `< 4`-player room).
- Dedicated 20 Hz goroutine owns `sim.World` with zero mutexes inside `Step()`. Slow client channels drop stale snapshots.
- **30s Mobile Grace Slot:** Disconnected clients hold a `drifting` slot for 30s so phone lock/app-switch reconnects seamlessly; on timeout, session deltas flush asynchronously to Neon.
- Empty rooms self-GC after 60s.

### 5.2 Authentication (`server/internal/auth`)
Stateless Bearer auth + 1-time WS tickets (eliminates iOS Safari cross-site cookie blocking between `*.pages.dev` and `*.onrender.com`):
1. `GET /auth/google/login` redirects to Google OAuth 2.0 (`openid email profile`) with PKCE + signed `state`.
2. `GET /auth/google/callback` verifies Google ID token, upserts `users` + seeds starter `cosmetic_inventory`, mints 7-day **HMAC-SHA256 JWT**, redirects to `FRONTEND_ORIGIN/#token=<jwt>`.
3. `GET /api/me`, `POST /api/cosmetics/equip`, `GET /api/ice-servers` require `Authorization: Bearer <jwt>`.
4. `POST /api/ws-ticket` mints single-use 15-second random ticket for `/ws?ticket=...`.

### 5.3 WebRTC Voice Mesh & TURN Proxy (`server/internal/rtc`, `client/src/voice`)
- `GET /api/ice-servers` caches Metered Open Relay TURN credentials server-side (10 min TTL; API key never reaches client JS) with Google STUN fallback.
- **Perfect Negotiation:** Polite peer determined lexicographically (`localUserId < remoteUserId`).
- **Audio Graph:** Muted by default on join (`getUserMedia` requested lazily on first unmute). Remote audio routes through `AnalyserNode` (VAD speaking ring + `-6 dB` chime ducking), optional `PannerNode` (Global default / Spatial toggle), and per-player `GainNode`.

### 5.4 Postgres Schema (`server/migrations/001_init.sql`)
```sql
CREATE TABLE IF NOT EXISTS users (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_sub   TEXT UNIQUE NOT NULL,
    email        TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    avatar_url   TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS player_stats (
    user_id       UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    shrines_lit   INT NOT NULL DEFAULT 0,
    boids_guided  INT NOT NULL DEFAULT 0,
    chill_minutes INT NOT NULL DEFAULT 0,
    best_relay    INT NOT NULL DEFAULT 0,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS cosmetic_inventory (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_key    TEXT NOT NULL,
    source      TEXT NOT NULL CHECK (source IN ('starter', 'shrine_unlock', 'iap_v2')),
    equipped    BOOLEAN NOT NULL DEFAULT false,
    unlocked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, item_key)
);
```
*Starter:* `skiff_amber`, `lantern_warm`. *Milestone unlocks:* `lantern_aurora` (5 shrines), `lantern_lotus` (15 shrines), `skiff_jade` (30 shrines), `lantern_prism` (`best_relay >= 4`).

---

## 6. Client Rendering, Controls, Assets & HUD

- **Cubic Hermite Interpolation:** 100 ms render delay buffer evaluating $C^1$ Hermite splines at 60 FPS from 20 Hz snapshots:
  $$\mathbf{p}(u) = (2u^3 - 3u^2 + 1)\mathbf{p}_0 + (u^3 - 2u^2 + u)\Delta t\,\mathbf{v}_0 + (-2u^3 + 3u^2)\mathbf{p}_1 + (u^3 - u^2)\Delta t\,\mathbf{v}_1$$
- **Offline Practice Pond:** Instant local TypeScript simulation (30 boids, curl noise, local ripples/vortices) while polling `/healthz` to wake Render Free (~60s cold start).
- **CC0 Sprite Manifest (`/client/public/assets/manifest.json`):** Kenney CC0 WebP sprites (*Pirate Pack*, *Foliage Sprites*, *Particle Pack*) with graceful procedural Canvas fallback.
- **3-Widget Minimal HUD:**
  1. **Top-Left:** Room code + `X/4` + 1-tap copy link; dropdown for per-player mute + Global/Spatial Voice toggle.
  2. **Top-Right:** 1-tap Mic Toggle, Chime mute, Profile/Skins drawer (includes 1-tap **Save Constellation Postcard** `canvas.toDataURL('image/png')` export).
  3. **Bottom-Center:** 5 lotus milestone dots.
- **Hidden Tech Inspector (`?debug=1` or `` ` ``):** Spatial Hash Grid occupancy heat, Curl Noise + Rankine Vortex velocity arrows, ripple interference/relay radii, MST edge weights, `Step(dt)` $\mu\text{s}$, WS KB/s, snapshot jitter, and ICE transport type.

---

## 7. Environment Variables & \$0 Deployment

| Variable | Service | Purpose |
| :--- | :--- | :--- |
| `PORT` | Render (auto) | HTTP/WS bind port (default `8080`) |
| `DATABASE_URL` | Render / Local | Neon Postgres connection string (`sslmode=require`) |
| `GOOGLE_CLIENT_ID` | Render / Local | Google OAuth 2.0 Web Client ID |
| `GOOGLE_CLIENT_SECRET` | Render / Local | Google OAuth 2.0 Client Secret |
| `PUBLIC_BASE_URL` | Render / Local | Backend origin for OAuth redirect URI |
| `FRONTEND_ORIGIN` | Render / Local | Cloudflare Pages URL (`http://localhost:5173` locally) |
| `JWT_SECRET` | Render / Local | 32+ byte random hex secret for HMAC-SHA256 |
| `METERED_API_KEY` | Render / Local | Metered Open Relay API key for `/api/ice-servers` |
| `VITE_API_ORIGIN` | Cloudflare Pages | Render backend URL (`http://localhost:8080` locally) |

---

## 8. Deferred to v1.5 (Post-Launch Roadmap)
- **Light-Ribbon Enclosures:** 3–4 player closed polygon fishing net (Shoelace area + winding-number capture + client Verlet catenary ribbons).
- **Phase Weather & Celestial Migration:** Domain-warped curl comet-fish migrations and Poisson-process monsoon rain ripples.
- **Euclidean Echo Buoys:** Interactive Bjorklund-algorithm polyrhythmic water buoys.
- **v2 Cosmetics Shop:** Payment webhook inserting `source = 'iap_v2'` rows into `cosmetic_inventory`.