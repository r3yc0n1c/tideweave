package sim

import (
	"math"
	"testing"
)

func TestVortexSpawnCircularSignedAndCooldown(t *testing.T) {
	for _, tc := range []struct {
		name string
		ccw  bool
		want float32
	}{
		{"ccw", true, 42000},
		{"cw", false, -42000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWorld(5)
			center := Vec2{X: 1200, Y: 800}
			radius := float32(40)
			speed := float32(200)
			omega := speed / radius
			spawns := 0
			var spawnedAt float32
			var spawned Vortex

			for tick := 0; tick < 60; tick++ {
				theta := float32(tick) * omega * Dt
				if !tc.ccw {
					theta = -theta
				}
				cos, sin := float32(math.Cos(float64(theta))), float32(math.Sin(float64(theta)))
				w.Players[0].Pos = Vec2{X: center.X + radius*cos, Y: center.Y + radius*sin}
				if tc.ccw {
					w.Players[0].Vel = Vec2{X: -sin * speed, Y: cos * speed}
				} else {
					w.Players[0].Vel = Vec2{X: sin * speed, Y: -cos * speed}
				}
				w.Players[0].Active = true
				w.Step(Dt)

				for i := 0; i < w.EventCount; i++ {
					if w.Events[i].Type != EventVortexSpawn {
						continue
					}
					spawns++
					spawnedAt = w.Time
					spawned = w.Vortices[0]
					if spawns > 1 {
						t.Fatalf("second vortex spawned during cooldown at t=%f (first t=%f)", w.Time, spawnedAt)
					}
				}
				if spawns == 1 && w.Time < spawnedAt+3.4 {
					if !w.Vortices[0].Active {
						t.Fatal("first vortex became inactive too early")
					}
				}
			}

			if spawns == 0 {
				t.Fatal("circular boat trajectory did not spawn a vortex")
			}
			if w.Vortices[0].Gamma != tc.want {
				t.Fatalf("Gamma = %f, want %f", w.Vortices[0].Gamma, tc.want)
			}
			if spawned.CoreRadius != 75 || spawned.Lifetime != 5 {
				t.Fatalf("vortex params core=%f lifetime=%f, want 75/5", spawned.CoreRadius, spawned.Lifetime)
			}
			if d := distance(spawned.Pos, center); d > 15 {
				t.Fatalf("vortex position %+v not near loop centroid %+v (dist %f)", spawned.Pos, center, d)
			}
		})
	}
}

func TestVortexCooldownBlocksSecondSpawn(t *testing.T) {
	w := NewWorld(6)
	center := Vec2{X: 1200, Y: 800}
	radius := float32(40)
	speed := float32(200)
	omega := speed / radius
	spawns := 0
	firstTick := -1
	secondTick := -1
	for tick := 0; tick < 140; tick++ {
		theta := float32(tick) * omega * Dt
		cos, sin := float32(math.Cos(float64(theta))), float32(math.Sin(float64(theta)))
		w.Players[0].Pos = Vec2{X: center.X + radius*cos, Y: center.Y + radius*sin}
		w.Players[0].Vel = Vec2{X: -sin * speed, Y: cos * speed}
		w.Players[0].Active = true
		w.Step(Dt)
		for i := 0; i < w.EventCount; i++ {
			if w.Events[i].Type != EventVortexSpawn {
				continue
			}
			spawns++
			if firstTick < 0 {
				firstTick = tick
			} else if secondTick < 0 {
				secondTick = tick
			}
		}
	}
	if spawns < 2 {
		t.Fatalf("expected a second spawn after cooldown, got %d", spawns)
	}
	if gap := float32(secondTick-firstTick) * Dt; gap < 3.5 {
		t.Fatalf("second spawn after %f s, cooldown is 3.5 s", gap)
	}
}

func TestVortexNoSpawnStraightOrSlow(t *testing.T) {
	// Straight-line motion at speed never spawns.
	straight := NewWorld(7)
	for tick := 0; tick < 100; tick++ {
		straight.Players[0].Pos = Vec2{X: 400 + float32(tick)*4, Y: 800}
		straight.Players[0].Vel = Vec2{X: 160, Y: 0}
		straight.Players[0].Active = true
		straight.Step(Dt)
		for i := 0; i < straight.EventCount; i++ {
			if straight.Events[i].Type == EventVortexSpawn {
				t.Fatal("straight-line motion spawned a vortex")
			}
		}
	}

	// Fast tight turn below the 65 u/s mean-speed gate never spawns.
	slow := NewWorld(8)
	center := Vec2{X: 1200, Y: 800}
	radius := float32(10)
	speed := float32(50)
	omega := speed / radius
	for tick := 0; tick < 100; tick++ {
		theta := float32(tick) * omega * Dt
		cos, sin := float32(math.Cos(float64(theta))), float32(math.Sin(float64(theta)))
		slow.Players[0].Pos = Vec2{X: center.X + radius*cos, Y: center.Y + radius*sin}
		slow.Players[0].Vel = Vec2{X: -sin * speed, Y: cos * speed}
		slow.Players[0].Active = true
		slow.Step(Dt)
		for i := 0; i < slow.EventCount; i++ {
			if slow.Events[i].Type == EventVortexSpawn {
				t.Fatal("slow circular motion spawned a vortex")
			}
		}
	}
}

