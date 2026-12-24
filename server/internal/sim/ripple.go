package sim

import "math"

const (
	EventShrineBloom  uint8 = 1
	EventResonanceHit uint8 = 2
	EventPhaseShift   uint8 = 3
	EventRippleSpawn  uint8 = 4
	EventRelayChain   uint8 = 5
	EventVortexSpawn  uint8 = 6

	rippleCooldown        = 0.75
	rippleSpeed           = 220.0
	rippleLifetime        = 2.6
	rippleSigma           = 28.0
	rippleLambda          = 0.9
	rippleRelayDistance   = 45.0
	rippleMaxChain        = 8
	rippleSpeedPerChain   = 0.12
	ripplePushPerChain    = 0.15
	rippleMinResonanceAmp = 0.25
	rippleResonanceEnergy = 1.15
	rippleResonanceRate   = 0.4
	rippleHerdBoost       = 1.6
	ripplePushBase        = 800.0
	resonanceHerdBase     = 60.0
)

func rippleChainScale(chain uint8) float32 {
	return 1 + rippleSpeedPerChain*float32(chain)
}

func ripplePushScale(chain uint8) float32 {
	return 1 + ripplePushPerChain*float32(chain)
}

func rippleLifetimeFor(chain uint8) float32 {
	return rippleLifetime * rippleChainScale(chain)
}

func rippleRadiusAt(rip *Ripple, now float32) float32 {
	age := now - rip.BirthTime
	if age < 0 {
		return 0
	}
	return rippleSpeed * rippleChainScale(rip.ChainCount) * age
}

func rippleAmplitude(rip *Ripple, at Vec2, now float32) float32 {
	age := now - rip.BirthTime
	if age < 0 || age > rippleLifetimeFor(rip.ChainCount) {
		return 0
	}
	dx, dy := at.X-rip.Pos.X, at.Y-rip.Pos.Y
	d := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	dr := d - rippleSpeed*rippleChainScale(rip.ChainCount)*age
	amp := math.Exp(-float64(dr*dr) / (2 * rippleSigma * rippleSigma))
	return float32(amp * math.Exp(-float64(rippleLambda*age)))
}

// Pulse fires a player's ripple if its cooldown is ready.
func (w *World) Pulse(slot int) bool {
	if slot < 0 || slot >= MaxPlayers {
		return false
	}
	pl := &w.Players[slot]
	if !pl.Active || w.Time+1e-4 < pl.PulseReadyAt {
		return false
	}

	chain := uint8(0)
	relayed := false
	for i := 0; i < MaxRipples; i++ {
		rip := &w.Ripples[i]
		if !rip.Active || int(rip.OwnerSlot) == slot {
			continue
		}
		age := w.Time - rip.BirthTime
		if age < 0 || age > rippleLifetimeFor(rip.ChainCount) {
			continue
		}
		dx, dy := pl.Pos.X-rip.Pos.X, pl.Pos.Y-rip.Pos.Y
		d := float32(math.Sqrt(float64(dx*dx + dy*dy)))
		if math.Abs(float64(d-rippleRadiusAt(rip, w.Time))) < rippleRelayDistance {
			c := rip.ChainCount + 1
			if c > rippleMaxChain {
				c = rippleMaxChain
			}
			if !relayed || c > chain {
				chain = c
				relayed = true
			}
		}
	}

	idx := w.nextRipple
	w.nextRipple = (w.nextRipple + 1) % MaxRipples
	w.Ripples[idx] = Ripple{
		Pos:        pl.Pos,
		OwnerSlot:  uint8(slot),
		BirthTime:  w.Time,
		ChainCount: chain,
		Active:     true,
	}
	pl.PulseReadyAt = w.Time + rippleCooldown
	w.emit(EventRippleSpawn, uint8(slot), float32(chain), pl.Pos)
	if relayed {
		w.emit(EventRelayChain, uint8(slot), float32(chain), pl.Pos)
		if chain >= 3 {
			w.spawnStar(pl.Pos)
		}
	}
	return true
}

func (w *World) stepRipples() {
	for i := 0; i < MaxRipples; i++ {
		rip := &w.Ripples[i]
		if !rip.Active {
			continue
		}
		age := w.Time - rip.BirthTime
		if age < 0 || age >= rippleLifetimeFor(rip.ChainCount) {
			rip.Active = false
			continue
		}
		rip.Radius = rippleRadiusAt(rip, w.Time)
	}
	w.detectResonance()
}

