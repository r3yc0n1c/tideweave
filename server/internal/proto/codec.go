package proto

import (
	"errors"
	"math"
	"sync"
	"unsafe"

	"github.com/r3yc0n1c/tideweave/server/internal/sim"
)

const (
	OpInput        uint8 = 0x01
	OpSnapshot     uint8 = 0x02
	OpEvent        uint8 = 0x03
	OpDebugMetrics uint8 = 0x04

	InputSize          = 6
	SnapshotHeaderSize = 10
	PlayerSize         = 10
	ShrineSize         = 1
	RippleSize         = 8
	VortexSize         = 7
	BoidSize           = 6
	EventSize          = 7
	DebugMetricsSize   = 9

	MaxSnapshotSize = SnapshotHeaderSize + sim.MaxPlayers*PlayerSize + sim.ShrineCount*ShrineSize +
		sim.MaxRipples*RippleSize + sim.MaxVortices*VortexSize + sim.BoidCount*BoidSize

	InputFlagGliding  uint8 = 1 << 0
	InputFlagPulse    uint8 = 1 << 1
	InputFlagSpeaking uint8 = 1 << 2

	PlayerFlagGliding  uint8 = 1 << 0
	PlayerFlagSpeaking uint8 = 1 << 1
	PlayerFlagDrifting uint8 = 1 << 2
)

var (
	ErrInvalidLength = errors.New("proto: invalid frame length")
	ErrInvalidOpcode = errors.New("proto: invalid opcode")
	ErrInvalidCount  = errors.New("proto: invalid snapshot count")
)

const maxRadius = 600.0

var bufPool = sync.Pool{New: func() any { return new([1024]byte) }}

// GetBuf returns a zero-length buffer with capacity 1024 from the pool.
func GetBuf() []byte { return bufPool.Get().(*[1024]byte)[:0] }

// PutBuf returns a buffer obtained from GetBuf to the pool.
func PutBuf(b []byte) {
	if cap(b) != 1024 {
		return
	}
	bufPool.Put((*[1024]byte)(unsafe.Pointer(unsafe.SliceData(b))))
}

func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func QuantX(x float32) uint16 {
	return uint16(math.Round(float64(clamp(x/sim.WorldWidth, 0, 1)) * 65535))
}

func DequantX(q uint16) float32 {
	return float32(q) / 65535 * sim.WorldWidth
}

func QuantY(y float32) uint16 {
	return uint16(math.Round(float64(clamp(y/sim.WorldHeight, 0, 1)) * 65535))
}

func DequantY(q uint16) float32 {
	return float32(q) / 65535 * sim.WorldHeight
}

func QuantVel(v float32) int8 {
	return int8(math.Round(float64(clamp(v/sim.MaxSpeed, -1, 1)) * 127))
}

func DequantVel(q int8) float32 {
	return float32(q) / 127 * sim.MaxSpeed
}

func QuantHeading(angle float32) uint8 {
	const tau = 2 * math.Pi
	a := math.Mod(float64(angle), tau)
	if a < 0 {
		a += tau
	}
	q := int(math.Round(a / tau * 255))
	if q < 0 {
		q = 0
	} else if q > 255 {
		q = 255
	}
	return uint8(q)
}

func DequantHeading(q uint8) float32 {
	return float32(q) / 255 * 2 * math.Pi
}

func QuantRadius(r float32) uint16 {
	return uint16(math.Round(float64(clamp(r/maxRadius, 0, 1)) * 65535))
}

func DequantRadius(q uint16) float32 {
	return float32(q) / 65535 * maxRadius
}

func appendU16(dst []byte, v uint16) []byte {
	return append(dst, byte(v), byte(v>>8))
}

