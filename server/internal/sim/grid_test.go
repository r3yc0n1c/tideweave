package sim

import (
	"testing"
)

func TestGridBruteForceEquivalence(t *testing.T) {
	var xs, ys [BoidCount]float32
	state := uint64(0x9e3779b97f4a7c15)
	next := func() float32 {
		state = state*6364136223846793005 + 1442695040888963407
		return float32((state>>33)%2401) - 0.5
	}

	// Boundary, out-of-bounds, and clustered points.
	boundary := [][2]float32{
		{0, 0}, {2400, 0}, {2400, 1600}, {0, 1600},
		{-500, -320}, {2500, 1700}, {2400, 800}, {800, 1600},
		{79.5, 79.5}, {80, 80}, {159.9, 159.9}, {2399.9, 1599.9},
	}
	for i := range xs {
		if i < len(boundary) {
			xs[i], ys[i] = boundary[i][0], boundary[i][1]
		} else if i < 40 {
			xs[i] = 800 + float32(i%15) + 0.25
			ys[i] = 400 + float32(i%7) + 0.5
		} else {
			xs[i], ys[i] = next(), next()
		}
	}

	var g Grid
	g.Reset()
	for i := int16(0); i < BoidCount; i++ {
		g.Insert(i, xs[i], ys[i])
	}

	const r2 = float32(80 * 80)
	for i := 0; i < BoidCount; i++ {
		var seen [BoidCount]bool
		var got []int16
		g.ForEachNeighbor(xs[i], ys[i], func(id int16) {
			if seen[id] {
				t.Fatalf("duplicate id %d in neighborhood of boid %d", id, i)
			}
			seen[id] = true
			dx := xs[id] - xs[i]
			dy := ys[id] - ys[i]
			if id != int16(i) && dx*dx+dy*dy <= r2 {
				got = append(got, id)
			}
		})

		var want []int16
		for j := 0; j < BoidCount; j++ {
			if j == i {
				continue
			}
			dx := xs[j] - xs[i]
			dy := ys[j] - ys[i]
			if dx*dx+dy*dy <= r2 {
				want = append(want, int16(j))
			}
		}
		if len(got) != len(want) {
			t.Fatalf("boid %d: grid neighbors %v, brute force %v", i, got, want)
		}
		for _, id := range want {
			if !seen[id] {
				t.Fatalf("boid %d: missing neighbor %d from grid", i, id)
			}
		}
	}
}

func TestGridResetCycles(t *testing.T) {
	var g Grid
	for cycle := 0; cycle < 5; cycle++ {
		g.Reset()
		for i := range g.CellHead {
			if g.CellHead[i] != -1 {
				t.Fatalf("cycle %d: stale head at cell %d: %d", cycle, i, g.CellHead[i])
			}
		}
		for i := range g.NextBoid {
			if g.NextBoid[i] != -1 {
				t.Fatalf("cycle %d: stale next at boid %d: %d", cycle, i, g.NextBoid[i])
			}
		}

		var inserted [BoidCount]bool
		for id := int16(0); id < BoidCount; id++ {
			if (int(id)+cycle)%3 == 0 {
				g.Insert(id, float32((int(id)*97+cycle*13)%2400), float32((int(id)*53+cycle*7)%1600))
				inserted[id] = true
			}
		}

		var visited [BoidCount]int
		for cell := int16(0); cell < GridCols*GridRows; cell++ {
			steps := 0
			for id := g.CellHead[cell]; id != -1; id = g.NextBoid[id] {
				if !inserted[id] {
					t.Fatalf("cycle %d: stale id %d in cell %d", cycle, id, cell)
				}
				visited[id]++
				steps++
				if steps > BoidCount {
					t.Fatalf("cycle %d: cycle detected in cell %d", cycle, cell)
				}
			}
		}
		for id, n := range visited {
			want := 0
			if inserted[id] {
				want = 1
			}
			if n != want {
				t.Fatalf("cycle %d: id %d visited %d times, want %d", cycle, id, n, want)
			}
		}
	}
}

var sinkGridID int64

func TestGridNeighborZeroAllocs(t *testing.T) {
	var g Grid
	var xs, ys [BoidCount]float32
	for i := range xs {
		xs[i] = float32((i*173)%2400) + 0.5
		ys[i] = float32((i*251)%1600) + 0.5
	}
	g.Reset()
	for id := int16(0); id < BoidCount; id++ {
		g.Insert(id, xs[id], ys[id])
	}
	var sum int64
	allocs := testing.AllocsPerRun(100, func() {
		sum = 0
		for i := range xs {
			g.ForEachNeighbor(xs[i], ys[i], func(id int16) {
				sum += int64(id)
			})
		}
	})
	if allocs != 0 {
		t.Fatalf("neighborhood callback allocated %v times/run", allocs)
	}
	sinkGridID = sum
}

func BenchmarkGridRebuildAndQuery(b *testing.B) {
	var g Grid
	var xs, ys [BoidCount]float32
	for i := range xs {
		xs[i] = float32((i*173)%2400) + 0.5
		ys[i] = float32((i*251)%1600) + 0.5
	}
	var sum int64
	b.ReportAllocs()
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		g.Reset()
		for id := int16(0); id < BoidCount; id++ {
			g.Insert(id, xs[id], ys[id])
		}
		for i := range xs {
			g.ForEachNeighbor(xs[i], ys[i], func(id int16) {
				sum += int64(id)
			})
		}
	}
	sinkGridID = sum
}
