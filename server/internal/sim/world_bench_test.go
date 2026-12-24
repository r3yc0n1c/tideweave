package sim

import "testing"

func resetFullWorkload(w *World) {
	for p := 0; p < MaxPlayers; p++ {
		w.Players[p] = Player{
			Pos:    Vec2{X: 200 + float32(p)*450, Y: 300 + float32(p%2)*500},
			Target: Vec2{X: 2200 - float32(p)*350, Y: 1300 - float32(p%2)*600},
			Active: true,
		}
	}
	for r := 0; r < MaxRipples; r++ {
		if r < 8 {
			w.Ripples[r] = Ripple{
				Pos:        Vec2{X: 300 + float32(r)*240, Y: 500 + float32(r%3)*250},
				OwnerSlot:  uint8(r % MaxPlayers),
				BirthTime:  w.Time,
				Active:     true,
				ChainCount: uint8(r % 4),
			}
		} else {
			w.Ripples[r].Active = false
		}
	}
	for v := 0; v < MaxVortices; v++ {
		if v < 2 {
			w.Vortices[v] = Vortex{
				Pos:        Vec2{X: 600 + float32(v)*900, Y: 700 + float32(v)*300},
				Gamma:      42000,
				CoreRadius: 75,
				Radius:     320,
				Age:        0,
				Lifetime:   5,
				Active:     true,
			}
		} else {
			w.Vortices[v].Active = false
		}
	}
}

func setupFullWorkloadWorld() *World {
	w := NewWorld(99)
	for i := 0; i < BoidCount; i++ {
		w.Boids[i].Pos = Vec2{
			X: 100 + float32((i*47)%2200),
			Y: 100 + float32((i*71)%1400),
		}
		w.Boids[i].Vel = Vec2{X: float32(i%5-2) * 40, Y: float32(i%7-3) * 30}
	}
	resetFullWorkload(w)
	return w
}

func TestWorldStepFullWorkloadZeroAllocs(t *testing.T) {
	w := setupFullWorkloadWorld()
	w.Step(Dt)
	allocs := testing.AllocsPerRun(50, func() {
		resetFullWorkload(w)
		w.Step(Dt)
	})
	if allocs != 0 {
		t.Fatalf("full-workload World.Step allocated %v times/run, want 0", allocs)
	}
}

func BenchmarkWorldStep(b *testing.B) {
	w := setupFullWorkloadWorld()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resetFullWorkload(w)
		w.Step(Dt)
	}
}
