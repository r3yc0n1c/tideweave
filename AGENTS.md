# AGENTS.md — Tideweave

Read `SPEC.md` and `BACKLOG.md` only when starting a new slice or clarifying a contract. Keep every turn tight, deterministic, and token-lean.

## 1. Project Snapshot
- **Game:** Tideweave v1 — 1–4p co-op twilight lake (`2400×1600`), 20 Hz Go server + Canvas 2D client + P2P WebRTC voice.
- **Backend (`/server`):** Go 1.22+ stdlib `net/http`, `coder/websocket`, `pgx/v5`, pure deterministic `internal/sim` (**0 B/op, 0 allocs/op**).
- **Frontend (`/client`):** Vite + TypeScript + raw HTML5 Canvas 2D + Tailwind v4 + Web Audio + WebRTC Perfect Negotiation.
- **Local Dev:** `make dev` (Go `:8080` + Vite `:5173`, no local Docker).
- **Verify Commands:**
  - Go tests: `go test -race ./internal/<pkg>`
  - Go alloc bench: `go test -bench=BenchmarkWorldStep -benchmem ./internal/sim`
  - Client check: `pnpm --dir client typecheck && pnpm --dir client test`

## 2. Lean Token Strategy (MANDATORY)
1. **Graph First, Read Last:** Never run broad `grep` or read whole files to explore. Query **`codegraph`** first to locate exact symbols, callers, and file paths, then read only the specific line range needed.
2. **Docs via `ctx7` Only:** Never guess APIs or paste long docs. When you need exact signatures for `coder/websocket`, `pgx/v5`, Vite, Vitest, Tailwind v4, or WebRTC/Web Audio APIs, call **`ctx7`** with a narrow topic query (e.g., `coder/websocket Accept Read Write`).
3. **Surgical Edits:** Apply minimal diffs. Do not reformat untouched code, add boilerplate comments, or rewrite whole files when a 10-line patch works.
4. **Scoped Verification:** Run only the targeted package/test for the active ticket (`go test -race ./internal/sim`), not the full repo suite, until final pre-merge check.
5. **Quiet Output:** Pipe verbose command output through `tail -n 30` or filter flags. Report results concisely (file paths + pass/fail + benchmark numbers); skip long recaps.
6. **Fresh Context per Ticket:** Work one `TW-XXX` ticket per session/branch (`feat/TW-XXX-slug`). Do not carry stale logs across tickets.

## 3. Tool Routing Rules
| Need | Tool | Rule |
| :--- | :--- | :--- |
| Find symbol, callers, callees, impact | `codegraph` | Always call before opening files. |
| Read source code | File read (line range) | Read only target functions/structs, not entire files. |
| External library / SDK docs | `ctx7` | Resolve library ID once, query specific symbol/topic. |
| Run tests / benchmarks | Shell | Scoped to touched package only. |

## 4. Architecture & Hard Invariants
- **`server/internal/sim`:** Zero I/O, zero mutexes, zero heap allocations in `World.Step(dt)` (`0 B/op, 0 allocs/op`), bit-for-bit deterministic for `(seed, inputs)`. Fixed backing arrays only.
- **`server/internal/proto`:** Little-endian binary frames (`0x01`–`0x04`) using `sync.Pool` buffers. Any wire change must update `docs/protocol.md`, Go codec, and `client/src/net/protocol.ts` together.
- **`server/internal/room`:** One 20 Hz goroutine per room owns `sim.World`. Never call Neon/Postgres inside the tick loop. Drop stale outbound snapshots for slow clients.
- **`server/internal/auth`:** Stateless HMAC-SHA256 Bearer JWT + single-use 15s `/api/ws-ticket` (no cross-site cookies; must work on iOS Safari).
- **`server/internal/rtc`:** Never expose `METERED_API_KEY` to client; proxy via `/api/ice-servers` with 10 min cache.
- **`client/src/voice`:** Perfect Negotiation (`polite = localUserId < remoteUserId`), mic muted by default, lazy `getUserMedia` on first unmute.
- **UI/Assets:** Strictly 3 corner HUD widgets; load CC0 WebP sprites via `/client/public/assets/manifest.json` with procedural Canvas fallback.

## 5. Ticket Execution Loop (TDD)
1. Locate scope via `codegraph` and check exact contract in `SPEC.md` / `BACKLOG.md` (only relevant section).
2. Write failing unit/benchmark test first.
3. Implement minimal code to pass.
4. Run ticket's **Verify** command (confirm `-race` clean and `0 allocs/op` where required).
5. Stop and summarize: files changed, tests/benchmarks passed, next ticket ID.
