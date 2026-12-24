package sim

import (
	"math"
	"testing"
)

func TestCurlDivergenceAndDeterminism(t *testing.T) {
	c1 := &CurlField{Seed: 42}
	c2 := &CurlField{Seed: 42}
	const h = 0.01
	rng := uint64(99)
	for i := 0; i < 1000; i++ {
		x := rand01(&rng) * WorldWidth
		y := rand01(&rng) * WorldHeight
		tm := rand01(&rng) * 60

		v := c1.Velocity(x, y, tm)
		if v != c2.Velocity(x, y, tm) {
			t.Fatalf("non-deterministic curl at sample %d", i)
		}
		for _, f := range []float32{v.X, v.Y} {
			if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
				t.Fatalf("non-finite curl at sample %d: %+v", i, v)
			}
		}

		vr := c1.Velocity(x+h, y, tm)
		vl := c1.Velocity(x-h, y, tm)
		vu := c1.Velocity(x, y+h, tm)
		vd := c1.Velocity(x, y-h, tm)
		div := (vr.X-vl.X)/(2*h) + (vu.Y-vd.Y)/(2*h)
		if math.Abs(float64(div)) >= 1e-3 {
			t.Fatalf("divergence %g at sample %d (x=%f y=%f t=%f)", div, i, x, y, tm)
		}
	}
}

func BenchmarkCurl(b *testing.B) {
	c := &CurlField{Seed: 42}
	var x, y float32 = 1200, 800
	for i := 0; i < b.N; i++ {
		v := c.Velocity(x, y, 1.5)
		x += v.X * 0.001
		y += v.Y * 0.001
	}
}
