package sim

import "math"

const (
	TickRate = 20
	Dt       = 0.05

	MaxPlayers  = 4
	ShrineCount = 5
	MaxRipples  = 16
	MaxVortices = 4
	MaxStars    = 32
	MaxEdges    = 31
	MaxEvents   = 16

	MaxSpeed = 250.0
)

type Vec2 struct {
	X, Y float32
}

type Boid struct {
	Pos     Vec2
	Vel     Vec2
	Species uint8
}

type Player struct {
	Pos           Vec2
	Vel           Vec2
	Target        Vec2
	Active        bool
	Gliding       bool
	Speaking      bool
	Drifting      bool
	CosmeticID    uint8
	PulseReadyAt  float32
	VortexReadyAt float32
	TurnHist      [24]Vec2
	TurnNext      uint8
	TurnLen       uint8
}

type Shrine struct {
	Pos      Vec2
	Progress float32
	Lit      bool
}

type Ripple struct {
	Pos        Vec2
	OwnerSlot  uint8
	BirthTime  float32
	Radius     float32
	ChainCount uint8
	Resonant   bool
	Active     bool
}

type Vortex struct {
	Pos        Vec2
	Gamma      float32
	CoreRadius float32
	Radius     float32
	Age        float32
	Lifetime   float32
	Active     bool
}

type Star struct {
	Pos  Vec2
	Kind uint8
}

type Edge struct {
	A, B int8
}

type Event struct {
	Type   uint8
	Slot   uint8
	Param  float32
	Pos    Vec2
	HasPos bool
}

type World struct {
	Boids      [BoidCount]Boid
	Players    [MaxPlayers]Player
	Shrines    [ShrineCount]Shrine
	Ripples    [MaxRipples]Ripple
	Vortices   [MaxVortices]Vortex
	Stars      [MaxStars]Star
	Edges      [MaxEdges]Edge
	Grid       Grid
	Curl       CurlField
	Events     [MaxEvents]Event
	EventCount int
	StarCount  int
	EdgeCount  int

	ConstellationDirty bool
	ShrinesLit         int
	OnShrineBloom      func(slot int, pos Vec2)

	Seed  int64
	Time  float32
	Phase uint8

	nextRipple       int
	resonanceReadyAt float32
	allBloomed       bool
	allBloomedAt     float32
}

// NewWorld builds a deterministic world from seed.
func NewWorld(seed int64) *World {
	w := &World{Seed: seed}
	w.Curl.Init(seed)
	w.Grid.Reset()

	rng := uint64(seed)
	for i := 0; i < BoidCount; i++ {
		sp := SpeciesForIndex(i)
		ang := rand01(&rng) * 2 * math.Pi
		spd := SpeciesSpeedMin[sp] + rand01(&rng)*(SpeciesSpeedMax[sp]-SpeciesSpeedMin[sp])
		w.Boids[i] = Boid{
			Pos: Vec2{
				X: 120 + rand01(&rng)*(WorldWidth-240),
				Y: 120 + rand01(&rng)*(WorldHeight-240),
			},
			Vel: Vec2{
				X: float32(math.Cos(float64(ang))) * spd,
				Y: float32(math.Sin(float64(ang))) * spd,
			},
			Species: sp,
		}
	}
	for i := 0; i < ShrineCount; i++ {
		w.Shrines[i].Pos = Vec2{
			X: 300 + float32(i)*450,
			Y: 500 + float32((i*7)%3)*300,
		}
	}
	return w
}

func nextU64(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	z := *state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func rand01(rng *uint64) float32 {
	return float32(nextU64(rng)>>40) / float32(1<<24)
}
