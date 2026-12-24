package sim

const (
	ShrineCaptureRadius = 110.0
	ShrineMaxProgress   = 100.0
	shrineCaptureRate   = 0.45
	shrineDecayRate     = 0.08
	shrineAllBloomHold  = 6.0
)

func (w *World) stepShrines(dt float32) {
	if w.allBloomed && w.Time-w.allBloomedAt >= shrineAllBloomHold-1e-4 {
		for i := 0; i < ShrineCount; i++ {
			w.Shrines[i].Progress = 0
			w.Shrines[i].Lit = false
		}
		w.allBloomed = false
		return
	}

	for i := 0; i < ShrineCount; i++ {
		s := &w.Shrines[i]
		if s.Lit {
			continue
		}
		if s.Progress < ShrineMaxProgress {
			add := float32(0)
			for bi := 0; bi < BoidCount; bi++ {
				b := &w.Boids[bi]
				dx := b.Pos.X - s.Pos.X
				dy := b.Pos.Y - s.Pos.Y
				if dx*dx+dy*dy <= ShrineCaptureRadius*ShrineCaptureRadius {
					add += shrineCaptureRate * SpeciesShrineValue[b.Species] * dt
				}
			}
			if add > 0 {
				s.Progress += add
			} else {
				s.Progress -= shrineDecayRate * dt
				if s.Progress < 0 {
					s.Progress = 0
				}
			}
		}
		if s.Progress >= ShrineMaxProgress {
			w.bloomShrine(i)
		}
	}

	allLit := true
	for i := 0; i < ShrineCount; i++ {
		if !w.Shrines[i].Lit {
			allLit = false
			break
		}
	}
	if allLit && !w.allBloomed {
		w.allBloomed = true
		w.allBloomedAt = w.Time
	}
}

func (w *World) bloomShrine(i int) {
	s := &w.Shrines[i]
	s.Progress = ShrineMaxProgress
	s.Lit = true
	w.Phase = (w.Phase + 1) % 5
	w.emit(EventShrineBloom, uint8(i), ShrineMaxProgress, s.Pos)
	w.emit(EventPhaseShift, uint8(i), float32(w.Phase), s.Pos)
	w.ShrinesLit++
	w.spawnStar(s.Pos, StarKindShrine)
	if w.OnShrineBloom != nil {
		w.OnShrineBloom(i, s.Pos)
	}
}
