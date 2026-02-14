package main

import (
	"fmt"
	"math"
)

// CalculateBlackbodyTemperature computes the blackbody temperature for a world
func CalculateBlackbodyTemperature(luminosity float64, orbitalRadius float64) int {
	// B = 278 × (L^0.25) / (R^0.5)
	temp := 278 * math.Pow(luminosity, 0.25) / math.Sqrt(orbitalRadius)
	return int(math.Round(temp))
}

// DetermineWorldType assigns a world type based on size and temperature
func DetermineWorldType(size WorldSize, blackbodyTemp int, starMass float64, systemAge float64) WorldType {
	switch size {
	case SizeTiny:
		if blackbodyTemp <= 140 {
			// Could be Ice or Sulfur (Sulfur only for gas giant moons)
			return TinyIce
		}
		return TinyRock
		
	case SizeSmall:
		if blackbodyTemp <= 80 {
			return SmallHadean
		} else if blackbodyTemp <= 140 {
			return SmallIce
		}
		return SmallRock
		
	case SizeStandard:
		if blackbodyTemp <= 80 {
			return StandardHadean
		} else if blackbodyTemp <= 150 {
			return StandardIce
		} else if blackbodyTemp <= 230 {
			// Ammonia if cool star
			if starMass <= 0.65 {
				return StandardAmmonia
			}
			return StandardIce
		} else if blackbodyTemp <= 240 {
			return StandardIce
		} else if blackbodyTemp <= 320 {
			// Garden or Ocean - depends on age
			if IsGardenWorld(systemAge, false) {
				return StandardGarden
			}
			return StandardOcean
		} else if blackbodyTemp <= 500 {
			return StandardGreenhouse
		}
		return StandardChthonian
		
	case SizeLarge:
		if blackbodyTemp <= 150 {
			return LargeIce
		} else if blackbodyTemp <= 230 {
			// Ammonia if cool star
			if starMass <= 0.65 {
				return LargeAmmonia
			}
			return LargeIce
		} else if blackbodyTemp <= 240 {
			return LargeIce
		} else if blackbodyTemp <= 320 {
			// Garden or Ocean - depends on age (harder for large worlds)
			if IsGardenWorld(systemAge, true) {
				return LargeGarden
			}
			return LargeOcean
		} else if blackbodyTemp <= 500 {
			return LargeGreenhouse
		}
		return LargeChthonian
	}
	
	return TinyRock // default fallback
}

// IsGardenWorld determines if a world should be Garden type based on age
func IsGardenWorld(systemAge float64, isLarge bool) bool {
	// Garden worlds need time for life to evolve
	ageBonus := int(systemAge / 0.5) // +1 per 500 million years
	maxBonus := 10
	if isLarge {
		maxBonus = 5 // Harder for large worlds
	}
	if ageBonus > maxBonus {
		ageBonus = maxBonus
	}
	
	roll := Roll3d() + ageBonus
	return roll >= 18
}

// DetermineAtmosphere assigns an atmosphere type based on world type
func DetermineAtmosphere(worldType WorldType, size WorldSize) AtmosphereType {
	// Simplified atmosphere assignment
	typeStr := string(worldType)
	
	switch {
	case typeStr == "Hadean" || typeStr == "Chthonian":
		return AtmNone
	case typeStr == "Rock":
		if size == SizeSmall {
			return AtmTrace
		}
		return AtmVeryThin
	case typeStr == "Ice":
		if size == SizeTiny || size == SizeSmall {
			return AtmNone
		}
		return AtmThin
	case typeStr == "Sulfur":
		return AtmTrace
	case typeStr == "Ammonia":
		return AtmStandard
	case typeStr == "Garden":
		return AtmStandard
	case typeStr == "Ocean":
		return AtmStandard
	case typeStr == "Greenhouse":
		if size == SizeLarge {
			return AtmVeryDense
		}
		return AtmDense
	}
	
	return AtmNone
}

// DetermineHydrographics assigns water coverage based on world type
func DetermineHydrographics(worldType WorldType) int {
	typeStr := string(worldType)
	
	switch {
	case typeStr == "Ocean":
		return 100
	case typeStr == "Garden":
		// 40-90% typically
		return 40 + Roll1d()*10
	case typeStr == "Ice":
		return 100 // Ice-covered
	case typeStr == "Ammonia":
		return 50 + Roll1d()*10
	case typeStr == "Greenhouse":
		return 0 // Too hot for surface water
	default:
		return 0
	}
}

// CalculateMoons determines how many moons a world has
func CalculateMoons(isGasGiant bool, size WorldSize, orbitalRadius float64) (int, int) {
	// Returns (major moons, moonlets)
	
	if isGasGiant {
		// Gas giants have extensive moon systems
		return CalculateGasGiantMoons(orbitalRadius)
	}
	
	// Terrestrial planets
	return CalculateTerrestrialMoons(size, orbitalRadius)
}

