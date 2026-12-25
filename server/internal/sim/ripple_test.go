package sim

import (
	"math"
	"testing"
)

func TestBoatCriticallyDampedSteeringAndIdleDrag(t *testing.T) {
	w := NewWorld(1)
	w.Players[0] = Player{
		Pos:     Vec2{X: 200, Y: 200},
		Target:  Vec2{X: 800, Y: 200},
		Active:  true,
		Gliding: true,
	}
	prevX := w.Players[0].Pos.X
	for tick := 0; tick < 120; tick++ {
		w.Step(Dt)
		p := w.Players[0]
		if p.Pos.X < prevX-1e-4 {
			t.Fatalf("boat overshot/oscillated at tick %d: x=%f prev=%f", tick, p.Pos.X, prevX)
		}
		if p.Pos.X > w.Players[0].Target.X+1e-3 {
			t.Fatalf("boat passed target at tick %d: x=%f", tick, p.Pos.X)
		}
		prevX = p.Pos.X
	}
	if d := math.Abs(float64(w.Players[0].Pos.X - 800)); d > 1 {
		t.Fatalf("boat did not converge to target: x=%f", w.Players[0].Pos.X)
	}
	if sp := boatSpeed(&w.Players[0]); sp > 220.01 {
		t.Fatalf("boat speed %f exceeds 220", sp)
	}

	idle := NewWorld(1)
	idle.Players[1] = Player{
		Pos:    Vec2{X: 600, Y: 600},
		Vel:    Vec2{X: 100, Y: 0},
		Target: Vec2{X: 800, Y: 600},
		Active: true,
	}
	prevSpeed := boatSpeed(&idle.Players[1])
	for tick := 0; tick < 5; tick++ {
		idle.Step(Dt)
		sp := boatSpeed(&idle.Players[1])
		if sp >= prevSpeed || sp < prevSpeed*0.8 {
			t.Fatalf("idle drag not smooth at tick %d: speed %f from %f", tick, sp, prevSpeed)
		}
		prevSpeed = sp
	}
}

func TestPlayerGlidingFlagControlsSteeringAndIdle(t *testing.T) {
	idle := NewWorld(1)
	idle.Players[0] = Player{Pos: Vec2{X: 400, Y: 400}, Vel: Vec2{X: 100, Y: 0}, Active: true}
	idle.Step(Dt)
	if idle.Players[0].Vel.X < 50 {
		t.Fatalf("default non-gliding player did not idle: vx=%f", idle.Players[0].Vel.X)
	}

	steer := NewWorld(1)
	steer.Players[0] = Player{Pos: Vec2{X: 400, Y: 400}, Active: true, Gliding: true}
	steer.Step(Dt)
	if steer.Players[0].Vel.X > -100 {
		t.Fatalf("gliding player with zero target did not steer: vx=%f", steer.Players[0].Vel.X)
	}
}

func TestRippleCooldownAndRingWrap(t *testing.T) {
	w := NewWorld(2)
	w.Players[0] = Player{Pos: Vec2{X: 500, Y: 500}, Active: true}
	if !w.Pulse(0) {
		t.Fatal("first pulse rejected")
	}
	if w.Pulse(0) {
		t.Fatal("pulse during 0.75s cooldown accepted")
	}

	// Advance exactly 15 ticks (0.75s); pulse must be ready.
	for i := 0; i < 15; i++ {
		w.Step(Dt)
	}
	if !w.Pulse(0) {
		t.Fatal("pulse not ready after 0.75s cooldown")
	}

	// Fire 16 more pulses, each after cooldown, and verify ring wrap.
	var lastBirth float32
	for i := 0; i < 15; i++ {
		for j := 0; j < 15; j++ {
			w.Step(Dt)
		}
		lastBirth = w.Time
		if !w.Pulse(0) {
			t.Fatalf("pulse %d rejected after cooldown", i+2)
		}
	}
	if w.Ripples[0].BirthTime != lastBirth {
		t.Fatalf("ring did not wrap to slot 0: got birth %f want %f", w.Ripples[0].BirthTime, lastBirth)
	}
}

func setupResonanceWorld(seed int64) *World {
	w := NewWorld(seed)
	for i := 0; i < BoidCount; i++ {
		w.Boids[i].Pos = Vec2{X: 1900 + float32((i*37)%400), Y: 1100 + float32((i*53)%400)}
	}
	w.Players[0] = Player{Pos: Vec2{X: 600, Y: 600}, Active: true}
	w.Players[1] = Player{Pos: Vec2{X: 650, Y: 600}, Active: true}
	return w
}

