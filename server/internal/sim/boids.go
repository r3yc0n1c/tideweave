package sim

import "math"

const (
	perceptionRadius = 80.0
	separationRadius = 18.0
	shoreMargin      = 120.0
	minBoatSpeed     = 90.0 // Glass Minnows only approach boats slower than this
	minnowBoatRange  = 400.0
	prismBoatRange   = 220.0
	baseFlowWeight   = 0.6
	prismFlowWeight  = baseFlowWeight * 1.8
)

// Step advances the deterministic simulation by dt seconds with zero allocations.
func (w *World) Step(dt float32) {
	if dt <= 0 {
		dt = Dt
	}
	w.Time += dt
	w.EventCount = 0
	w.stepPlayers(dt)
	w.stepVortices(dt)
	w.stepRipples()

	w.Grid.Reset()
	for i := 0; i < BoidCount; i++ {
		w.Grid.Insert(int16(i), w.Boids[i].Pos.X, w.Boids[i].Pos.Y)
	}

	for i := 0; i < BoidCount; i++ {
		b := &w.Boids[i]
		sp := b.Species

		var sep, ali, coh, mat Vec2
		n := 0

		w.Grid.ForEachNeighbor(b.Pos.X, b.Pos.Y, func(j int16) {
			if int(j) == i {
				return
			}
			other := &w.Boids[j]
			dx := other.Pos.X - b.Pos.X
			dy := other.Pos.Y - b.Pos.Y
			d2 := dx*dx + dy*dy
			if d2 < 1e-6 || d2 > perceptionRadius*perceptionRadius {
				return
			}
			n++
			coh.X += dx
			coh.Y += dy
			ali.X += other.Vel.X
			ali.Y += other.Vel.Y

			d := float32(math.Sqrt(float64(d2)))
			if d < separationRadius {
				inv := (separationRadius - d) / separationRadius / d
				sep.X -= dx * inv
				sep.Y -= dy * inv
			}
			if m := SpeciesMatrix[sp][other.Species]; m != 0 {
				mat.X += dx / d * m
				mat.Y += dy / d * m
			}
		})

		var a Vec2
		if n > 0 {
			invN := 1 / float32(n)
			ali.X = ali.X*invN - b.Vel.X
			ali.Y = ali.Y*invN - b.Vel.Y
			a.X += ali.X * 0.8
			a.Y += ali.Y * 0.8

			coh.X *= invN
			coh.Y *= invN
			if cl := float32(math.Sqrt(float64(coh.X*coh.X + coh.Y*coh.Y))); cl > 1e-6 {
				desired := SpeciesSpeedMax[sp] * 0.5
				a.X += (coh.X/cl*desired - b.Vel.X) * 0.3
				a.Y += (coh.Y/cl*desired - b.Vel.Y) * 0.3
			}
			a.X += mat.X * 35
			a.Y += mat.Y * 35
		}
		a.X += sep.X * 60
		a.Y += sep.Y * 60

		a = w.speciesForces(*b, a)

		// Soft shoreline repulsion.
		if b.Pos.X < shoreMargin {
			a.X += (shoreMargin - b.Pos.X) * 2.0
		} else if b.Pos.X > WorldWidth-shoreMargin {
			a.X -= (b.Pos.X - (WorldWidth - shoreMargin)) * 2.0
		}
		if b.Pos.Y < shoreMargin {
			a.Y += (shoreMargin - b.Pos.Y) * 2.0
		} else if b.Pos.Y > WorldHeight-shoreMargin {
			a.Y -= (b.Pos.Y - (WorldHeight - shoreMargin)) * 2.0
		}

		// Curl flow, 1.8x for Prism Spirits.
		flowX, flowY := w.Curl.Velocity(b.Pos.X, b.Pos.Y, w.Time)
		fw := float32(baseFlowWeight)
		if sp == SpeciesPrismSpirit {
			fw = prismFlowWeight
		}
		a.X += flowX * fw
		a.Y += flowY * fw

		// Cap steering acceleration for stability.
		if am := float32(math.Sqrt(float64(a.X*a.X + a.Y*a.Y))); am > 400 {
			a.X *= 400 / am
			a.Y *= 400 / am
		}
		b.Vel.X += a.X * dt
		b.Vel.Y += a.Y * dt

		// Per-species speed clamp.
		speed := float32(math.Sqrt(float64(b.Vel.X*b.Vel.X + b.Vel.Y*b.Vel.Y)))
		minS := SpeciesSpeedMin[sp]
		maxS := SpeciesSpeedMax[sp]
		if speed < minS {
			if speed > 1e-6 {
				k := minS / speed
				b.Vel.X *= k
				b.Vel.Y *= k
			} else if am := float32(math.Sqrt(float64(a.X*a.X + a.Y*a.Y))); am > 1e-6 {
				b.Vel.X = a.X / am * minS
				b.Vel.Y = a.Y / am * minS
			} else {
				b.Vel.X = minS
				b.Vel.Y = 0
			}
		} else if speed > maxS {
			k := maxS / speed
			b.Vel.X *= k
			b.Vel.Y *= k
		}

		b.Pos.X += b.Vel.X * dt
		b.Pos.Y += b.Vel.Y * dt
		if b.Pos.X < 0.5 {
			b.Pos.X = 0.5
		} else if b.Pos.X > WorldWidth-0.5 {
			b.Pos.X = WorldWidth - 0.5
		}
		if b.Pos.Y < 0.5 {
			b.Pos.Y = 0.5
		} else if b.Pos.Y > WorldHeight-0.5 {
			b.Pos.Y = WorldHeight - 0.5
		}
	}
	w.stepShrines(dt)
}

// speciesForces adds species-specific boat interactions.
func (w *World) speciesForces(b Boid, a Vec2) Vec2 {
	for p := 0; p < MaxPlayers; p++ {
		pl := &w.Players[p]
		if !pl.Active {
			continue
		}
		dx := pl.Pos.X - b.Pos.X
		dy := pl.Pos.Y - b.Pos.Y
		d2 := dx*dx + dy*dy
		if d2 < 1e-6 {
			continue
		}
		d := float32(math.Sqrt(float64(d2)))
		switch b.Species {
		case SpeciesGlassMinnow:
			if d < minnowBoatRange && boatSpeed(pl) < minBoatSpeed {
				a.X += dx / d * 40
				a.Y += dy / d * 40
			}
		case SpeciesPrismSpirit:
			if d < prismBoatRange {
				a.X -= dx / d * 90
				a.Y -= dy / d * 90
			}
		}
	}
	a = w.rippleForces(b, a)
	return w.vortexForces(b, a)
}

func boatSpeed(pl *Player) float32 {
	return float32(math.Sqrt(float64(pl.Vel.X*pl.Vel.X + pl.Vel.Y*pl.Vel.Y)))
}
