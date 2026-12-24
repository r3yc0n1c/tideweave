package sim

import "math"

const (
	StarKindShrine uint8 = 0
	StarKindRelay  uint8 = 1
)

// RecomputeMST computes the Euclidean MST over Stars[0..StarCount-1] with zero allocations.
func (w *World) RecomputeMST() {
	n := w.StarCount
	if n < 0 {
		n = 0
		w.StarCount = 0
	} else if n > MaxStars {
		n = MaxStars
		w.StarCount = MaxStars
	}
	if n == 0 {
		w.EdgeCount = 0
		return
	}

	var minDist [MaxStars]float32
	var parent [MaxStars]int8
	var inMST [MaxStars]bool
	for i := 0; i < n; i++ {
		minDist[i] = math.MaxFloat32
		parent[i] = -1
	}
	minDist[0] = 0

	edges := 0
	for iter := 0; iter < n; iter++ {
		u := -1
		best := float32(math.MaxFloat32)
		for v := 0; v < n; v++ {
			if !inMST[v] && (u == -1 || minDist[v] < best) {
				u = v
				best = minDist[v]
			}
		}
		if u == -1 {
			break
		}
		inMST[u] = true
		if parent[u] >= 0 {
			w.Edges[edges] = Edge{A: parent[u], B: int8(u)}
			edges++
		}
		ux, uy := w.Stars[u].Pos.X, w.Stars[u].Pos.Y
		for v := 0; v < n; v++ {
			if inMST[v] {
				continue
			}
			dx := ux - w.Stars[v].Pos.X
			dy := uy - w.Stars[v].Pos.Y
			d2 := dx*dx + dy*dy
			if d2 < minDist[v] {
				minDist[v] = d2
				parent[v] = int8(u)
			}
		}
	}
	w.EdgeCount = edges
}

func (w *World) spawnStar(pos Vec2, kind uint8) bool {
	if w.StarCount >= MaxStars {
		return false
	}
	w.Stars[w.StarCount] = Star{Pos: pos, Kind: kind}
	w.StarCount++
	w.ConstellationDirty = true
	w.RecomputeMST()
	return true
}
