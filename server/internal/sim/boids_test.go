package sim

import (
	"math"
	"testing"
)

func TestSpeciesMapping(t *testing.T) {
	ranges := []struct {
		lo, hi int
		want   uint8
	}{
		{0, 64, SpeciesLanternKoi},
		{65, 82, SpeciesGlassMinnow},
		{83, 94, SpeciesElderMoonKoi},
		{95, 99, SpeciesPrismSpirit},
	}
	for _, r := range ranges {
		for i := r.lo; i <= r.hi; i++ {
			if got := SpeciesForIndex(i); got != r.want {
				t.Fatalf("SpeciesForIndex(%d) = %d, want %d", i, got, r.want)
			}
		}
	}
}

func TestSpeciesSpeedClamp(t *testing.T) {
	w := NewWorld(9)
	for i := 0; i < BoidCount; i++ {
		w.Boids[i].Pos = Vec2{X: 1200, Y: 800}
		if i%2 == 0 {
			w.Boids[i].Vel = Vec2{X: 10000, Y: 10000}
		} else {
			w.Boids[i].Vel = Vec2{}
		}
	}
	for tick := 0; tick < 5; tick++ {
		w.Step(Dt)
		for i := 0; i < BoidCount; i++ {
			sp := SpeciesForIndex(i)
			b := w.Boids[i]
			speed := float32(math.Hypot(float64(b.Vel.X), float64(b.Vel.Y)))
			if speed < SpeciesSpeedMin[sp]-0.01 || speed > SpeciesSpeedMax[sp]+0.01 {
				t.Fatalf("tick %d boid %d species %d speed %f outside [%f,%f]",
					tick, i, sp, speed, SpeciesSpeedMin[sp], SpeciesSpeedMax[sp])
			}
		}
	}
}

func TestBoidsGlassMinnowAttractsAndPrismAvoidsSlowBoat(t *testing.T) {
	setup := func(idx int) *World {
		w := NewWorld(7)
		w.Players[0] = Player{Pos: Vec2{X: 600, Y: 600}, Vel: Vec2{}, Active: true}
		w.Boids[idx].Pos = Vec2{X: 700, Y: 600}
		w.Boids[idx].Vel = Vec2{X: 0, Y: 55}
		for i := 0; i < BoidCount; i++ {
			if i == idx {
				continue
			}
			w.Boids[i].Pos = Vec2{
				X: 1900 + float32((i*37)%400),
				Y: 1100 + float32((i*53)%400),
			}
		}
		return w
	}
	towardBoat := func(w *World, idx int) float32 {
		b := w.Boids[idx]
		dx, dy := w.Players[0].Pos.X-b.Pos.X, w.Players[0].Pos.Y-b.Pos.Y
		d := distance(w.Players[0].Pos, b.Pos)
		return (b.Vel.X*dx + b.Vel.Y*dy) / d
	}

	minnowWorld := setup(65)
	for tick := 0; tick < 5; tick++ {
		minnowWorld.Step(Dt)
	}
	if v := towardBoat(minnowWorld, 65); v <= 0 {
		t.Fatalf("glass minnow velocity not attracted toward slow boat: toward speed %f", v)
	}

	prismWorld := setup(95)
	for tick := 0; tick < 5; tick++ {
		prismWorld.Step(Dt)
	}
	if v := towardBoat(prismWorld, 95); v >= 0 {
		t.Fatalf("prism spirit velocity not avoiding boat: toward speed %f", v)
	}
}

func TestBoidsDeterminismBoundsAndNoNaN(t *testing.T) {
	run := func() *World {
		w := NewWorld(12345)
		for tick := 0; tick < 1200; tick++ {
			w.Step(Dt)
			for i := 0; i < BoidCount; i++ {
				b := w.Boids[i]
				for _, v := range []float32{b.Pos.X, b.Pos.Y, b.Vel.X, b.Vel.Y} {
					if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
						t.Fatalf("tick %d boid %d non-finite value %v", tick, i, v)
					}
				}
				if !(b.Pos.X > 0 && b.Pos.X < WorldWidth && b.Pos.Y > 0 && b.Pos.Y < WorldHeight) {
					t.Fatalf("tick %d boid %d out of bounds: (%f,%f)", tick, i, b.Pos.X, b.Pos.Y)
				}
			}
		}
		return w
	}

	a := run()
	b := run()
	for i := 0; i < BoidCount; i++ {
		ba, bb := a.Boids[i], b.Boids[i]
		if ba.Species != bb.Species ||
			math.Float32bits(ba.Pos.X) != math.Float32bits(bb.Pos.X) ||
			math.Float32bits(ba.Pos.Y) != math.Float32bits(bb.Pos.Y) ||
			math.Float32bits(ba.Vel.X) != math.Float32bits(bb.Vel.X) ||
			math.Float32bits(ba.Vel.Y) != math.Float32bits(bb.Vel.Y) {
			t.Fatalf("boid %d differs between seeded runs: %+v vs %+v", i, ba, bb)
		}
	}
}

func TestBoidsStepZeroAllocs(t *testing.T) {
	w := NewWorld(42)
	w.Step(Dt)
	allocs := testing.AllocsPerRun(10, func() {
		w.Step(Dt)
	})
	if allocs != 0 {
		t.Fatalf("World.Step allocated %v times/run, want 0", allocs)
	}
}

func distance(a, b Vec2) float32 {
	dx, dy := a.X-b.X, a.Y-b.Y
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}