func appendU32(dst []byte, v uint32) []byte {
	return append(dst, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
}

func readU16(b []byte, o int) uint16 {
	return uint16(b[o]) | uint16(b[o+1])<<8
}

func readU32(b []byte, o int) uint32 {
	return uint32(b[o]) | uint32(b[o+1])<<8 | uint32(b[o+2])<<16 | uint32(b[o+3])<<24
}

type Input struct {
	TargetX, TargetY float32
	Flags            uint8
}

func EncodeInput(dst []byte, in Input) []byte {
	x := QuantX(in.TargetX)
	y := QuantY(in.TargetY)
	return append(dst, OpInput, byte(x), byte(x>>8), byte(y), byte(y>>8), in.Flags)
}

func DecodeInput(b []byte) (Input, error) {
	if len(b) != InputSize {
		return Input{}, ErrInvalidLength
	}
	if b[0] != OpInput {
		return Input{}, ErrInvalidOpcode
	}
	return Input{
		TargetX: DequantX(readU16(b, 1)),
		TargetY: DequantY(readU16(b, 3)),
		Flags:   b[5],
	}, nil
}

type Event struct {
	Type  uint8
	X, Y  float32
	Param uint8
}

func EncodeEvent(dst []byte, ev Event) []byte {
	x := QuantX(ev.X)
	y := QuantY(ev.Y)
	dst = append(dst, OpEvent, ev.Type)
	dst = appendU16(dst, x)
	dst = appendU16(dst, y)
	return append(dst, ev.Param)
}

func DecodeEvent(b []byte) (Event, error) {
	if len(b) != EventSize {
		return Event{}, ErrInvalidLength
	}
	if b[0] != OpEvent {
		return Event{}, ErrInvalidOpcode
	}
	return Event{
		Type:  b[1],
		X:     DequantX(readU16(b, 2)),
		Y:     DequantY(readU16(b, 4)),
		Param: b[6],
	}, nil
}

type DebugMetrics struct {
	StepMicros  uint32
	Goroutines  uint16
	HeapAllocKB uint16
}

func EncodeDebugMetrics(dst []byte, m DebugMetrics) []byte {
	dst = append(dst, OpDebugMetrics)
	dst = appendU32(dst, m.StepMicros)
	dst = appendU16(dst, m.Goroutines)
	return appendU16(dst, m.HeapAllocKB)
}

func DecodeDebugMetrics(b []byte) (DebugMetrics, error) {
	if len(b) != DebugMetricsSize {
		return DebugMetrics{}, ErrInvalidLength
	}
	if b[0] != OpDebugMetrics {
		return DebugMetrics{}, ErrInvalidOpcode
	}
	return DebugMetrics{
		StepMicros:  readU32(b, 1),
		Goroutines:  readU16(b, 5),
		HeapAllocKB: readU16(b, 7),
	}, nil
}

type PlayerState struct {
	SlotID     uint8
	X, Y       float32
	Vx, Vy     float32
	Heading    float32
	Flags      uint8
	CosmeticID uint8
}

type RippleState struct {
	X, Y       float32
	Radius     float32
	Slot       uint8
	Resonant   bool
	ChainCount uint8
	Amp        uint8
}

type VortexState struct {
	X, Y         float32
	Radius       float32
	SpinStrength int8
}

type BoidState struct {
	X, Y   float32
	Vx, Vy float32
}

type Snapshot struct {
	Tick        uint32
	Phase       uint8
	PlayerCount int
	Players     [sim.MaxPlayers]PlayerState
	Shrines     [sim.ShrineCount]uint8
	RippleCount int
	Ripples     [sim.MaxRipples]RippleState
	VortexCount int
	Vortices    [sim.MaxVortices]VortexState
	BoidCount   int
	Boids       [sim.BoidCount]BoidState
}

func EncodeSnapshot(dst []byte, w *sim.World) []byte {
	players, ripples, vortices := 0, 0, 0
	for i := 0; i < sim.MaxPlayers; i++ {
		if w.Players[i].Active {
			players++
		}
	}
	for i := 0; i < sim.MaxRipples; i++ {
		if w.Ripples[i].Active {
			ripples++
		}
	}
	for i := 0; i < sim.MaxVortices; i++ {
		if w.Vortices[i].Active {
			vortices++
		}
	}

	dst = append(dst, OpSnapshot)
	dst = appendU32(dst, uint32(math.Round(float64(w.Time)*sim.TickRate)))
	dst = append(dst, w.Phase, uint8(players), uint8(ripples), uint8(vortices), uint8(sim.BoidCount))

	for i := 0; i < sim.MaxPlayers; i++ {
		pl := &w.Players[i]
		if !pl.Active {
			continue
		}
		heading := float32(0)
		if pl.Vel.X != 0 || pl.Vel.Y != 0 {
			heading = float32(math.Atan2(float64(pl.Vel.Y), float64(pl.Vel.X)))
		}
		dst = append(dst, uint8(i))
		dst = appendU16(dst, QuantX(pl.Pos.X))
		dst = appendU16(dst, QuantY(pl.Pos.Y))
		var flags uint8
		if pl.Gliding {
			flags |= PlayerFlagGliding
		}
		if pl.Speaking {
			flags |= PlayerFlagSpeaking
		}
		if pl.Drifting {
			flags |= PlayerFlagDrifting
		}
		dst = append(dst, byte(QuantVel(pl.Vel.X)), byte(QuantVel(pl.Vel.Y)), QuantHeading(heading), flags, pl.CosmeticID)
	}

	for i := 0; i < sim.ShrineCount; i++ {
		s := &w.Shrines[i]
		if s.Lit {
			dst = append(dst, 255)
			continue
		}
		progress := clamp(s.Progress/sim.ShrineMaxProgress, 0, 1)
		dst = append(dst, byte(math.Round(float64(progress)*254)))
	}

	for i := 0; i < sim.MaxRipples; i++ {
		rip := &w.Ripples[i]
		if !rip.Active {
			continue
		}
		age := w.Time - rip.BirthTime
		if age < 0 {
			age = 0
		}
		amp := clamp(float32(math.Exp(-sim.RippleDecay*float64(age))), 0, 1)
		meta := (rip.OwnerSlot & 0x03) | ((rip.ChainCount & 0x0F) << 3)
		if rip.Resonant {
			meta |= 1 << 2
		}
		dst = appendU16(dst, QuantX(rip.Pos.X))
		dst = appendU16(dst, QuantY(rip.Pos.Y))
		dst = appendU16(dst, QuantRadius(rip.Radius))
		dst = append(dst, meta, byte(math.Round(float64(amp)*255)))
	}

	for i := 0; i < sim.MaxVortices; i++ {
		vor := &w.Vortices[i]
		if !vor.Active {
			continue
		}
		mag := clamp(float32(math.Abs(float64(vor.Gamma))/sim.VortexCirculation), 0, 1)
		spin := int8(math.Round(float64(mag) * 127))
		if vor.Gamma < 0 {
			spin = -spin
		}
		dst = appendU16(dst, QuantX(vor.Pos.X))
		dst = appendU16(dst, QuantY(vor.Pos.Y))
		dst = appendU16(dst, QuantRadius(vor.Radius))
		dst = append(dst, byte(spin))
	}

	for i := 0; i < sim.BoidCount; i++ {
		b := &w.Boids[i]
		dst = appendU16(dst, QuantX(b.Pos.X))
		dst = appendU16(dst, QuantY(b.Pos.Y))
		dst = append(dst, byte(QuantVel(b.Vel.X)), byte(QuantVel(b.Vel.Y)))
	}
	return dst
}

func DecodeSnapshot(b []byte) (Snapshot, error) {
	var snap Snapshot
	if len(b) < SnapshotHeaderSize {
		return snap, ErrInvalidLength
	}
	if b[0] != OpSnapshot {
		return snap, ErrInvalidOpcode
	}
	p, r, v, bc := int(b[6]), int(b[7]), int(b[8]), int(b[9])
	if p > sim.MaxPlayers || r > sim.MaxRipples || v > sim.MaxVortices || bc > sim.BoidCount {
		return snap, ErrInvalidCount
	}
	want := SnapshotHeaderSize + p*PlayerSize + sim.ShrineCount*ShrineSize +
		r*RippleSize + v*VortexSize + bc*BoidSize
	if len(b) != want {
		return snap, ErrInvalidLength
	}

	snap.Tick = readU32(b, 1)
	snap.Phase = b[5]
	snap.PlayerCount = p
	snap.RippleCount = r
	snap.VortexCount = v
	snap.BoidCount = bc

	o := SnapshotHeaderSize
	for i := 0; i < p; i++ {
		snap.Players[i] = PlayerState{
			SlotID:     b[o],
			X:          DequantX(readU16(b, o+1)),
			Y:          DequantY(readU16(b, o+3)),
			Vx:         DequantVel(int8(b[o+5])),
			Vy:         DequantVel(int8(b[o+6])),
			Heading:    DequantHeading(b[o+7]),
			Flags:      b[o+8],
			CosmeticID: b[o+9],
		}
		o += PlayerSize
	}
	copy(snap.Shrines[:], b[o:o+sim.ShrineCount])
	o += sim.ShrineCount * ShrineSize

	for i := 0; i < r; i++ {
		meta := b[o+6]
		snap.Ripples[i] = RippleState{
			X:          DequantX(readU16(b, o)),
			Y:          DequantY(readU16(b, o+2)),
			Radius:     DequantRadius(readU16(b, o+4)),
			Slot:       meta & 0x03,
			Resonant:   meta&(1<<2) != 0,
			ChainCount: (meta >> 3) & 0x0F,
			Amp:        b[o+7],
		}
		o += RippleSize
	}
	for i := 0; i < v; i++ {
		snap.Vortices[i] = VortexState{
			X:            DequantX(readU16(b, o)),
			Y:            DequantY(readU16(b, o+2)),
			Radius:       DequantRadius(readU16(b, o+4)),
			SpinStrength: int8(b[o+6]),
		}
		o += VortexSize
	}
	for i := 0; i < bc; i++ {
		snap.Boids[i] = BoidState{
			X:  DequantX(readU16(b, o)),
			Y:  DequantY(readU16(b, o+2)),
			Vx: DequantVel(int8(b[o+4])),
			Vy: DequantVel(int8(b[o+5])),
		}
		o += BoidSize
	}
	return snap, nil
}

// GoldenSnapshot returns the canonical snapshot fixture for client parity tests.
func GoldenSnapshot() []byte {
	w := sim.NewWorld(0x7E1D)
	w.Time = 1.25
	w.Phase = 2
	w.Players[0] = sim.Player{
		Pos: sim.Vec2{X: 100.25, Y: 200.5}, Vel: sim.Vec2{X: 25.5, Y: -40.25},
		Target: sim.Vec2{X: 500, Y: 600}, Active: true, Gliding: true, CosmeticID: 3,
	}
	w.Players[2] = sim.Player{
		Pos: sim.Vec2{X: 2399.9, Y: 0.05}, Vel: sim.Vec2{X: -250, Y: 250},
		Active: true, Gliding: true, Speaking: true, Drifting: true, CosmeticID: 9,
	}
	w.Shrines[0].Progress = 50
	w.Shrines[1].Progress = 100
	w.Shrines[1].Lit = true
	w.Ripples[0] = sim.Ripple{
		Pos: sim.Vec2{X: 300, Y: 400}, OwnerSlot: 1, BirthTime: 1.0,
		Radius: 120.5, ChainCount: 3, Resonant: true, Active: true,
	}
	w.Ripples[5] = sim.Ripple{
		Pos: sim.Vec2{X: 1800, Y: 900}, OwnerSlot: 3, BirthTime: 0.25,
		Radius: 600, ChainCount: 8, Active: true,
	}
	w.Vortices[1] = sim.Vortex{
		Pos: sim.Vec2{X: 500.5, Y: 600.5}, Gamma: -sim.VortexCirculation, Radius: 320, Active: true,
	}
	return EncodeSnapshot(make([]byte, 0, MaxSnapshotSize), w)
}
