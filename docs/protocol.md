# Tideweave Multiplexed WebSocket Protocol

Endpoint: `GET /ws?ticket=<15s_one_time_token>&room=<6char_code|quick>`

All binary integers are **Little-Endian**. Pooled frame buffers have capacity 1024 bytes
(`proto.GetBuf()` / `proto.PutBuf()`); max snapshot size is 811 bytes.

## Quantization

All quantization clamps its input to the stated range, then rounds half away from zero.

| Field | Range | Wire type | Encode | Decode |
| :--- | :--- | :--- | :--- | :--- |
| `X` | `[0, 2400]` | `uint16` | `round(clamp(x/2400, 0, 1) * 65535)` | `q / 65535 * 2400` |
| `Y` | `[0, 1600]` | `uint16` | `round(clamp(y/1600, 0, 1) * 65535)` | `q / 65535 * 1600` |
| `Vx, Vy` | `[-250, 250]` | `int8` | `round(clamp(v/250, -1, 1) * 127)` | `q / 127 * 250` |
| `Heading` | `[0, 2π)` | `uint8` | `round(((angle mod 2π) + 2π) mod 2π / 2π * 255)` | `q / 255 * 2π` |
| `Radius` | `[0, 600]` | `uint16` | `round(clamp(r/600, 0, 1) * 65535)` | `q / 65535 * 600` |

Round-trip error bounds: position `< 0.05` u, velocity `< 2.1` u/s.

## Binary Frames

### `0x01` `INPUT` (Client → Server, 6 bytes)

| Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `opcode` | `0x01` |
| 1..2 | `uint16` | `targetX` | Quantized target X |
| 3..4 | `uint16` | `targetY` | Quantized target Y |
| 5 | `uint8` | `flags` | Bit 0: `gliding`, Bit 1: `pulse`, Bit 2: `speaking` |

### `0x02` `SNAPSHOT` (Server → Client, `15 + 10P + 8R + 7V + 6B` bytes, max 811)

Header (10 bytes):

| Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `opcode` | `0x02` |
| 1..4 | `uint32` | `tick` | `round(worldTime * 20)` |
| 5 | `uint8` | `phase` | `0..4` (Dusk..Dawn) |
| 6 | `uint8` | `playerCount` | `P` (`0..4`, active players only) |
| 7 | `uint8` | `rippleCount` | `R` (`0..16`, active ripples only) |
| 8 | `uint8` | `vortexCount` | `V` (`0..4`, active vortices only) |
| 9 | `uint8` | `boidCount` | `B` (`0..100`, normally `100`) |

`players[]` starts at offset **10**, `P × 10` bytes (packed in ascending slot order):

| Rel. Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `slotID` | Player slot `0..3` |
| 1..2 | `uint16` | `x` | Quantized world X |
| 3..4 | `uint16` | `y` | Quantized world Y |
| 5 | `int8` | `vx` | Quantized velocity X |
| 6 | `int8` | `vy` | Quantized velocity Y |
| 7 | `uint8` | `heading` | Quantized `atan2(vy, vx)` (`0` when velocity is zero) |
| 8 | `uint8` | `flags` | Bit 0: `gliding` (`Player.Gliding`); Bit 1: `speaking` (`Player.Speaking`); Bit 2: `drifting` (`Player.Drifting`) |
| 9 | `uint8` | `cosmeticID` | Equipped cosmetic id (`Player.CosmeticID`) |

`shrines[5]` starts at offset **`10 + 10P`**, `5` bytes:

| Rel. Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0..4 | `uint8[5]` | `progress` | `255` = bloomed/lit; otherwise `round(clamp(progress/100, 0, 1) * 254)` |

`ripples[]` starts at offset **`15 + 10P`**, `R × 8` bytes:

| Rel. Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0..1 | `uint16` | `x` | Quantized world X |
| 2..3 | `uint16` | `y` | Quantized world Y |
| 4..5 | `uint16` | `radius` | Quantized radius |
| 6 | `uint8` | `meta` | Bits 0–1: owner slot; Bit 2: `resonant`; Bits 3–6: `chainCount` (`0..8`); Bit 7: `0` |
| 7 | `uint8` | `amp` | `round(clamp(exp(-sim.RippleDecay * max(0, worldTime - birthTime)), 0, 1) * 255)`, `sim.RippleDecay = 0.9` |

`vortices[]` starts at offset **`15 + 10P + 8R`**, `V × 7` bytes:

| Rel. Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0..1 | `uint16` | `x` | Quantized world X |
| 2..3 | `uint16` | `y` | Quantized world Y |
| 4..5 | `uint16` | `radius` | Quantized radius |
| 6 | `int8` | `spinStrength` | Sign = handedness (`gamma < 0` negative); magnitude `round(clamp(abs(gamma)/sim.VortexCirculation, 0, 1) * 127)`, `sim.VortexCirculation = 42000` |

`boids[]` starts at offset **`15 + 10P + 8R + 7V`**, `B × 6` bytes:

| Rel. Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0..1 | `uint16` | `x` | Quantized world X |
| 2..3 | `uint16` | `y` | Quantized world Y |
| 4 | `int8` | `vx` | Quantized velocity X |
| 5 | `int8` | `vy` | Quantized velocity Y |

Species is derived from boid index (`0..99`): `0..64` Lantern Koi, `65..82` Glass Minnow,
`83..94` Elder Moon-Koi, `95..99` Prism Spirit (0 extra bytes).

Golden snapshot fixture for client parity tests: `server/internal/proto/testdata/golden_snapshot.hex`
(lowercase hex of `proto.GoldenSnapshot()`).

### `0x03` `EVENT` (Server → Client, 7 bytes)

| Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `opcode` | `0x03` |
| 1 | `uint8` | `eventType` | `1=SHRINE_BLOOM`, `2=RESONANCE_HIT`, `3=PHASE_SHIFT`, `4=RIPPLE_SPAWN`, `5=RELAY_CHAIN`, `6=VORTEX_SPAWN` |
| 2..3 | `uint16` | `x` | Quantized world X |
| 4..5 | `uint16` | `y` | Quantized world Y |
| 6 | `uint8` | `param` | Note index `0..7`, relay `chainCount`, or phase `0..4` |

### `0x04` `DEBUG_METRICS` (Server → Client, 9 bytes @ 2 Hz opt-in)

| Offset | Type | Field | Description |
| :--- | :--- | :--- | :--- |
| 0 | `uint8` | `opcode` | `0x04` |
| 1..4 | `uint32` | `stepMicros` | Last `sim.World.Step` duration |
| 5..6 | `uint16` | `goroutines` | Runtime goroutine count |
| 7..8 | `uint16` | `heapAllocKB` | Heap allocation in KB |

## Text Frames (JSON)

- `room_state` (Server → Client on join): `{ "op": "room_state", "roomCode": "A7K9M2", "selfSlot": 0, "selfUserId": "...", "shrines": [{"x":...,"y":...}], "constellation": {"stars":[...],"edges":[[0,1]]}, "peers": [...] }`
- `constellation_update` (Server → Client on star spawn): `{ "op": "constellation_update", "stars": [{"x":...,"y":...,"kind":0|1}], "edges": [[u,v], ...] }`
- `peer_join` / `peer_leave` (Server → Client): peer metadata updates.
- `sdp` / `ice` (Bidirectional relayed by `to` userId): `{ "op": "sdp"|"ice", "from": "<uid>", "to": "<uid>", "payload": ... }`.
- `debug_toggle` (Client → Server): `{ "op": "debug_toggle", "enabled": true }`.