func (w *World) detectResonance() {
	triggered := false
	for bi := 0; bi < BoidCount; bi++ {
		p := w.Boids[bi].Pos
		var contributors [MaxRipples]uint8
		n := 0
		var owners [MaxPlayers]bool
		distinct := 0
		total := float32(0)
		for i := 0; i < MaxRipples; i++ {
			rip := &w.Ripples[i]
			if !rip.Active {
				continue
			}
			amp := rippleAmplitude(rip, p, w.Time)
			total += amp
			if amp > rippleMinResonanceAmp {
				contributors[n] = uint8(i)
				n++
				if !owners[rip.OwnerSlot] {
					owners[rip.OwnerSlot] = true
					distinct++
				}
			}
		}
		if distinct < 2 || total <= rippleResonanceEnergy {
			continue
		}
		for j := 0; j < n; j++ {
			w.Ripples[contributors[j]].Resonant = true
		}
		if !triggered && w.Time >= w.resonanceReadyAt {
			triggered = true
			w.resonanceReadyAt = w.Time + rippleResonanceRate
			w.emit(EventResonanceHit, 0, total, p)
		}
	}
}

func (w *World) rippleForces(b Boid, a Vec2) Vec2 {
	for i := 0; i < MaxRipples; i++ {
		rip := &w.Ripples[i]
		if !rip.Active {
			continue
		}
		amp := rippleAmplitude(rip, b.Pos, w.Time)
		if amp <= 1e-3 {
			continue
		}
		dx, dy := b.Pos.X-rip.Pos.X, b.Pos.Y-rip.Pos.Y
		d2 := dx*dx + dy*dy
		if d2 < 1e-6 {
			continue
		}
		inv := 1 / float32(math.Sqrt(float64(d2)))
		mult := float32(1)
		switch b.Species {
		case SpeciesGlassMinnow:
			mult = 1.8
		case SpeciesElderMoonKoi:
			if rip.Resonant || rip.ChainCount >= 2 {
				mult = 1
			} else {
				mult = 0.2
			}
		}
		push := ripplePushBase * ripplePushScale(rip.ChainCount) * amp * mult
		a.X += dx * inv * push
		a.Y += dy * inv * push
	}

	if w.isResonantAt(b.Pos) {
		if shrine, ok := w.nearestUnlitShrine(b.Pos); ok {
			dx, dy := shrine.X-b.Pos.X, shrine.Y-b.Pos.Y
			d := float32(math.Sqrt(float64(dx*dx + dy*dy)))
			if d > 1e-6 {
				herd := resonanceHerdBase * rippleHerdBoost / d
				a.X += dx * herd
				a.Y += dy * herd
			}
		}
	}
	return a
}

func (w *World) isResonantAt(p Vec2) bool {
	var owners [MaxPlayers]bool
	distinct := 0
	total := float32(0)
	for i := 0; i < MaxRipples; i++ {
		rip := &w.Ripples[i]
		if !rip.Active {
			continue
		}
		amp := rippleAmplitude(rip, p, w.Time)
		total += amp
		if amp > rippleMinResonanceAmp && !owners[rip.OwnerSlot] {
			owners[rip.OwnerSlot] = true
			distinct++
		}
	}
	return distinct >= 2 && total > rippleResonanceEnergy
}

func (w *World) nearestUnlitShrine(p Vec2) (Vec2, bool) {
	found := false
	best := float32(math.MaxFloat32)
	var pos Vec2
	for i := 0; i < ShrineCount; i++ {
		s := &w.Shrines[i]
		if s.Lit {
			continue
		}
		d2 := (s.Pos.X-p.X)*(s.Pos.X-p.X) + (s.Pos.Y-p.Y)*(s.Pos.Y-p.Y)
		if d2 < best {
			best = d2
			pos = s.Pos
			found = true
		}
	}
	return pos, found
}

// shortcut: stars append only, MST edges recompute in TW-106.
func (w *World) spawnStar(pos Vec2) {
	if w.StarCount < MaxStars {
		w.Stars[w.StarCount].Pos = pos
		w.StarCount++
		return
	}
	w.nextStar %= MaxStars
	w.Stars[w.nextStar].Pos = pos
	w.nextStar = (w.nextStar + 1) % MaxStars
}

func (w *World) emit(typ, slot uint8, param float32, pos Vec2) {
	if w.EventCount >= MaxEvents {
		return
	}
	w.Events[w.EventCount] = Event{
		Type:   typ,
		Slot:   slot,
		Param:  param,
		Pos:    pos,
		HasPos: true,
	}
	w.EventCount++
}
