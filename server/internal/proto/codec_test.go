package proto

import (
	"encoding/hex"
	"errors"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/r3yc0n1c/tideweave/server/internal/sim"
)

func absF32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestQuantizationRoundTrip(t *testing.T) {
	for i := 0; i <= 2400; i += 7 {
		x := float32(i)
		got := DequantX(QuantX(x))
		if d := absF32(got - x); d >= 0.05 {
			t.Fatalf("X %v -> %v error %v >= 0.05", x, got, d)
		}
	}
	for i := 0; i <= 1600; i += 7 {
		y := float32(i)
		got := DequantY(QuantY(y))
		if d := absF32(got - y); d >= 0.05 {
			t.Fatalf("Y %v -> %v error %v >= 0.05", y, got, d)
		}
	}
	for v := float32(-250); v <= 250; v += 0.73 {
		got := DequantVel(QuantVel(v))
		if d := absF32(got - v); d >= 2.1 {
			t.Fatalf("Vel %v -> %v error %v >= 2.1", v, got, d)
		}
	}
	for r := float32(0); r <= 600; r += 0.97 {
		got := DequantRadius(QuantRadius(r))
		if d := absF32(got - r); d >= 0.01 {
			t.Fatalf("Radius %v -> %v error %v >= 0.01", r, got, d)
		}
	}
	for a := -2 * math.Pi; a <= 4*math.Pi; a += 0.031 {
		got := DequantHeading(QuantHeading(float32(a)))
		want := math.Mod(float64(a)+4*math.Pi, 2*math.Pi)
		d := math.Abs(float64(got) - want)
		if d > math.Pi {
			d = 2*math.Pi - d
		}
		if d > 0.03 {
			t.Fatalf("Heading %v -> %v angular error %v", a, got, d)
		}
	}
}

func TestQuantizationClampsAndBounds(t *testing.T) {
	if QuantX(-10) != 0 || QuantX(3000) != 65535 {
		t.Fatalf("X clamp: %d %d", QuantX(-10), QuantX(3000))
	}
	if QuantY(-10) != 0 || QuantY(3000) != 65535 {
		t.Fatalf("Y clamp: %d %d", QuantY(-10), QuantY(3000))
	}
	if QuantVel(-999) != -127 || QuantVel(999) != 127 {
		t.Fatalf("Vel clamp: %d %d", QuantVel(-999), QuantVel(999))
	}
	if QuantRadius(-10) != 0 || QuantRadius(999) != 65535 {
		t.Fatalf("Radius clamp: %d %d", QuantRadius(-10), QuantRadius(999))
	}
	if QuantHeading(2*math.Pi) != QuantHeading(0) {
		t.Fatalf("Heading wrap: %d != %d", QuantHeading(2*math.Pi), QuantHeading(0))
	}
}

func TestInputRoundTrip(t *testing.T) {
	in := Input{TargetX: 1234.5, TargetY: 987.25, Flags: InputFlagGliding | InputFlagPulse}
	buf := EncodeInput(make([]byte, 0, InputSize), in)
	if len(buf) != InputSize || buf[0] != OpInput {
		t.Fatalf("encoded input len=%d opcode=%#x", len(buf), buf[0])
	}
	got, err := DecodeInput(buf)
	if err != nil {
		t.Fatalf("DecodeInput: %v", err)
	}
	if absF32(got.TargetX-in.TargetX) >= 0.05 || absF32(got.TargetY-in.TargetY) >= 0.05 {
		t.Fatalf("input target roundtrip: want %+v got %+v", in, got)
	}
	if got.Flags != in.Flags {
		t.Fatalf("flags: want %#x got %#x", in.Flags, got.Flags)
	}
}

func TestDecodeInputRejectsBadFrames(t *testing.T) {
	cases := [][]byte{
		nil,
		{OpInput},
		{OpInput, 0, 0, 0, 0},
		{OpInput, 0, 0, 0, 0, 0, 0},
		{OpSnapshot, 0, 0, 0, 0, 0},
	}
	for _, c := range cases {
		_, err := DecodeInput(c)
		if err == nil {
			t.Fatalf("DecodeInput(%x) returned nil error", c)
		}
		if len(c) == InputSize && c[0] != OpInput && !errors.Is(err, ErrInvalidOpcode) {
			t.Fatalf("DecodeInput(%x) wrong error %v", c, err)
		}
		if len(c) != InputSize && !errors.Is(err, ErrInvalidLength) {
			t.Fatalf("DecodeInput(%x) wrong error %v", c, err)
		}
	}
}

