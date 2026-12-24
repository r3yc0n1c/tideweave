package sim

import "math"

const (
	vortexTurnSamples   = 24
	vortexTurnThreshold = 1.5 * math.Pi
	vortexMinSpeed      = 65.0
	vortexCooldown      = 3.5
	vortexCoreRadius    = 75.0
	vortexCirculation   = 42000.0
	vortexLifetime      = 5.0
	vortexCutoff        = 320.0
	vortexFalloffStart  = 240.0
)

// Velocity returns the Rankine tangential velocity of an active vortex at at.
// The flow is solid-body inside CoreRadius, 1/r outside, and windowed to zero
// smoothly at the 320u cutoff.
func (v *Vortex) Velocity(at Vec2) Vec2 {
	dx := float64(at.X - v.Pos.X)
	dy := float64(at.Y - v.Pos.Y)
	r2 := dx*dx + dy*dy
	if r2 <= 1e-12 {
		return Vec2{}
	}
	r := math.Sqrt(r2)
	core := float64(v.CoreRadius)
	if core <= 0 {
		core = vortexCoreRadius
	}

	var speed float64
	if r <= core {
		speed = float64(v.Gamma) / (2 * math.Pi * core * core) * r
	} else {
		speed = float64(v.Gamma) / (2 * math.Pi * r)
	}
	if r >= vortexCutoff {
		return Vec2{}
	}
	if r > vortexFalloffStart {
		t := (r - vortexFalloffStart) / (vortexCutoff - vortexFalloffStart)
		speed *= 1 - t*t*(3-2*t)
	}
	invR := 1 / r
	return Vec2{
		X: float32(-dy * invR * speed),
		Y: float32(dx * invR * speed),
	}
}

func (w *World) vortexForces(b Boid, a Vec2) Vec2 {
	for i := 0; i < MaxVortices; i++ {
		v := &w.Vortices[i]
		if !v.Active {
			continue
		}
		dx := b.Pos.X - v.Pos.X
		dy := b.Pos.Y - v.Pos.Y
		if dx*dx+dy*dy >= vortexCutoff*vortexCutoff {
			continue
		}
		f := v.Velocity(b.Pos)
		// Full steering authority for Elder Moon-Koi (and all species).
		a.X += f.X
		a.Y += f.Y
	}
	return a
}

func (w *World) stepVortices(dt float32) {
	for i := 0; i < MaxVortices; i++ {
		v := &w.Vortices[i]
		if !v.Active {
			continue
		}
		v.Age += dt
		if v.Age >= v.Lifetime {
			v.Active = false
		}
	}

	for i := 0; i < MaxPlayers; i++ {
		pl := &w.Players[i]
		if !pl.Active {
			continue
		}
		w.detectVortex(pl, uint8(i), dt)
	}
}

func (w *World) detectVortex(pl *Player, slot uint8, dt float32) {
	idx := int(pl.TurnNext)
	pl.TurnHist[idx] = pl.Vel
	pl.TurnNext = uint8((idx + 1) % vortexTurnSamples)
	if pl.TurnLen < vortexTurnSamples {
		pl.TurnLen++
	}
	if pl.TurnLen < vortexTurnSamples {
		return
	}

	base := int(pl.TurnNext)
	prev := pl.TurnHist[base]
	var turnSum, speedSum float64
	for j := 0; j < vortexTurnSamples; j++ {
		cur := pl.TurnHist[(base+j)%vortexTurnSamples]
		if j > 0 {
			cross := float64(prev.X)*float64(cur.Y) - float64(prev.Y)*float64(cur.X)
			dot := float64(prev.X)*float64(cur.X) + float64(prev.Y)*float64(cur.Y)
			turnSum += math.Atan2(cross, dot)
		}
		speedSum += math.Hypot(float64(cur.X), float64(cur.Y))
		prev = cur
	}

	meanSpeed := speedSum / vortexTurnSamples
	if math.Abs(turnSum) < vortexTurnThreshold ||
		meanSpeed <= vortexMinSpeed ||
		w.Time+1e-4 < pl.VortexReadyAt {
		return
	}

	// Reconstruct recent path positions backward from the current position.
	pos := pl.Pos
	cx, cy := pos.X, pos.Y
	for j := vortexTurnSamples - 1; j >= 1; j-- {
		v := pl.TurnHist[(base+j)%vortexTurnSamples]
		pos.X -= v.X * dt
		pos.Y -= v.Y * dt
		cx += pos.X
		cy += pos.Y
	}
	centroid := Vec2{X: cx / vortexTurnSamples, Y: cy / vortexTurnSamples}

	gamma := float32(vortexCirculation)
	if turnSum < 0 {
		gamma = -gamma
	}
	w.Vortices[slot] = Vortex{
		Pos:        centroid,
		Gamma:      gamma,
		CoreRadius: vortexCoreRadius,
		Radius:     vortexCutoff,
		Lifetime:   vortexLifetime,
		Active:     true,
	}
	pl.VortexReadyAt = w.Time + vortexCooldown
	pl.TurnNext = 0
	pl.TurnLen = 0
	for k := range pl.TurnHist {
		pl.TurnHist[k] = Vec2{}
	}
	w.emit(EventVortexSpawn, slot, gamma, centroid)
}