func TestVortexRankineProfileFiniteAndPeak(t *testing.T) {
	v := Vortex{
		Pos:        Vec2{X: 500, Y: 500},
		Gamma:      42000,
		CoreRadius: 75,
		Radius:     320,
		Lifetime:   5,
		Active:     true,
	}

	// r = 0 returns zero with no NaNs/Infs.
	centerVel := v.Velocity(v.Pos)
	if centerVel.X != 0 || centerVel.Y != 0 {
		t.Fatalf("center velocity = %+v, want zero", centerVel)
	}
	if math.IsNaN(float64(centerVel.X)) || math.IsNaN(float64(centerVel.Y)) ||
		math.IsInf(float64(centerVel.X), 0) || math.IsInf(float64(centerVel.Y), 0) {
		t.Fatal("non-finite center velocity")
	}

	speedAt := func(r float32) float32 {
		vel := v.Velocity(Vec2{X: v.Pos.X + r, Y: v.Pos.Y})
		if math.IsNaN(float64(vel.X)) || math.IsNaN(float64(vel.Y)) ||
			math.IsInf(float64(vel.X), 0) || math.IsInf(float64(vel.Y), 0) {
			t.Fatalf("non-finite velocity at r=%f", r)
		}
		return float32(math.Hypot(float64(vel.X), float64(vel.Y)))
	}

	// Solid-body core and free-vortex outer profile.
	if got, want := speedAt(40), v.Gamma/(2*math.Pi*75*75)*40; math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("core speed at r=40 = %f, want %f", got, want)
	}
	if got, want := speedAt(150), v.Gamma/(2*math.Pi*150); math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("outer speed at r=150 = %f, want %f", got, want)
	}

	peakR := float32(0)
	peakV := float32(-1)
	for r := float32(0); r <= 240; r += 1 {
		if sp := speedAt(r); sp > peakV {
			peakV = sp
			peakR = r
		}
	}
	if math.Abs(float64(peakR-75)) > 1.5 {
		t.Fatalf("tangential speed peak at r=%f, want ~Rv=75", peakR)
	}

	// Smooth decay to zero at and beyond the 320u cutoff.
	prev := speedAt(240)
	for r := float32(241); r <= 320; r += 1 {
		sp := speedAt(r)
		if sp > prev+1e-4 {
			t.Fatalf("speed not decaying smoothly at r=%f: %f > %f", r, sp, prev)
		}
		prev = sp
	}
	if sp := speedAt(320); sp != 0 {
		t.Fatalf("speed at cutoff = %f, want 0", sp)
	}
	if sp := speedAt(321); sp != 0 {
		t.Fatalf("speed past cutoff = %f, want 0", sp)
	}

	// Positive Gamma at +x points along +y; negative Gamma flips.
	vel := v.Velocity(Vec2{X: 600, Y: 500})
	if !(vel.X == 0 && vel.Y > 0) {
		t.Fatalf("positive circulation velocity at +x = %+v, want +y", vel)
	}
	v.Gamma = -v.Gamma
	vel = v.Velocity(Vec2{X: 600, Y: 500})
	if !(vel.X == 0 && vel.Y < 0) {
		t.Fatalf("negative circulation velocity at +x = %+v, want -y", vel)
	}
}

func TestVortexAcceleratesElderMoonKoiTangentially(t *testing.T) {
	w := NewWorld(11)
	center := Vec2{X: 1200, Y: 800}
	w.Vortices[0] = Vortex{
		Pos:        center,
		Gamma:      42000,
		CoreRadius: 75,
		Radius:     320,
		Lifetime:   5,
		Active:     true,
	}
	for i := 0; i < BoidCount; i++ {
		w.Boids[i].Pos = Vec2{X: 2200, Y: 1400}
	}
	elder := 83
	w.Boids[elder].Pos = Vec2{X: center.X + 50, Y: center.Y}
	w.Boids[elder].Vel = Vec2{X: 0, Y: 30}
	w.Boids[elder].Species = SpeciesElderMoonKoi

	for tick := 0; tick < 5; tick++ {
		w.Step(Dt)
	}
	b := w.Boids[elder]
	relX, relY := b.Pos.X-center.X, b.Pos.Y-center.Y
	r := float32(math.Hypot(float64(relX), float64(relY)))
	if r > 90 {
		t.Fatalf("elder left vortex core unexpectedly: r=%f", r)
	}
	// Tangential unit for counter-clockwise circulation is (-relY, relX)/r.
	tangential := (-relY*b.Vel.X + relX*b.Vel.Y) / r
	if tangential <= 30 {
		t.Fatalf("elder did not accelerate tangentially: tangential vel %f, vel %+v", tangential, b.Vel)
	}
}
