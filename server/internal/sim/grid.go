package sim

import "math"

const (
	WorldWidth  = 2400.0
	WorldHeight = 1600.0
	CellSize    = 80.0
	GridCols    = 30
	GridRows    = 20
	BoidCount   = 100
)

// Grid is an intrusive flat-array spatial hash over the fixed world bounds.
type Grid struct {
	CellHead [GridCols * GridRows]int16
	NextBoid [BoidCount]int16
}

// Reset clears all bucket heads and intrusive links.
func (g *Grid) Reset() {
	for i := range g.CellHead {
		g.CellHead[i] = -1
	}
	for i := range g.NextBoid {
		g.NextBoid[i] = -1
	}
}

// Insert prepends id into the cell containing (x, y), clamping to grid bounds.
func (g *Grid) Insert(id int16, x, y float32) {
	cx := gridCoord(x, GridCols-1)
	cy := gridCoord(y, GridRows-1)
	cell := cy*GridCols + cx
	g.NextBoid[id] = g.CellHead[cell]
	g.CellHead[cell] = id
}

// ForEachNeighbor visits boid ids in the clamped 3x3 cell neighborhood of (x, y).
func (g *Grid) ForEachNeighbor(x, y float32, fn func(id int16)) {
	cx := gridCoord(x, GridCols-1)
	cy := gridCoord(y, GridRows-1)
	x0, x1 := cx-1, cx+1
	if x0 < 0 {
		x0 = 0
	}
	if x1 >= GridCols {
		x1 = GridCols - 1
	}
	y0, y1 := cy-1, cy+1
	if y0 < 0 {
		y0 = 0
	}
	if y1 >= GridRows {
		y1 = GridRows - 1
	}
	for ny := y0; ny <= y1; ny++ {
		base := ny * GridCols
		for nx := x0; nx <= x1; nx++ {
			for id := g.CellHead[base+nx]; id != -1; id = g.NextBoid[id] {
				fn(id)
			}
		}
	}
}

func gridCoord(v float32, max int) int {
	idx := int(math.Floor(float64(v / CellSize)))
	if idx < 0 {
		return 0
	}
	if idx > max {
		return max
	}
	return idx
}