func TestEventRoundTrip(t *testing.T) {
	events := []Event{
		{Type: 1, X: 0, Y: 0, Param: 0},
		{Type: 2, X: 2399.75, Y: 1599.5, Param: 7},
		{Type: 6, X: 1200, Y: 800, Param: 255},
	}
	for _, ev := range events {
		buf := EncodeEvent(make([]byte, 0, EventSize), ev)
		if len(buf) != EventSize || buf[0] != OpEvent {
			t.Fatalf("encoded event len=%d opcode=%#x", len(buf), buf[0])
		}
		got, err := DecodeEvent(buf)
		if err != nil {
			t.Fatalf("DecodeEvent: %v", err)
		}
		if got.Type != ev.Type || got.Param != ev.Param {
			t.Fatalf("event scalars: want %+v got %+v", ev, got)
		}
		if absF32(got.X-ev.X) >= 0.05 || absF32(got.Y-ev.Y) >= 0.05 {
			t.Fatalf("event pos: want %+v got %+v", ev, got)
		}
	}
	for _, c := range [][]byte{nil, {OpEvent, 1, 0, 0, 0, 0}, {OpInput, 1, 0, 0, 0, 0, 0}} {
		if _, err := DecodeEvent(c); err == nil {
			t.Fatalf("DecodeEvent(%x) returned nil error", c)
		}
	}
}

func TestDebugMetricsRoundTrip(t *testing.T) {
	m := DebugMetrics{StepMicros: 123456, Goroutines: 42, HeapAllocKB: 8192}
	buf := EncodeDebugMetrics(make([]byte, 0, DebugMetricsSize), m)
	if len(buf) != DebugMetricsSize || buf[0] != OpDebugMetrics {
		t.Fatalf("encoded metrics len=%d opcode=%#x", len(buf), buf[0])
	}
	got, err := DecodeDebugMetrics(buf)
	if err != nil || got != m {
		t.Fatalf("metrics roundtrip: want %+v got %+v err=%v", m, got, err)
	}
	for _, c := range [][]byte{nil, {OpDebugMetrics, 0, 0, 0, 0, 0, 0, 0}, {OpInput, 0, 0, 0, 0, 0, 0, 0, 0}} {
		if _, err := DecodeDebugMetrics(c); err == nil {
			t.Fatalf("DecodeDebugMetrics(%x) returned nil error", c)
		}
	}
}