func TestRippleResonanceRequiresTwoOwners(t *testing.T) {
	w := setupResonanceWorld(3)
	if !w.Pulse(0) || !w.Pulse(1) {
		t.Fatal("pulse rejected")
	}
	boid := &w.Boids[83]
	boid.Pos = Vec2{X: 625, Y: 600}
	boid.Vel = Vec2{X: 0, Y: 0}

	sawEvent := false
	sawResonant := false
	for tick := 0; tick < 14; tick++ {
		boid.Pos = Vec2{X: 625, Y: 600}
		w.Step(Dt)
		for i := 0; i < w.EventCount; i++ {
			if w.Events[i].Type == EventResonanceHit {
				sawEvent = true
			}
		}
		for i := 0; i < MaxRipples; i++ {
			if w.Ripples[i].Active && w.Ripples[i].Resonant {
				sawResonant = true
			}
		}
	}
	if !sawEvent || !sawResonant {
		t.Fatalf("two-owner overlap did not resonate: event=%v resonant=%v", sawEvent, sawResonant)
	}

	// Two overlapping ripples from the same owner must not resonate.
	same := setupResonanceWorld(3)
	same.Players[0].Pos = Vec2{X: 620, Y: 600}
	now := same.Time
	for i := 0; i < 2; i++ {
		same.Ripples[i] = Ripple{
			Pos:        Vec2{X: 620, Y: 600},
			OwnerSlot:  0,
			BirthTime:  now,
			Active:     true,
			ChainCount: 0,
		}
	}
	same.Boids[83].Pos = Vec2{X: 625, Y: 600}
	for tick := 0; tick < 4; tick++ {
		same.Step(Dt)
		for i := 0; i < same.EventCount; i++ {
			if same.Events[i].Type == EventResonanceHit {
				t.Fatal("same-owner ripples triggered resonance")
			}
		}
		for i := 0; i < 2; i++ {
			if same.Ripples[i].Resonant {
				t.Fatal("same-owner ripple marked resonant")
			}
		}
	}
}

func TestRelayChainIncrementCapAndEvent(t *testing.T) {
	w := NewWorld(4)
	w.Players[0] = Player{Pos: Vec2{X: 600, Y: 600}, Active: true}
	w.Players[1] = Player{Pos: Vec2{X: 700, Y: 600}, Active: true}
	if !w.Pulse(0) {
		t.Fatal("player 0 pulse rejected")
	}
	for i := 0; i < 9; i++ {
		w.Step(Dt)
	}
	if !w.Pulse(1) {
		t.Fatal("player 1 pulse rejected")
	}
	found := false
	for i := 0; i < MaxRipples; i++ {
		if w.Ripples[i].Active && w.Ripples[i].OwnerSlot == 1 {
			if w.Ripples[i].ChainCount != 1 {
				t.Fatalf("relay chain = %d, want 1", w.Ripples[i].ChainCount)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("player 1 ripple missing")
	}
	foundEvent := false
	for i := 0; i < w.EventCount; i++ {
		if w.Events[i].Type == EventRelayChain && w.Events[i].Param == 1 {
			foundEvent = true
		}
	}
	if !foundEvent {
		t.Fatal("EventRelayChain(param=1) not emitted")
	}

	// Cap check: seed a chain-7 and chain-8 ripple on the wavefront.
	capWorld := NewWorld(5)
	capWorld.Players[0] = Player{Pos: Vec2{X: 600, Y: 600}, Active: true}
	capWorld.Players[1] = Player{Pos: Vec2{X: 620, Y: 600}, Active: true}
	capWorld.Players[2] = Player{Pos: Vec2{X: 620, Y: 600}, Active: true}
	capWorld.Ripples[0] = Ripple{Pos: Vec2{X: 600, Y: 600}, OwnerSlot: 0, BirthTime: capWorld.Time, Active: true, ChainCount: 7}
	if !capWorld.Pulse(1) {
		t.Fatal("cap pulse 1 rejected")
	}
	got := uint8(0)
	for i := 0; i < MaxRipples; i++ {
		if capWorld.Ripples[i].Active && capWorld.Ripples[i].OwnerSlot == 1 {
			got = capWorld.Ripples[i].ChainCount
		}
	}
	if got != 8 {
		t.Fatalf("chain cap = %d, want 8", got)
	}
	capWorld.Ripples[0].ChainCount = 8
	if !capWorld.Pulse(2) {
		t.Fatal("cap pulse 2 rejected")
	}
	for i := 0; i < MaxRipples; i++ {
		if capWorld.Ripples[i].Active && capWorld.Ripples[i].OwnerSlot == 2 {
			if capWorld.Ripples[i].ChainCount != 8 {
				t.Fatalf("chain exceeded cap: %d", capWorld.Ripples[i].ChainCount)
			}
		}
	}
}

func TestRelayMovesElderMoonKoiFurtherThanSoloRipple(t *testing.T) {
	run := func(chain uint8) float32 {
		w := NewWorld(6)
		for i := 0; i < BoidCount; i++ {
			if i == 83 {
				continue
			}
			w.Boids[i].Pos = Vec2{X: 1900 + float32((i*37)%400), Y: 1100 + float32((i*53)%400)}
		}
		w.Time = 0
		w.Ripples[0] = Ripple{
			Pos:        Vec2{X: 600, Y: 600},
			OwnerSlot:  0,
			BirthTime:  -0.45,
			Active:     true,
			ChainCount: chain,
		}
		scale := 1 + 0.12*float32(chain)
		radius := float32(220) * scale * 0.5
		start := Vec2{X: 600 + radius, Y: 600}
		w.Boids[83].Pos = start
		w.Boids[83].Vel = Vec2{}
		for tick := 0; tick < 6; tick++ {
			w.Step(Dt)
		}
		return distance(start, w.Boids[83].Pos)
	}
	solo := run(0)
	relay := run(2)
	if relay <= solo*1.5 {
		t.Fatalf("elder moved %f under chain-2 relay vs %f under solo; want >1.5x", relay, solo)
	}
}
