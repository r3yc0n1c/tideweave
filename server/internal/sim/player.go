package sim

import "math"

const (
	boatStiffness = 14.0
	boatMaxSpeed  = 220.0
	boatIdleDrag  = 0.92
	boatCurlDrift = 0.5
)

var boatDamping = float32(2 * math.Sqrt(boatStiffness))

// stepPlayers advances spring-damper boats and applies idle drag/drift.
func (w *World) stepPlayers(dt float32) {
	for i := 0; i < MaxPlayers; i++ {
		pl := &w.Players[i]
		if !pl.Active {
			continue
		}
		if pl.Target.X == 0 && pl.Target.Y == 0 {
			pl.Vel.X *= boatIdleDrag
			pl.Vel.Y *= boatIdleDrag
			fx, fy := w.Curl.Velocity(pl.Pos.X, pl.Pos.Y, w.Time)
			pl.Vel.X += fx * boatCurlDrift * dt
			pl.Vel.Y += fy * boatCurlDrift * dt
		} else {
			ax := float32(boatStiffness)*(pl.Target.X-pl.Pos.X) - boatDamping*pl.Vel.X
			ay := float32(boatStiffness)*(pl.Target.Y-pl.Pos.Y) - boatDamping*pl.Vel.Y
			pl.Vel.X += ax * dt
			pl.Vel.Y += ay * dt
		}
		sp := boatSpeed(pl)
		if sp > boatMaxSpeed {
			k := boatMaxSpeed / sp
			pl.Vel.X *= k
			pl.Vel.Y *= k
		}
		pl.Pos.X += pl.Vel.X * dt
		pl.Pos.Y += pl.Vel.Y * dt
		if pl.Pos.X < 0.5 {
			pl.Pos.X = 0.5
			pl.Vel.X = 0
		} else if pl.Pos.X > WorldWidth-0.5 {
			pl.Pos.X = WorldWidth - 0.5
			pl.Vel.X = 0
		}
		if pl.Pos.Y < 0.5 {
			pl.Pos.Y = 0.5
			pl.Vel.Y = 0
		} else if pl.Pos.Y > WorldHeight-0.5 {
			pl.Pos.Y = WorldHeight - 0.5
			pl.Vel.Y = 0
		}
	}
}