func testWorld() *sim.World {
	w := sim.NewWorld(1234)
	w.Time = 1.25
	w.Phase = 3
	w.Players[0] = sim.Player{
		Pos:    sim.Vec2{X: 100.25, Y: 200.5},
		Vel:    sim.Vec2{X: 25.5, Y: -40.25},
		Target: sim.Vec2{X: 500, Y: 600},
		Active: true,
	}
	w.Players[2] = sim.Player{
		Pos:        sim.Vec2{X: 2399.9, Y: 0.05},
		Vel:        sim.Vec2{X: -250, Y: 250},
		Active:     true,
		Gliding:    true,
		Speaking:   true,
		Drifting:   true,
		CosmeticID: 7,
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
	return w
}

func TestSnapshotRoundTrip(t *testing.T) {
	w := testWorld()
	buf := GetBuf()
	buf = EncodeSnapshot(buf, w)
	defer PutBuf(buf)

	if len(buf) != SnapshotHeaderSize+2*PlayerSize+sim.ShrineCount*ShrineSize+2*RippleSize+VortexSize+sim.BoidCount*BoidSize {
		t.Fatalf("snapshot length %d", len(buf))
	}
	if buf[0] != OpSnapshot || buf[6] != 2 || buf[7] != 2 || buf[8] != 1 || buf[9] != sim.BoidCount {
		t.Fatalf("header bytes: op=%#x P=%d R=%d V=%d B=%d", buf[0], buf[6], buf[7], buf[8], buf[9])
	}

	snap, err := DecodeSnapshot(buf)
	if err != nil {
		t.Fatalf("DecodeSnapshot: %v", err)
	}
	if snap.Tick != 25 || snap.Phase != 3 {
		t.Fatalf("tick/phase: got %d/%d", snap.Tick, snap.Phase)
	}
	if snap.PlayerCount != 2 {
		t.Fatalf("player count %d", snap.PlayerCount)
	}
	wantSlots := [2]uint8{0, 2}
	for i, slot := range wantSlots {
		pl := w.Players[slot]
		got := snap.Players[i]
		if got.SlotID != slot {
			t.Fatalf("player %d slot: want %d got %d", i, slot, got.SlotID)
		}
		if absF32(got.X-pl.Pos.X) >= 0.05 || absF32(got.Y-pl.Pos.Y) >= 0.05 {
			t.Fatalf("player %d pos: want %+v got (%v,%v)", i, pl.Pos, got.X, got.Y)
		}
		if absF32(got.Vx-pl.Vel.X) >= 2.1 || absF32(got.Vy-pl.Vel.Y) >= 2.1 {
			t.Fatalf("player %d vel: want %+v got (%v,%v)", i, pl.Vel, got.Vx, got.Vy)
		}
		wantFlags := uint8(0)
		if pl.Gliding {
			wantFlags |= PlayerFlagGliding
		}
		if pl.Speaking {
			wantFlags |= PlayerFlagSpeaking
		}
		if pl.Drifting {
			wantFlags |= PlayerFlagDrifting
		}
		if got.Flags != wantFlags || got.CosmeticID != pl.CosmeticID {
			t.Fatalf("player %d flags/cosmetic: want %#x/%d got %#x/%d", i, wantFlags, pl.CosmeticID, got.Flags, got.CosmeticID)
		}
		wantHeading := math.Atan2(float64(pl.Vel.Y), float64(pl.Vel.X))
		if wantHeading < 0 {
			wantHeading += 2 * math.Pi
		}
		if d := math.Abs(float64(got.Heading) - wantHeading); d > 0.03 {
			t.Fatalf("player %d heading: want %v got %v", i, wantHeading, got.Heading)
		}
	}
	if snap.Players[1].Flags != PlayerFlagGliding|PlayerFlagSpeaking|PlayerFlagDrifting || snap.Players[1].CosmeticID != 7 {
		t.Fatalf("non-zero player flags/cosmetic: %+v", snap.Players[1])
	}
	if snap.Shrines[0] != 127 || snap.Shrines[1] != 255 || snap.Shrines[2] != 0 {
		t.Fatalf("shrines: %v", snap.Shrines)
	}
	if snap.RippleCount != 2 {
		t.Fatalf("ripple count %d", snap.RippleCount)
	}
	r0 := snap.Ripples[0]
	if r0.Slot != 1 || !r0.Resonant || r0.ChainCount != 3 || absF32(r0.X-300) >= 0.05 || absF32(r0.Y-400) >= 0.05 || absF32(r0.Radius-120.5) >= 0.01 {
		t.Fatalf("ripple0: %+v", r0)
	}
	wantAmp := uint8(math.Round(math.Exp(-sim.RippleDecay*(1.25-1.0)) * 255))
	if r0.Amp != wantAmp {
		t.Fatalf("ripple0 amp: want %d got %d", wantAmp, r0.Amp)
	}
	r1 := snap.Ripples[1]
	if r1.Slot != 3 || r1.Resonant || r1.ChainCount != 8 || absF32(r1.Radius-600) >= 0.01 {
		t.Fatalf("ripple1: %+v", r1)
	}
	if snap.VortexCount != 1 {
		t.Fatalf("vortex count %d", snap.VortexCount)
	}
	v0 := snap.Vortices[0]
	if v0.SpinStrength != -127 || absF32(v0.X-500.5) >= 0.05 || absF32(v0.Y-600.5) >= 0.05 || absF32(v0.Radius-320) >= 0.01 {
		t.Fatalf("vortex0: %+v", v0)
	}
	if snap.BoidCount != sim.BoidCount {
		t.Fatalf("boid count %d", snap.BoidCount)
	}
	for i := 0; i < sim.BoidCount; i++ {
		b := w.Boids[i]
		got := snap.Boids[i]
		if absF32(got.X-b.Pos.X) >= 0.05 || absF32(got.Y-b.Pos.Y) >= 0.05 || absF32(got.Vx-b.Vel.X) >= 2.1 || absF32(got.Vy-b.Vel.Y) >= 2.1 {
			t.Fatalf("boid %d: want pos=%+v vel=%+v got %+v", i, b.Pos, b.Vel, got)
		}
	}
}

func TestSnapshotGlidingFlagUsesExplicitField(t *testing.T) {
	cases := []struct {
		name    string
		target  sim.Vec2
		gliding bool
	}{
		{"true/zero-target", sim.Vec2{}, true},
		{"false/zero-target", sim.Vec2{}, false},
		{"true/nonzero-target", sim.Vec2{X: 500, Y: 600}, true},
		{"false/nonzero-target", sim.Vec2{X: 500, Y: 600}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := sim.NewWorld(1)
			w.Players[0] = sim.Player{
				Pos:     sim.Vec2{X: 300, Y: 400},
				Target:  tc.target,
				Active:  true,
				Gliding: tc.gliding,
			}
			snap, err := DecodeSnapshot(EncodeSnapshot(make([]byte, 0, MaxSnapshotSize), w))
			if err != nil {
				t.Fatal(err)
			}
			got := snap.Players[0].Flags&PlayerFlagGliding != 0
			if got != tc.gliding {
				t.Fatalf("gliding flag = %v, want %v", got, tc.gliding)
			}
		})
	}
}

