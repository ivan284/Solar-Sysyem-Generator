package main

// StarSystem represents a complete solar system
type StarSystem struct {
	NumStars         int
	Age              float64 // in billions of years
	Stars            []Star
	CompanionOrbits  []CompanionOrbit                // Orbits of companion stars
	OrbitalZones     map[string]OrbitalZones         // Orbital zones for each star (keyed by star name)
	PlanetarySystems map[string]StarPlanetarySystem // Planetary systems for each star (keyed by star name)
}

// Star represents a single star with its characteristics
type Star struct {
	Name              string  // "A", "B", "C", etc.
	Mass              float64 // in solar masses
	SpectralType      string  // e.g., "G2", "M5"
	Temperature       int     // in kelvins
	Luminosity        float64 // in solar luminosities
	LMin              float64 // initial main sequence luminosity
	IsMainSequence    bool
	EvolutionaryStage string // "Main Sequence", "Subgiant", "Giant", "White Dwarf"
}

// Population types for star system age
type Population int

const (
	ExtremePopI Population = iota
	YoungPopI
	IntermediatePopI
	OldPopI
	IntermediatePopII
	ExtremePopII
)

// Age calculation data
type AgeData struct {
	BaseAge float64
	StepA   float64
	StepB   float64
}