// CalculateGasGiantMoons determines moons for gas giants
func CalculateGasGiantMoons(orbitalRadius float64) (int, int) {
	// Simplified: just roll for major moons
	modifier := 0
	if orbitalRadius < 0.1 {
		return 0, 0 // Too close to star
	} else if orbitalRadius < 0.5 {
		modifier = -5
	} else if orbitalRadius < 0.75 {
		modifier = -4
	} else if orbitalRadius < 1.5 {
		modifier = -1
	}
	
	majorMoons := Roll1dWithModifier(modifier, "gas giant proximity")
	if majorMoons < 0 {
		majorMoons = 0
	}
	
	// Moonlets (simplified)
	moonlets := Roll2d() + modifier
	if moonlets < 0 {
		moonlets = 0
	}
	
	return majorMoons, moonlets
}

// CalculateTerrestrialMoons determines moons for terrestrial planets
func CalculateTerrestrialMoons(size WorldSize, orbitalRadius float64) (int, int) {
	modifier := 0
	
	// Proximity modifiers
	if orbitalRadius < 0.5 {
		return 0, 0 // Too close
	} else if orbitalRadius < 0.75 {
		modifier -= 3
	} else if orbitalRadius < 1.5 {
		modifier -= 1
	}
	
	// Size modifiers
	switch size {
	case SizeTiny:
		modifier -= 2
	case SizeSmall:
		modifier -= 1
	case SizeLarge:
		modifier += 1
	}
	
	majorMoons := Roll1dWithModifier(modifier-4, "terrestrial major moons")
	if majorMoons < 0 {
		majorMoons = 0
	}
	
	moonlets := 0
	if majorMoons == 0 {
		moonlets = Roll1dWithModifier(modifier-2, "terrestrial moonlets")
		if moonlets < 0 {
			moonlets = 0
		}
	}
	
	return majorMoons, moonlets
}

// Roll1dWithModifier rolls 1d with a modifier
func Roll1dWithModifier(modifier int, reason string) int {
	if manualMode && modifier != 0 {
		fmt.Printf("  (Modifier: %+d for %s)\n", modifier, reason)
	}
	
	roll := Roll1d()
	result := roll + modifier
	
	if manualMode && modifier != 0 {
		fmt.Printf("  %d %+d = %d\n", roll, modifier, result)
	} else if !manualMode && modifier != 0 {
		fmt.Printf("  [Rolled 1d%+d: %d %+d = %d (%s)]\n", modifier, roll, modifier, result, reason)
	}
	
	return result
}

// GenerateWorldDetails creates complete details for a world
func GenerateWorldDetails(orbit *PlanetaryOrbit, starMass float64, starLuminosity float64, systemAge float64) {
	if orbit.Contents != "Terrestrial" && orbit.Contents != "Gas Giant" {
		return // Skip empty orbits and asteroid belts
	}
	
	fmt.Printf("  Generating details for %s at %.3f AU\n", orbit.Contents, orbit.Radius)
	
	details := &WorldDetails{}
	
	// Step 25: Calculate blackbody temperature
	details.BlackbodyTemp = CalculateBlackbodyTemperature(starLuminosity, orbit.Radius)
	
	if orbit.Contents == "Terrestrial" {
		// Determine world type
		details.WorldType = DetermineWorldType(orbit.WorldSize, details.BlackbodyTemp, starMass, systemAge)
		
		// Step 26: Determine atmosphere
		details.Atmosphere = DetermineAtmosphere(details.WorldType, orbit.WorldSize)
		
		// Step 27: Determine hydrographics
		details.Hydrographics = DetermineHydrographics(details.WorldType)
		
		// Step 24: Calculate moons
		details.NumMajorMoons, details.NumMoonlets = CalculateMoons(false, orbit.WorldSize, orbit.Radius)
		
		fmt.Printf("    → %s %s, %dK, %s atm, %d%% water\n", 
			orbit.WorldSize, details.WorldType, details.BlackbodyTemp, 
			details.Atmosphere, details.Hydrographics)
	} else {
		// Gas giant
		details.WorldType = "Gas Giant"
		details.Atmosphere = AtmSuperdense
		details.Hydrographics = 0
		
		// Step 24: Calculate moons
		details.NumMajorMoons, details.NumMoonlets = CalculateMoons(true, SizeLarge, orbit.Radius)
		
		fmt.Printf("    → %s Gas Giant, %d major moons, %d moonlets\n",
			orbit.GasGiantSize, details.NumMajorMoons, details.NumMoonlets)
	}
	
	// Store in orbit
	orbit.Details = details
}
