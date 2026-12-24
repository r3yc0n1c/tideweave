package sim

const (
	curlScale  = 0.0018
	curlEps    = 1e-3
	curlWeight = 8000.0

	simplexF2 = 0.3660254037844386  // 0.5*(sqrt(3)-1)
	simplexG2 = 0.21132486540518713 // (3-sqrt(3))/6
)

var grad2 = [12][2]float64{
	{1, 1}, {-1, 1}, {1, -1}, {-1, -1},
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	{0.7071067811865476, 0.7071067811865476},
	{-0.7071067811865476, 0.7071067811865476},
	{0.7071067811865476, -0.7071067811865476},
	{-0.7071067811865476, -0.7071067811865476},
}

func (c *CurlField) initPerm() {
	var p [256]uint8
	for i := range p {
		p[i] = uint8(i)
	}
	rng := uint64(c.Seed)
	for i := 255; i > 0; i-- {
		j := int(nextU64(&rng) % uint64(i+1))
		p[i], p[j] = p[j], p[i]
	}
	for i := 0; i < len(c.Perm); i++ {
		c.Perm[i] = p[i&255]
	}
	c.init = true
}

func fastFloor(x float64) int32 {
	if x >= 0 {
		return int32(x)
	}
	return int32(x) - 1
}

// simplex2 evaluates seeded 2D simplex noise in roughly [-1, 1].
func (c *CurlField) simplex2(x, y float64) float64 {
	s := (x + y) * simplexF2
	i := fastFloor(x + s)
	j := fastFloor(y + s)
	t := float64(i+j) * simplexG2
	x0 := x - (float64(i) - t)
	y0 := y - (float64(j) - t)

	var i1, j1 int32
	if x0 > y0 {
		i1, j1 = 1, 0
	} else {
		i1, j1 = 0, 1
	}
	x1 := x0 - float64(i1) + simplexG2
	y1 := y0 - float64(j1) + simplexG2
	x2 := x0 - 1 + 2*simplexG2
	y2 := y0 - 1 + 2*simplexG2

	ii := int(i & 255)
	jj := int(j & 255)
	gi0 := int(c.Perm[ii+int(c.Perm[jj])]) % 12
	gi1 := int(c.Perm[ii+int(i1)+int(c.Perm[jj+int(j1)])]) % 12
	gi2 := int(c.Perm[ii+1+int(c.Perm[jj+1])]) % 12

	var n0, n1, n2 float64
	if t0 := 0.5 - x0*x0 - y0*y0; t0 > 0 {
		t0 *= t0
		g := &grad2[gi0]
		n0 = t0 * t0 * (g[0]*x0 + g[1]*y0)
	}
	if t1 := 0.5 - x1*x1 - y1*y1; t1 > 0 {
		t1 *= t1
		g := &grad2[gi1]
		n1 = t1 * t1 * (g[0]*x1 + g[1]*y1)
	}
	if t2 := 0.5 - x2*x2 - y2*y2; t2 > 0 {
		t2 *= t2
		g := &grad2[gi2]
		n2 = t2 * t2 * (g[0]*x2 + g[1]*y2)
	}
	return 70 * (n0 + n1 + n2)
}

// Velocity returns the divergence-free curl flow at (x, y, t) in units/second.
func (c *CurlField) Velocity(x, y, t float32) Vec2 {
	if !c.init {
		c.initPerm()
	}
	xf, yf, tf := float64(x), float64(y), float64(t)
	px := c.potential(xf+curlEps, yf, tf) - c.potential(xf-curlEps, yf, tf)
	py := c.potential(xf, yf+curlEps, tf) - c.potential(xf, yf-curlEps, tf)
	return Vec2{
		X: float32(py / (2 * curlEps) * curlWeight),
		Y: float32(-px / (2 * curlEps) * curlWeight),
	}
}

func (c *CurlField) potential(x, y, t float64) float64 {
	return c.simplex2(x*curlScale+0.08*t, y*curlScale-0.08*t)
}
