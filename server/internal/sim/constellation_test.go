package sim

import (
	"math"
	"sort"
	"testing"
)

type testEdge struct {
	a, b int
	w    float64
}

func kruskalWeight(stars []Vec2) float64 {
	var edges []testEdge
	for i := 0; i < len(stars); i++ {
		for j := i + 1; j < len(stars); j++ {
			dx := float64(stars[i].X - stars[j].X)
			dy := float64(stars[i].Y - stars[j].Y)
			edges = append(edges, testEdge{i, j, math.Hypot(dx, dy)})
		}
	}
	sort.Slice(edges, func(i, j int) bool { return edges[i].w < edges[j].w })
	parent := make([]int, len(stars))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	total := 0.0
	used := 0
	for _, e := range edges {
		ra, rb := find(e.a), find(e.b)
		if ra == rb {
			continue
		}
		parent[ra] = rb
		total += e.w
		used++
		if used == len(stars)-1 {
			break
		}
	}
	return total
}

func TestPrimMSTConnectedAcyclicAndMinimumWeight(t *testing.T) {
	cases := []struct {
		name  string
		stars []Vec2
	}{
		{"two", []Vec2{{X: 10, Y: 10}, {X: 30, Y: 10}}},
		{"square", []Vec2{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}},
		{"irregular", []Vec2{{X: 20, Y: 20}, {X: 80, Y: 30}, {X: 45, Y: 95}, {X: 160, Y: 40}, {X: 130, Y: 120}, {X: 210, Y: 90}, {X: 65, Y: 150}}},
		{"collinear", []Vec2{{X: 0, Y: 5}, {X: 50, Y: 5}, {X: 100, Y: 5}, {X: 150, Y: 5}}},
		{"collision-safe", []Vec2{{X: 100, Y: 100}, {X: 100, Y: 100}, {X: 150, Y: 100}, {X: 200, Y: 100}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWorld(20)
			w.StarCount = len(tc.stars)
			for i, p := range tc.stars {
				w.Stars[i] = Star{Pos: p}
			}
			w.RecomputeMST()
			if w.EdgeCount != len(tc.stars)-1 {
				t.Fatalf("edge count = %d, want %d", w.EdgeCount, len(tc.stars)-1)
			}
			parent := make([]int, len(tc.stars))
			for i := range parent {
				parent[i] = i
			}
			var find func(int) int
			find = func(x int) int {
				for parent[x] != x {
					parent[x] = parent[parent[x]]
					x = parent[x]
				}
				return x
			}
			total := 0.0
			for i := 0; i < w.EdgeCount; i++ {
				a, b := int(w.Edges[i].A), int(w.Edges[i].B)
				if a < 0 || a >= len(tc.stars) || b < 0 || b >= len(tc.stars) || a == b {
					t.Fatalf("edge %d invalid: %d-%d", i, a, b)
				}
				ra, rb := find(a), find(b)
				if ra == rb {
					t.Fatalf("edge %d (%d-%d) creates cycle", i, a, b)
				}
				parent[ra] = rb
				dx := float64(tc.stars[a].X - tc.stars[b].X)
				dy := float64(tc.stars[a].Y - tc.stars[b].Y)
				total += math.Hypot(dx, dy)
			}
			root := find(0)
			for i := 1; i < len(tc.stars); i++ {
				if find(i) != root {
					t.Fatalf("MST not connected: vertex %d separate", i)
				}
			}
			want := kruskalWeight(tc.stars)
			if math.Abs(total-want) > 1e-3 {
				t.Fatalf("MST weight = %f, want minimum %f", total, want)
			}
		})
	}
}

func TestConstellationCapAt32AndDirtyOnlyOnStarCountChange(t *testing.T) {
	w := NewWorld(21)
	for i := 0; i < MaxStars+8; i++ {
		w.spawnStar(Vec2{X: float32(80 + i*47%2000), Y: float32(90 + i*71%1300)}, uint8(i%2))
	}
	if w.StarCount != MaxStars {
		t.Fatalf("star count = %d, want cap %d", w.StarCount, MaxStars)
	}
	if w.EdgeCount != MaxStars-1 {
		t.Fatalf("edge count = %d, want %d", w.EdgeCount, MaxStars-1)
	}
	if !w.ConstellationDirty {
		t.Fatal("constellation dirty not set when stars were appended")
	}
	w.ConstellationDirty = false
	before := w.Edges
	if w.spawnStar(Vec2{X: 1234, Y: 567}, StarKindRelay) {
		t.Fatal("spawnStar succeeded beyond MaxStars cap")
	}
	if w.ConstellationDirty {
		t.Fatal("constellation dirty set when star count did not change")
	}
	if w.StarCount != MaxStars || w.Edges != before {
		t.Fatal("capped star append mutated constellation")
	}
}

func TestPrimMSTZeroAllocs(t *testing.T) {
	w := NewWorld(22)
	w.StarCount = MaxStars
	for i := 0; i < MaxStars; i++ {
		w.Stars[i].Pos = Vec2{X: float32(100 + (i*317)%2200), Y: float32(100 + (i*193)%1400)}
	}
	w.RecomputeMST()
	allocs := testing.AllocsPerRun(100, func() { w.RecomputeMST() })
	if allocs != 0 {
		t.Fatalf("MST recompute allocated %v times/run, want 0", allocs)
	}
}