func TestDecodeSnapshotRejectsBadFrames(t *testing.T) {
	valid := EncodeSnapshot(make([]byte, 0, MaxSnapshotSize), testWorld())
	bad := [][]byte{
		nil,
		valid[:SnapshotHeaderSize-1],
		valid[:len(valid)-1],
		append(append([]byte{}, valid...), 0),
	}
	wrongOp := append([]byte{}, valid...)
	wrongOp[0] = OpInput
	bad = append(bad, wrongOp)
	badCount := append([]byte{}, valid...)
	badCount[6] = sim.MaxPlayers + 1
	bad = append(bad, badCount)
	badShrines := append([]byte{}, valid...)
	badShrines[7] = sim.MaxRipples + 1
	bad = append(bad, badShrines)
	for _, c := range bad {
		if _, err := DecodeSnapshot(c); err == nil {
			t.Fatalf("DecodeSnapshot(%x) returned nil error", c)
		}
	}
}

func TestGoldenSnapshot(t *testing.T) {
	got := hex.EncodeToString(GoldenSnapshot())
	raw, err := os.ReadFile("testdata/golden_snapshot.hex")
	if err != nil {
		t.Fatalf("read golden fixture: %v", err)
	}
	want := strings.TrimSpace(string(raw))
	if got != want {
		t.Fatalf("golden snapshot mismatch:\nwant %s\ngot  %s", want, got)
	}
}

func FuzzDecodeInput(f *testing.F) {
	f.Add([]byte{OpInput, 0, 0, 0, 0, 0})
	f.Add([]byte{})
	f.Add([]byte{OpInput, 1, 2, 3, 4})
	f.Add([]byte{OpSnapshot, 1, 2, 3, 4, 5})
	f.Fuzz(func(t *testing.T, data []byte) {
		in, err := DecodeInput(data)
		if err == nil && (len(data) != InputSize || data[0] != OpInput) {
			t.Fatalf("accepted invalid input %x -> %+v", data, in)
		}
	})
}

func BenchmarkEncodeSnapshot(b *testing.B) {
	w := testWorld()
	buf := GetBuf()
	defer PutBuf(buf)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf = EncodeSnapshot(buf[:0], w)
	}
	if len(buf) == 0 {
		b.Fatal("empty snapshot")
	}
}

func TestPoolZeroAllocAndReuse(t *testing.T) {
	buf := GetBuf()
	if cap(buf) != 1024 || len(buf) != 0 {
		t.Fatalf("GetBuf cap=%d len=%d", cap(buf), len(buf))
	}
	buf = append(buf, 1, 2, 3)
	PutBuf(buf)
	if allocs := testing.AllocsPerRun(100, func() {
		b := GetBuf()
		PutBuf(b)
	}); allocs != 0 {
		t.Fatalf("GetBuf/PutBuf allocs = %v", allocs)
	}
}
