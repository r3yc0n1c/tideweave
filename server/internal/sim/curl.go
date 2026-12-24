package sim

const (
	curlSpatialScale = 0.0018
	curlTimeDrift    = 0.08
	curlEps          = 1e-3
	simplexF2        = 0.3660254037844386  // 0.5*(sqrt(3)-1)
	simplexG2        = 0.21132486540518713 // (3-sqrt(3))/6
)

var simplexGrad = [8][2]float64{
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	{0.7071067811865476, 0.7071067811865476},
	{-0.7071067811865476, 0.7071067811865476},
	{0.7071067811865476, -0.7071067811865476},
	{-0.7071067811865476, -0.7071067811865476},
}

// CurlField is a seeded 2D simplex curl-noise field with inline permutation
// state so World can own it without heap allocation.
type CurlField struct {
	perm [512]uint8
}

func NewCurlField(seed int64) CurlField {
	var c CurlField
	c.Init(seed)
	return c
}

func (c *CurlField) Init(seed int64) {
	var p [256]uint8
	for i := range p {
		p[i] = uint8(i)
	}
	x := uint64(seed)
	for i := 255; i > 0; i-- {
		x += 0x9e3779b97f4a7c15
		z := x
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		j := int(z % uint64(i+1))
		p[i], p[j] = p[j], p[i]
	}
	for i := 0; i < 256; i++ {
		c.perm[i] = p[i]
		c.perm[i+256] = p[i]
	}
}

// Velocity returns the divergence-free curl velocity at (x, y, t).
func (c *CurlField) Velocity(x, y, t float32) (vx, vy float32) {
	fx, fy, ft := float64(x), float64(y), float64(t)
	vx = float32((c.psi(fx, fy+curlEps, ft) - c.psi(fx, fy-curlEps, ft)) / (2 * curlEps))
	vy = float32(-(c.psi(fx+curlEps, fy, ft) - c.psi(fx-curlEps, fy, ft)) / (2 * curlEps))
	return vx, vy
}

func (c *CurlField) psi(x, y, t float64) float64 {
	off := curlTimeDrift * t
	return c.simplex2(x*curlSpatialScale+off, y*curlSpatialScale+off)
}

func (c *CurlField) simplex2(xin, yin float64) float64 {
	s := (xin + yin) * simplexF2
	i := fastFloor(xin + s)
	j := fastFloor(yin + s)
	t := (float64(i) + float64(j)) * simplexG2
	x0 := xin - (float64(i) - t)
	y0 := yin - (float64(j) - t)

	var i1, j1 int
	if x0 > y0 {
		i1, j1 = 1, 0
	} else {
		i1, j1 = 0, 1
	}
	x1 := x0 - float64(i1) + simplexG2
	y1 := y0 - float64(j1) + simplexG2
	x2 := x0 - 1 + 2*simplexG2
	y2 := y0 - 1 + 2*simplexG2

	ii := i & 255
	jj := j & 255
	g0 := c.perm[ii+int(c.perm[jj])] & 7
	g1 := c.perm[ii+i1+int(c.perm[jj+j1])] & 7
	g2 := c.perm[ii+1+int(c.perm[jj+1])] & 7

	var n float64
	if t0 := 0.5 - x0*x0 - y0*y0; t0 > 0 {
		t0 *= t0
		n += t0 * t0 * (simplexGrad[g0][0]*x0 + simplexGrad[g0][1]*y0)
	}
	if t1 := 0.5 - x1*x1 - y1*y1; t1 > 0 {
		t1 *= t1
		n += t1 * t1 * (simplexGrad[g1][0]*x1 + simplexGrad[g1][1]*y1)
	}
	if t2 := 0.5 - x2*x2 - y2*y2; t2 > 0 {
		t2 *= t2
		n += t2 * t2 * (simplexGrad[g2][0]*x2 + simplexGrad[g2][1]*y2)
	}
	return 70 * n
}

func fastFloor(x float64) int {
	if x >= 0 {
		return int(x)
	}
	return int(x) - 1
}
