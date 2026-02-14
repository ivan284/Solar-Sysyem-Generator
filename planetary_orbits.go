package main

import (
	"fmt"
	"math"
)

// GasGiantArrangement represents the type of gas giant setup
type GasGiantArrangement string

const (
	NoGasGiant         GasGiantArrangement = "No Gas Giant"
	ConventionalGas    GasGiantArrangement = "Conventional Gas Giant"
	EccentricGas       GasGiantArrangement = "Eccentric Gas Giant"
	EpistellarGas      GasGiantArrangement = "Epistellar Gas Giant"
)

// WorldSize represents the size classification of a world
type WorldSize string

const (
	SizeTiny     WorldSize = "Tiny"
	SizeSmall    WorldSize = "Small"
	SizeStandard WorldSize = "Standard"
	SizeLarge    WorldSize = "Large"
)

// GasGiantSize represents the size of a gas giant
type GasGiantSize string

const (
	GasGiantSmall  GasGiantSize = "Small"
	GasGiantMedium GasGiantSize = "Medium"
	GasGiantLarge  GasGiantSize = "Large"
)

// PlanetaryOrbit represents a single orbital slot
type PlanetaryOrbit struct {
	OrbitNumber    int
	Radius         float64 // in AU
	Contents       string  // "Empty", "Gas Giant", "Terrestrial", "Asteroid Belt"
	WorldSize      WorldSize
	GasGiantSize   GasGiantSize
	Details        *WorldDetails // Detailed world properties (Steps 24-27)
}

// StarPlanetarySystem contains all planetary orbits for a star
type StarPlanetarySystem struct {
	StarName            string
	GasGiantArrangement GasGiantArrangement
	FirstGasGiantRadius float64 // in AU (0 if no gas giant)
	Orbits              []PlanetaryOrbit
}

// DetermineGasGiantArrangement rolls for the gas giant arrangement
func DetermineGasGiantArrangement(zones OrbitalZones) GasGiantArrangement {
	// If snow line is in forbidden zone, no gas giant
	if zones.ForbiddenZoneInner > 0 && 
	   zones.SnowLine >= zones.ForbiddenZoneInner && 
	   zones.SnowLine <= zones.ForbiddenZoneOuter {
		fmt.Println("  Snow line in forbidden zone - No Gas Giant")
		return NoGasGiant
	}
	
	roll := Roll3d()
	
	switch {
	case roll <= 10:
		return NoGasGiant
	case roll >= 11 && roll <= 12:
		return ConventionalGas
	case roll >= 13 && roll <= 14:
		return EccentricGas
	default: // 15-18
		return EpistellarGas
	}
}

// PlaceFirstGasGiant determines the orbital radius of the first gas giant
func PlaceFirstGasGiant(arrangement GasGiantArrangement, zones OrbitalZones) float64 {
	switch arrangement {
	case NoGasGiant:
		return 0
		
	case ConventionalGas:
		// Outside snow line: (2d-2) * 0.05 + 1, then multiply by snow line
		roll := Roll2d() - 2
		multiplier := float64(roll)*0.05 + 1.0
		radius := zones.SnowLine * multiplier
		fmt.Printf("  Conventional: %.2f AU (%.2fx snow line)\n", radius, multiplier)
		return radius
		
	case EccentricGas:
		// Between inner limit and snow line: 1d * 0.125, then multiply by snow line
		roll := Roll1d()
		multiplier := float64(roll) * 0.125
		radius := zones.SnowLine * multiplier
		fmt.Printf("  Eccentric: %.2f AU (%.3fx snow line)\n", radius, multiplier)
		return radius
		
	case EpistellarGas:
		// Very close to star: 3d * 0.1, then multiply by inner limit
		roll := Roll3d()
		multiplier := float64(roll) * 0.1
		radius := zones.InnerLimitRadius * multiplier
		fmt.Printf("  Epistellar: %.4f AU (%.1fx inner limit)\n", radius, multiplier)
		return radius
	}
	
	return 0
}

// GenerateOrbitalSpacing generates spacing ratios for planetary orbits
func GenerateOrbitalSpacing() float64 {
	roll := Roll3d()
	
	switch {
	case roll >= 3 && roll <= 4:
		return 1.4
	case roll >= 5 && roll <= 6:
		return 1.5
	case roll >= 7 && roll <= 8:
		return 1.6
	case roll >= 9 && roll <= 12:
		return 1.7
	case roll >= 13 && roll <= 14:
		return 1.8
	case roll >= 15 && roll <= 16:
		return 1.9
	default: // 17-18
		return 2.0
	}
}

