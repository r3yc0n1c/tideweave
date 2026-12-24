package sim

import "math"

const (
	perceptionRadius = 80.0
	separationRadius = 18.0
	shoreMargin      = 120.0
	minBoatSpeed     = 90.0 // Glass Minnows only approach boats slower than this
	minnowBoatRange  = 400.0
	prismBoatRange   = 220.0
)

// Step advances the deterministic simulation by dt seconds with zero allocations.
func (w *World) Step(dt float32) {
	if dt <= 0 {
		dt = Dt
	}
	w.Time += dt
	w.Curl.Time = w.Time
	w.EventCount = 0

	w.resetGrid()

	for i := 0; i < BoidCount; i++ {
		b := &w.Boids[i]
		sp := b.Species

		var sep, ali, coh, mat Vec2
		n := 0

		cx := cellCoord(b.Pos.X, GridCols)
		cy := cellCoord(b.Pos.Y, GridRows)
		for gy := cy - 1; gy <= cy+1; gy++ {
			if gy < 0 || gy >= GridRows {
				continue
			}
			for gx := cx - 1; gx <= cx+1; gx++ {
				if gx < 0 || gx >= GridCols {
					continue
				}
				cell := gy*GridCols + gx
				for j := w.Grid.CellHead[cell]; j != -1; j = w.Grid.NextBoid[j] {
					if int(j) == i {
						continue
					}
					other := &w.Boids[j]
					dx := other.Pos.X - b.Pos.X
					dy := other.Pos.Y - b.Pos.Y
					d2 := dx*dx + dy*dy
					if d2 < 1e-6 || d2 > perceptionRadius*perceptionRadius {
						continue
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
				}
			}
		}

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
		flow := w.Curl.Velocity(b.Pos.X, b.Pos.Y, w.Time)
		fw := float32(0.6)
		if sp == SpeciesPrismSpirit {
			fw = 1.8
		}
		a.X += flow.X * fw
		a.Y += flow.Y * fw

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

	w.rebuildGrid()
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
	return a
}

func boatSpeed(pl *Player) float32 {
	return float32(math.Sqrt(float64(pl.Vel.X*pl.Vel.X + pl.Vel.Y*pl.Vel.Y)))
}

func cellCoord(v float32, cells int) int {
	c := int(v / CellSize)
	if c < 0 {
		return 0
	}
	if c >= cells {
		return cells - 1
	}
	return c
}

func (w *World) resetGrid() {
	for i := range w.Grid.CellHead {
		w.Grid.CellHead[i] = -1
	}
}

func (w *World) rebuildGrid() {
	for i := 0; i < BoidCount; i++ {
		cell := cellCoord(w.Boids[i].Pos.Y, GridRows)*GridCols + cellCoord(w.Boids[i].Pos.X, GridCols)
		w.Grid.NextBoid[i] = w.Grid.CellHead[cell]
		w.Grid.CellHead[cell] = int16(i)
	}
}
