package sim

import (
	"math"
	"testing"
)

func TestCurlDeterminism(t *testing.T) {
	a := NewCurlField(1337)
	b := NewCurlField(1337)
	c := NewCurlField(1338)

	diffSeeds := 0
	for i := 0; i < 200; i++ {
		x := float32((i*73)%2400) + 0.25
		y := float32((i*151)%1600) + 0.5
		tv := float32(i) * 0.37

		ax, ay := a.Velocity(x, y, tv)
		bx, by := b.Velocity(x, y, tv)
		if math.Float32bits(ax) != math.Float32bits(bx) || math.Float32bits(ay) != math.Float32bits(by) {
			t.Fatalf("same seed diverged at (%v,%v,%v): (%v,%v) vs (%v,%v)", x, y, tv, ax, ay, bx, by)
		}

		cx, cy := c.Velocity(x, y, tv)
		if math.Float32bits(ax) != math.Float32bits(cx) || math.Float32bits(ay) != math.Float32bits(cy) {
			diffSeeds++
		}
	}
	if diffSeeds == 0 {
		t.Fatal("different seeds produced identical fields across all samples")
	}
}

func TestCurlDivergenceFree(t *testing.T) {
	f := NewCurlField(42)
	const h = 0.05
	const tVal = 12.5

	var state uint64 = 0x123456789abcdef
	next := func() float64 {
		state = state*6364136223846793005 + 1442695040888963407
		return float64(state>>11) / float64(uint64(1)<<53)
	}

	for i := 0; i < 1000; i++ {
		x := float32(next() * 2400)
		y := float32(next() * 1600)

		vxR, _ := f.Velocity(x+h, y, tVal)
		vxL, _ := f.Velocity(x-h, y, tVal)
		_, vyU := f.Velocity(x, y+h, tVal)
		_, vyD := f.Velocity(x, y-h, tVal)

		div := (float64(vxR)-float64(vxL))/(2*h) + (float64(vyU)-float64(vyD))/(2*h)
		if math.Abs(div) >= 1e-3 {
			t.Fatalf("divergence %g exceeds 1e-3 at (%v,%v,%v)", div, x, y, tVal)
		}
	}
}

func TestCurlFinite(t *testing.T) {
	f := NewCurlField(-7)
	xs := []float32{0, 2400, -500, 1234.5}
	ys := []float32{0, 1600, -320, 987.25}
	ts := []float32{-1e9, -1000, -1, 0, 0.016, 60, 1e6, 1e9}

	for _, x := range xs {
		for _, y := range ys {
			for _, tv := range ts {
				vx, vy := f.Velocity(x, y, tv)
				if math.IsNaN(float64(vx)) || math.IsNaN(float64(vy)) ||
					math.IsInf(float64(vx), 0) || math.IsInf(float64(vy), 0) {
					t.Fatalf("non-finite velocity at (%v,%v,%v): (%v,%v)", x, y, tv, vx, vy)
				}
			}
		}
	}
}

var sinkVX, sinkVY float32

func BenchmarkCurlVelocity(b *testing.B) {
	f := NewCurlField(42)
	var vx, vy float32
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		vx, vy = f.Velocity(float32(i%2400), float32((i*7)%1600), float32(i)*0.01)
	}
	sinkVX, sinkVY = vx, vy
}