// PlacePlanetaryOrbits generates all orbital slots for a star
func PlacePlanetaryOrbits(system StarPlanetarySystem, zones OrbitalZones) []PlanetaryOrbit {
	orbits := []PlanetaryOrbit{}
	
	// Determine starting point
	var startRadius float64
	if system.FirstGasGiantRadius > 0 {
		startRadius = system.FirstGasGiantRadius
		orbits = append(orbits, PlanetaryOrbit{
			OrbitNumber: 0,
			Radius:      startRadius,
			Contents:    "Gas Giant",
		})
	} else {
		// Start from outer limit
		outermost := zones.OuterLimitRadius
		if zones.ForbiddenZoneInner > 0 && zones.ForbiddenZoneInner < outermost {
			outermost = zones.ForbiddenZoneInner
		}
		
		roll := Roll1d()
		divisor := float64(roll)*0.05 + 1.0
		startRadius = outermost / divisor
		orbits = append(orbits, PlanetaryOrbit{
			OrbitNumber: 0,
			Radius:      startRadius,
			Contents:    "Empty",
		})
	}
	
	fmt.Printf("  Starting orbital placement at %.3f AU\n", startRadius)
	
	// Work inward
	currentRadius := startRadius
	nextRadius := currentRadius
	orbitNum := -1
	for {
		ratio := GenerateOrbitalSpacing()
		nextRadius := currentRadius / ratio
		
		// Check minimum spacing of 0.15 AU
		if currentRadius-nextRadius < 0.15 {
			nextRadius = currentRadius - 0.15
		}
		
		// Check if we've hit the inner limit
		if nextRadius < zones.InnerLimitRadius {
			break
		}
		
		// Check forbidden zone
		if zones.ForbiddenZoneInner > 0 && 
		   nextRadius >= zones.ForbiddenZoneInner && 
		   nextRadius <= zones.ForbiddenZoneOuter {
			break
		}
		
		orbits = append(orbits, PlanetaryOrbit{
			OrbitNumber: orbitNum,
			Radius:      nextRadius,
			Contents:    "Empty",
		})
		
		currentRadius = nextRadius
		orbitNum--
	}
	
	// Work outward
	currentRadius = startRadius
	orbitNum = 1
	for {
		ratio := GenerateOrbitalSpacing()
		nextRadius = currentRadius * ratio
		
		// Check if we've hit the outer limit
		if nextRadius > zones.OuterLimitRadius {
			break
		}
		
		// Check forbidden zone
		if zones.ForbiddenZoneInner > 0 && 
		   nextRadius >= zones.ForbiddenZoneInner && 
		   nextRadius <= zones.ForbiddenZoneOuter {
			break
		}
		
		orbits = append(orbits, PlanetaryOrbit{
			OrbitNumber: orbitNum,
			Radius:      nextRadius,
			Contents:    "Empty",
		})
		
		currentRadius = nextRadius
		orbitNum++
	}
	
	return orbits
}

// GeneratePlanetarySystem creates the complete planetary system for a star
func GeneratePlanetarySystem(star Star, zones OrbitalZones, systemAge float64) StarPlanetarySystem {
	system := StarPlanetarySystem{
		StarName: star.Name,
	}
	
	fmt.Printf("\n--- Generating Planetary System for Star %s ---\n", star.Name)
	
	// Step 21: Determine gas giant arrangement
	fmt.Println("\nGas Giant Arrangement:")
	system.GasGiantArrangement = DetermineGasGiantArrangement(zones)
	fmt.Printf("  Arrangement: %s\n", system.GasGiantArrangement)
	
	// Place first gas giant
	if system.GasGiantArrangement != NoGasGiant {
		system.FirstGasGiantRadius = PlaceFirstGasGiant(system.GasGiantArrangement, zones)
	}
	
	// Step 22: Place planetary orbits
	fmt.Println("\nPlacing Planetary Orbits:")
	system.Orbits = PlacePlanetaryOrbits(system, zones)
	
	// Step 23: Place worlds in orbits
	fmt.Println("\nPlacing Worlds (Step 23):")
	PlaceWorlds(&system, zones)
	
	// Steps 24-27: Generate world details
	fmt.Println("\nGenerating World Details (Steps 24-27):")
	for i := range system.Orbits {
		GenerateWorldDetails(&system.Orbits[i], star.Mass, star.Luminosity, systemAge)
	}
	
	fmt.Printf("  Total orbits: %d\n", len(system.Orbits))
	
	return system
}

