package room

import (
	"encoding/json"
	"math"
	"runtime"
	"runtime/metrics"
	"sync/atomic"
	"time"

	"github.com/r3yc0n1c/tideweave/server/internal/proto"
	"github.com/r3yc0n1c/tideweave/server/internal/sim"
)

const (
	inputBufferSize   = 64
	outboundBufferCap = 8
	debugMetricsTicks = sim.TickRate / 2
)

type Message struct {
	Binary bool
	Data   []byte
}

type Client struct {
	UserID   string
	Slot     int
	RoomCode string

	room  *Room
	out   chan Message
	debug atomic.Bool
	left  atomic.Bool
}

func (c *Client) Messages() <-chan Message { return c.out }

func (c *Client) SetDebug(enabled bool) { c.debug.Store(enabled) }

func (c *Client) sendInput(in proto.Input) {
	select {
	case c.room.inputCh <- inputMsg{slot: c.Slot, in: in}:
	default:
	}
}

func (c *Client) enqueue(m Message) {
	select {
	case c.out <- m:
		return
	default:
	}
	// Channel is full: discard the oldest queued snapshot and keep the newest frame.
	select {
	case old := <-c.out:
		if isSnapshot(old) {
			select {
			case c.out <- m:
			default:
			}
			return
		}
		select {
		case c.out <- old:
		default:
		}
	default:
	}
}

func isSnapshot(m Message) bool {
	return m.Binary && len(m.Data) > 0 && m.Data[0] == proto.OpSnapshot
}

type inputMsg struct {
	slot int
	in   proto.Input
}

type joinReq struct {
	userID string
	reply  chan joinResult
}

type joinResult struct {
	client *Client
	err    error
}

type Room struct {
	code        string
	seq         uint64
	hub         *Hub
	world       *sim.World
	idleTTL     time.Duration
	joinCh      chan joinReq
	leaveCh     chan *Client
	inputCh     chan inputMsg
	done        chan struct{}
	playerCount atomic.Int32
	closed      bool // protected by hub.mu
}

func newRoom(h *Hub, code string, seq uint64, idleTTL time.Duration) *Room {
	return &Room{
		code:    code,
		seq:     seq,
		hub:     h,
		world:   sim.NewWorld(int64(seq)),
		idleTTL: idleTTL,
		joinCh:  make(chan joinReq),
		leaveCh: make(chan *Client, sim.MaxPlayers),
		inputCh: make(chan inputMsg, inputBufferSize),
		done:    make(chan struct{}),
	}
}

func (r *Room) join(userID string) (*Client, error) {
	req := joinReq{userID: userID, reply: make(chan joinResult, 1)}
	select {
	case r.joinCh <- req:
	case <-r.done:
		return nil, ErrRoomNotFound
	}
	select {
	case res := <-req.reply:
		return res.client, res.err
	case <-r.done:
		return nil, ErrRoomNotFound
	}
}

