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

// WorldType represents the specific subtype of a world
type WorldType string

const (
	// Tiny worlds
	TinyIce    WorldType = "Ice"
	TinySulfur WorldType = "Sulfur"
	TinyRock   WorldType = "Rock"
	
	// Small worlds
	SmallHadean WorldType = "Hadean"
	SmallIce    WorldType = "Ice"
	SmallRock   WorldType = "Rock"
	
	// Standard worlds
	StandardHadean     WorldType = "Hadean"
	StandardIce        WorldType = "Ice"
	StandardAmmonia    WorldType = "Ammonia"
	StandardGarden     WorldType = "Garden"
	StandardOcean      WorldType = "Ocean"
	StandardGreenhouse WorldType = "Greenhouse"
	StandardChthonian  WorldType = "Chthonian"
	
	// Large worlds
	LargeIce        WorldType = "Ice"
	LargeAmmonia    WorldType = "Ammonia"
	LargeGarden     WorldType = "Garden"
	LargeOcean      WorldType = "Ocean"
	LargeGreenhouse WorldType = "Greenhouse"
	LargeChthonian  WorldType = "Chthonian"
)

// AtmosphereType represents atmospheric composition
type AtmosphereType string

const (
	AtmNone       AtmosphereType = "None"
	AtmTrace      AtmosphereType = "Trace"
	AtmVeryThin   AtmosphereType = "Very Thin"
	AtmThin       AtmosphereType = "Thin"
	AtmStandard   AtmosphereType = "Standard"
	AtmDense      AtmosphereType = "Dense"
	AtmVeryDense  AtmosphereType = "Very Dense"
	AtmSuperdense AtmosphereType = "Superdense"
)

// WorldDetails contains detailed properties of a world
type WorldDetails struct {
	BlackbodyTemp   int            // in Kelvins
	WorldType       WorldType
	Atmosphere      AtmosphereType
	Hydrographics   int // percentage 0-100
	NumMajorMoons   int
	NumMoonlets     int
}