// PlaceWorlds fills orbits with gas giants, terrestrial planets, and asteroid belts
func PlaceWorlds(system *StarPlanetarySystem, zones OrbitalZones) {
	// Step 23a: Place additional gas giants
	PlaceAdditionalGasGiants(system, zones)
	
	// Step 23b: Fill remaining orbits with terrestrial planets, asteroid belts, etc.
	FillRemainingOrbits(system, zones)
}

// PlaceAdditionalGasGiants adds more gas giants beyond the first
func PlaceAdditionalGasGiants(system *StarPlanetarySystem, zones OrbitalZones) {
	if system.GasGiantArrangement == NoGasGiant {
		return
	}
	
	fmt.Println("  Placing additional gas giants...")
	
	for i := range system.Orbits {
		orbit := &system.Orbits[i]
		
		// Skip already-filled orbits
		if orbit.Contents != "Empty" {
			continue
		}
		
		// Determine target number based on arrangement and position
		var targetNumber int
		insideSnowLine := orbit.Radius < zones.SnowLine
		
		switch system.GasGiantArrangement {
		case ConventionalGas:
			if insideSnowLine {
				continue // No gas giants inside snow line for conventional
			}
			targetNumber = 15
			
		case EccentricGas:
			if insideSnowLine {
				targetNumber = 8
			} else {
				targetNumber = 14
			}
			
		case EpistellarGas:
			if insideSnowLine {
				targetNumber = 6
			} else {
				targetNumber = 14
			}
		}
		
		roll := Roll3d()
		if roll <= targetNumber {
			orbit.Contents = "Gas Giant"
			
			// Determine gas giant size
			sizeModifier := 0
			if insideSnowLine || orbit.Radius <= zones.SnowLine*1.5 {
				sizeModifier = 4
			}
			
			sizeRoll := Roll3dWithModifier(sizeModifier, "inside or near snow line")
			orbit.GasGiantSize = DetermineGasGiantSize(sizeRoll)
		}
	}
}

// DetermineGasGiantSize converts a roll to gas giant size
func DetermineGasGiantSize(roll int) GasGiantSize {
	switch {
	case roll <= 10:
		return GasGiantSmall
	case roll >= 11 && roll <= 16:
		return GasGiantMedium
	default: // 17+
		return GasGiantLarge
	}
}

// FillRemainingOrbits places terrestrial planets and asteroid belts
func FillRemainingOrbits(system *StarPlanetarySystem, zones OrbitalZones) {
	fmt.Println("  Filling remaining orbits...")
	
	for i := range system.Orbits {
		orbit := &system.Orbits[i]
		
		// Skip already-filled orbits
		if orbit.Contents != "Empty" {
			continue
		}
		
		// Calculate modifiers
		modifier := 0
		
		// -6 if adjacent to forbidden zone
		if zones.ForbiddenZoneInner > 0 {
			if math.Abs(orbit.Radius-zones.ForbiddenZoneInner) < 0.5 {
				modifier -= 6
			}
		}
		
		// -6 if next orbit outward has gas giant
		// -3 if next orbit inward has gas giant
		if i < len(system.Orbits)-1 && system.Orbits[i+1].Contents == "Gas Giant" {
			modifier -= 6
		}
		if i > 0 && system.Orbits[i-1].Contents == "Gas Giant" {
			modifier -= 3
		}
		
		// -3 if adjacent to inner or outer limit
		if orbit.Radius < zones.InnerLimitRadius*1.2 || orbit.Radius > zones.OuterLimitRadius*0.8 {
			modifier -= 3
		}
		
		roll := Roll3dWithModifier(modifier, "orbit modifiers")
		
		switch {
		case roll <= 3:
			orbit.Contents = "Empty"
		case roll >= 4 && roll <= 6:
			orbit.Contents = "Asteroid Belt"
		case roll >= 7 && roll <= 8:
			orbit.Contents = "Terrestrial"
			orbit.WorldSize = SizeTiny
		case roll >= 9 && roll <= 11:
			orbit.Contents = "Terrestrial"
			orbit.WorldSize = SizeSmall
		case roll >= 12 && roll <= 15:
			orbit.Contents = "Terrestrial"
			orbit.WorldSize = SizeStandard
		default: // 16+
			orbit.Contents = "Terrestrial"
			orbit.WorldSize = SizeLarge
		}
	}
}