func (r *Room) run() {
	defer close(r.done)
	ticker := time.NewTicker(time.Second / sim.TickRate)
	defer ticker.Stop()

	clients := make(map[int]*Client, sim.MaxPlayers)
	var pendingPulse [sim.MaxPlayers]bool
	var idleTimer *time.Timer
	var idleC <-chan time.Time
	var tick uint64

	for {
		select {
		case req := <-r.joinCh:
			if len(clients) >= sim.MaxPlayers {
				req.reply <- joinResult{err: ErrRoomFull}
				continue
			}
			slot := -1
			for i := 0; i < sim.MaxPlayers; i++ {
				if clients[i] == nil {
					slot = i
					break
				}
			}
			c := &Client{
				UserID:   req.userID,
				Slot:     slot,
				RoomCode: r.code,
				room:     r,
				out:      make(chan Message, outboundBufferCap),
			}
			clients[slot] = c
			r.playerCount.Store(int32(len(clients)))
			spawn := spawnPosition(slot)
			r.world.Players[slot] = sim.Player{Pos: spawn, Target: spawn, Active: true}
			if idleTimer != nil {
				if !idleTimer.Stop() {
					select {
					case <-idleTimer.C:
					default:
					}
				}
				idleTimer = nil
				idleC = nil
			}
			c.enqueue(roomStateMessage(r.world, c, clients))
			req.reply <- joinResult{client: c}

		case c := <-r.leaveCh:
			if clients[c.Slot] != c {
				continue
			}
			delete(clients, c.Slot)
			r.playerCount.Store(int32(len(clients)))
			r.world.Players[c.Slot] = sim.Player{}
			close(c.out)
			if len(clients) == 0 {
				if idleTimer == nil {
					idleTimer = time.NewTimer(r.idleTTL)
					idleC = idleTimer.C
				} else {
					idleTimer.Reset(r.idleTTL)
				}
			}

		case <-idleC:
			if len(clients) == 0 {
				r.hub.shutdownRoom(r)
				return
			}
			idleTimer = nil
			idleC = nil

		case msg := <-r.inputCh:
			c := clients[msg.slot]
			if c == nil {
				continue
			}
			pl := &r.world.Players[msg.slot]
			if !pl.Active {
				continue
			}
			pl.Target = sim.Vec2{X: msg.in.TargetX, Y: msg.in.TargetY}
			pl.Gliding = msg.in.Flags&proto.InputFlagGliding != 0
			pl.Speaking = msg.in.Flags&proto.InputFlagSpeaking != 0
			if msg.in.Flags&proto.InputFlagPulse != 0 {
				pendingPulse[msg.slot] = true
			}

		case <-ticker.C:
			tick++
			r.stepAndBroadcast(clients, &pendingPulse, tick)
		}
	}
}

func (r *Room) stepAndBroadcast(clients map[int]*Client, pendingPulse *[sim.MaxPlayers]bool, tick uint64) {
	w := r.world
	stepStart := time.Now()
	w.Step(sim.Dt)
	stepDuration := time.Since(stepStart)
	for slot := 0; slot < sim.MaxPlayers; slot++ {
		if pendingPulse[slot] {
			w.Pulse(slot)
			pendingPulse[slot] = false
		}
	}
	if len(clients) == 0 {
		w.ConstellationDirty = false
		return
	}

	buf := proto.GetBuf()
	buf = proto.EncodeSnapshot(buf, w)
	snapshot := append([]byte(nil), buf...)
	proto.PutBuf(buf)

	eventFrames := make([][]byte, 0, w.EventCount)
	for i := 0; i < w.EventCount; i++ {
		ev := w.Events[i]
		frame := proto.EncodeEvent(make([]byte, 0, proto.EventSize), proto.Event{
			Type:  ev.Type,
			X:     ev.Pos.X,
			Y:     ev.Pos.Y,
			Param: eventParam(ev),
		})
		eventFrames = append(eventFrames, frame)
	}

	var constellationData []byte
	if w.ConstellationDirty {
		constellationData, _ = json.Marshal(constellationMessage{
			Op:    "constellation_update",
			Stars: starsPayload(w),
			Edges: edgesPayload(w),
		})
		w.ConstellationDirty = false
	}

	var debugData []byte
	if tick%debugMetricsTicks == 0 {
		anyDebug := false
		for _, c := range clients {
			if c.debug.Load() {
				anyDebug = true
				break
			}
		}
		if anyDebug {
			var samples [1]metrics.Sample
			samples[0].Name = "/memory/classes/heap/objects:bytes"
			metrics.Read(samples[:])
			var heapKB uint64
			if samples[0].Value.Kind() == metrics.KindUint64 {
				heapKB = samples[0].Value.Uint64() / 1024
			}
			micros := stepDuration.Microseconds()
			if micros > math.MaxUint32 {
				micros = math.MaxUint32
			}
			if heapKB > math.MaxUint16 {
				heapKB = math.MaxUint16
			}
			goroutines := runtime.NumGoroutine()
			if goroutines > math.MaxUint16 {
				goroutines = math.MaxUint16
			}
			debugData = proto.EncodeDebugMetrics(make([]byte, 0, proto.DebugMetricsSize), proto.DebugMetrics{
				StepMicros:  uint32(micros),
				Goroutines:  uint16(goroutines),
				HeapAllocKB: uint16(heapKB),
			})
		}
	}

	for slot := 0; slot < sim.MaxPlayers; slot++ {
		c := clients[slot]
		if c == nil {
			continue
		}
		c.enqueue(Message{Binary: true, Data: snapshot})
		for _, frame := range eventFrames {
			c.enqueue(Message{Binary: true, Data: frame})
		}
		if constellationData != nil {
			c.enqueue(Message{Binary: false, Data: constellationData})
		}
		if debugData != nil && c.debug.Load() {
			c.enqueue(Message{Binary: true, Data: debugData})
		}
	}
}

