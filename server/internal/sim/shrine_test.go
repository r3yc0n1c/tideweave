package sim

import (
	"math"
	"testing"
)

func parkBoids(w *World) {
	for i := 0; i < BoidCount; i++ {
		w.Boids[i].Pos = Vec2{X: 2250 + float32(i%5)*10, Y: 1450 + float32(i%7)*10}
		w.Boids[i].Vel = Vec2{}
	}
}

func TestShrineSpeciesWeightedAccumulationAndEmptyDecay(t *testing.T) {
	t.Run("elder 4x", func(t *testing.T) {
		w := NewWorld(10)
		parkBoids(w)
		b := &w.Boids[83] // Elder Moon-Koi, SpeciesShrineValue = 4
		b.Pos = w.Shrines[0].Pos
		b.Vel = Vec2{}
		w.Step(Dt)
		want := float32(0.45) * SpeciesShrineValue[SpeciesElderMoonKoi] * Dt
		if math.Abs(float64(w.Shrines[0].Progress-want)) > 1e-4 {
			t.Fatalf("elder progress = %f, want %f", w.Shrines[0].Progress, want)
		}
	})
	t.Run("prism 5x", func(t *testing.T) {
		w := NewWorld(11)
		parkBoids(w)
		b := &w.Boids[95] // Prism Spirit, SpeciesShrineValue = 5
		b.Pos = w.Shrines[1].Pos
		b.Vel = Vec2{}
		w.Step(Dt)
		want := float32(0.45) * SpeciesShrineValue[SpeciesPrismSpirit] * Dt
		if math.Abs(float64(w.Shrines[1].Progress-want)) > 1e-4 {
			t.Fatalf("prism progress = %f, want %f", w.Shrines[1].Progress, want)
		}
	})
	t.Run("empty decay", func(t *testing.T) {
		w := NewWorld(12)
		parkBoids(w)
		w.Shrines[0].Progress = 1.0
		w.Step(Dt)
		want := float32(1.0 - 0.08*Dt)
		if math.Abs(float64(w.Shrines[0].Progress-want)) > 1e-4 {
			t.Fatalf("decayed progress = %f, want %f", w.Shrines[0].Progress, want)
		}
	})
}

func TestShrineBloomEmitsEventsPhaseCyclesStarAndStat(t *testing.T) {
	w := NewWorld(13)
	parkBoids(w)
	w.Phase = 4
	w.Shrines[0].Progress = 99.99
	b := &w.Boids[95]
	b.Pos = w.Shrines[0].Pos
	b.Vel = Vec2{}
	callbackCount := 0
	var callbackSlot int
	w.OnShrineBloom = func(slot int, pos Vec2) {
		callbackCount++
		callbackSlot = slot
	}
	w.Step(Dt)

	s := w.Shrines[0]
	if !s.Lit || s.Progress != 100 {
		t.Fatalf("shrine not bloomed at cap: lit=%v progress=%f", s.Lit, s.Progress)
	}
	if w.Phase != 0 {
		t.Fatalf("phase = %d, want wrap 4 -> 0", w.Phase)
	}
	if w.ShrinesLit != 1 || callbackCount != 1 || callbackSlot != 0 {
		t.Fatalf("stat counter=%d callback=%d slot=%d, want 1/1/0", w.ShrinesLit, callbackCount, callbackSlot)
	}
	sawBloom, sawShift := false, false
	for i := 0; i < w.EventCount; i++ {
		switch w.Events[i].Type {
		case EventShrineBloom:
			sawBloom = true
		case EventPhaseShift:
			sawShift = true
		}
	}
	if !sawBloom || !sawShift {
		t.Fatalf("missing events: bloom=%v phaseShift=%v", sawBloom, sawShift)
	}
	if w.StarCount != 1 || w.Stars[0].Kind != StarKindShrine || w.Stars[0].Pos != s.Pos {
		t.Fatalf("star = %+v count=%d, want shrine-kind star at shrine pos %+v", w.Stars[0], w.StarCount, s.Pos)
	}
	if !w.ConstellationDirty {
		t.Fatal("constellation dirty not set on shrine bloom star")
	}
}

func TestShrineRelayStarKindAndChainThreshold(t *testing.T) {
	w := NewWorld(14)
	parkBoids(w)
	w.Players[0] = Player{Pos: Vec2{X: 600, Y: 600}, Active: true}
	w.Players[1] = Player{Pos: Vec2{X: 620, Y: 600}, Active: true}
	w.Ripples[0] = Ripple{
		Pos:        Vec2{X: 600, Y: 600},
		OwnerSlot:  0,
		BirthTime:  w.Time,
		Active:     true,
		ChainCount: 2,
	}
	if !w.Pulse(1) {
		t.Fatal("relay pulse rejected")
	}
	if w.StarCount != 1 || w.Stars[0].Kind != StarKindRelay || w.Stars[0].Pos != w.Players[1].Pos {
		t.Fatalf("relay star = %+v count=%d, want relay-kind at player 1 %+v", w.Stars[0], w.StarCount, w.Players[1].Pos)
	}
	newChain := uint8(0)
	for i := 0; i < MaxRipples; i++ {
		if w.Ripples[i].Active && w.Ripples[i].OwnerSlot == 1 {
			newChain = w.Ripples[i].ChainCount
		}
	}
	if newChain != 3 {
		t.Fatalf("chained pulse count = %d, want 3", newChain)
	}
}

func TestAllShrinesBloomHoldSixSecondsThenResetKeepingPhase(t *testing.T) {
	w := NewWorld(15)
	parkBoids(w)
	for i := 0; i < ShrineCount; i++ {
		w.Shrines[i].Progress = 99.99
		b := &w.Boids[i]
		b.Pos = w.Shrines[i].Pos
		b.Vel = Vec2{}
	}
	w.Step(Dt)
	for i := 0; i < ShrineCount; i++ {
		if !w.Shrines[i].Lit {
			t.Fatalf("shrine %d not bloomed on setup tick", i)
		}
	}
	phaseAtBloom := w.Phase
	bloomTime := w.Time

	for tick := 0; tick < 119; tick++ {
		w.Step(Dt)
		for i := 0; i < ShrineCount; i++ {
			if !w.Shrines[i].Lit {
				t.Fatalf("shrine %d reset early at t=%f (bloom t=%f)", i, w.Time, bloomTime)
			}
		}
	}
	w.Step(Dt)
	for i := 0; i < ShrineCount; i++ {
		if w.Shrines[i].Lit || w.Shrines[i].Progress != 0 {
			t.Fatalf("shrine %d did not reset after 6s: lit=%v progress=%f", i, w.Shrines[i].Lit, w.Shrines[i].Progress)
		}
	}
	if w.Phase != phaseAtBloom {
		t.Fatalf("phase changed on reset: got %d want %d", w.Phase, phaseAtBloom)
	}
}
