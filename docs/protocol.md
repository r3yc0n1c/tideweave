# Tideweave Multiplexed WebSocket Protocol

Endpoint: `GET /ws?ticket=<15s_one_time_token>&room=<6char_code|quick>`

## Binary Frames (Little-Endian)
- `0x01 INPUT` (C → S, 6B): `opcode(u8), targetX(u16), targetY(u16), flags(u8: b0 glide, b1 pulse, b2 speak)`
- `0x02 SNAPSHOT` (S → C, ~710B @ 20 Hz): `opcode(u8), tick(u32), phase(u8), P(u8), R(u8), V(u8), B(u8), players[P×10B], shrines[5B], ripples[R×8B], vortices[V×7B], boids[B×6B]`
- `0x03 EVENT` (S → C, 7B): `opcode(u8), eventType(u8: 1..6), x(u16), y(u16), param(u8)`
- `0x04 DEBUG_METRICS` (S → C, 9B @ 2 Hz opt-in): `opcode(u8), stepMicros(u32), goroutines(u16), heapAllocKB(u16)`

## Text Frames (JSON)
- `room_state`, `constellation_update`, `peer_join`, `peer_leave`, `sdp`, `ice`, `debug_toggle`
