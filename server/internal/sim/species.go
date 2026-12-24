package sim

// Species identifiers. The species of boid i is fixed by its index.
const (
	SpeciesLanternKoi uint8 = iota
	SpeciesGlassMinnow
	SpeciesElderMoonKoi
	SpeciesPrismSpirit
	SpeciesCount
)

// Species speed clamps in units/second.
var SpeciesSpeedMin = [SpeciesCount]float32{40, 55, 22, 45}
var SpeciesSpeedMax = [SpeciesCount]float32{150, 195, 95, 175}

// SpeciesShrineValue is the capture contribution multiplier per species.
var SpeciesShrineValue = [SpeciesCount]float32{1.0, 1.5, 4.0, 5.0}

// SpeciesMatrix[self][other] is inter-species cohesion (>0) or repulsion (<0).
var SpeciesMatrix = [SpeciesCount][SpeciesCount]float32{
	// Koi   Minnow Elder  Prism
	{0.8, 0.2, 0.2, 0.0}, // Lantern Koi
	{0.5, 0.7, 0.0, 0.0}, // Glass Minnow
	{0.3, 0.0, 0.6, 0.0}, // Elder Moon-Koi
	{2.4, 0.0, 0.0, 0.3}, // Prism Spirit (strongly tracks Lantern Koi)
}

// SpeciesForIndex maps fixed index ranges to species.
func SpeciesForIndex(i int) uint8 {
	switch {
	case i < 65:
		return SpeciesLanternKoi
	case i < 83:
		return SpeciesGlassMinnow
	case i < 95:
		return SpeciesElderMoonKoi
	default:
		return SpeciesPrismSpirit
	}
}