func spawnPosition(slot int) sim.Vec2 {
	return sim.Vec2{
		X: sim.WorldWidth/2 + float32(slot-1)*320,
		Y: sim.WorldHeight / 2,
	}
}

func eventParam(ev sim.Event) uint8 {
	switch ev.Type {
	case sim.EventShrineBloom:
		return ev.Slot
	case sim.EventResonanceHit:
		return 0
	case sim.EventPhaseShift, sim.EventRippleSpawn, sim.EventRelayChain:
		return clampU8(ev.Param)
	case sim.EventVortexSpawn:
		return ev.Slot
	default:
		return clampU8(ev.Param)
	}
}

func clampU8(v float32) uint8 {
	r := math.Round(float64(v))
	if r < 0 {
		return 0
	}
	if r > math.MaxUint8 {
		return math.MaxUint8
	}
	return uint8(r)
}

type shrineJSON struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

type starJSON struct {
	X    float32 `json:"x"`
	Y    float32 `json:"y"`
	Kind uint8   `json:"kind"`
}

type constellationJSON struct {
	Stars []starJSON `json:"stars"`
	Edges [][2]int   `json:"edges"`
}

type peerJSON struct {
	Slot   int    `json:"slot"`
	UserID string `json:"userId"`
}

type roomStatePayload struct {
	Op            string            `json:"op"`
	RoomCode      string            `json:"roomCode"`
	SelfSlot      int               `json:"selfSlot"`
	SelfUserID    string            `json:"selfUserId"`
	Shrines       []shrineJSON      `json:"shrines"`
	Constellation constellationJSON `json:"constellation"`
	Peers         []peerJSON        `json:"peers"`
}

type constellationMessage struct {
	Op    string     `json:"op"`
	Stars []starJSON `json:"stars"`
	Edges [][2]int   `json:"edges"`
}

func roomStateMessage(w *sim.World, self *Client, clients map[int]*Client) Message {
	shrines := make([]shrineJSON, sim.ShrineCount)
	for i, s := range w.Shrines {
		shrines[i] = shrineJSON{X: s.Pos.X, Y: s.Pos.Y}
	}
	peers := make([]peerJSON, 0, len(clients))
	for slot := 0; slot < sim.MaxPlayers; slot++ {
		if c := clients[slot]; c != nil {
			peers = append(peers, peerJSON{Slot: c.Slot, UserID: c.UserID})
		}
	}
	payload, _ := json.Marshal(roomStatePayload{
		Op:         "room_state",
		RoomCode:   self.RoomCode,
		SelfSlot:   self.Slot,
		SelfUserID: self.UserID,
		Shrines:    shrines,
		Constellation: constellationJSON{
			Stars: starsPayload(w),
			Edges: edgesPayload(w),
		},
		Peers: peers,
	})
	return Message{Binary: false, Data: payload}
}

func starsPayload(w *sim.World) []starJSON {
	stars := make([]starJSON, w.StarCount)
	for i := 0; i < w.StarCount; i++ {
		s := w.Stars[i]
		stars[i] = starJSON{X: s.Pos.X, Y: s.Pos.Y, Kind: s.Kind}
	}
	return stars
}

func edgesPayload(w *sim.World) [][2]int {
	edges := make([][2]int, w.EdgeCount)
	for i := 0; i < w.EdgeCount; i++ {
		e := w.Edges[i]
		edges[i] = [2]int{int(e.A), int(e.B)}
	}
	return edges
}
