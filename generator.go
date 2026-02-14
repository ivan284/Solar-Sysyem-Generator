package main

import (
	"fmt"
	"strings"
)

// GenerateStarSystem generates a complete star system
func GenerateStarSystem() StarSystem {
	system := StarSystem{}
	
	// Configuration options
	var inOpenCluster bool
	var hasGardenWorld bool
	
	fmt.Println("=== System Configuration ===")
	
	// Open cluster only asked in manual mode
	if manualMode {
		inOpenCluster = GetYesNoInput("Is this system in an open cluster?")
	} else {
		inOpenCluster = false
	}
	
	// Garden world always asked
	hasGardenWorld = GetYesNoInput("Does this system have a pre-existing Garden world?")
	fmt.Println()
	
	// Step 15: Number of Stars
	fmt.Println("=== Step 15: Number of Stars ===")
	if inOpenCluster {
		fmt.Println("  System is in an open cluster (+3 to roll)")
	}
	system.NumStars = GenerateNumberOfStars(inOpenCluster)
	
	fmt.Printf("\nGenerating %d-star system...\n\n", system.NumStars)
	
	// Step 16: Star Masses
	fmt.Println("=== Step 16: Star Masses ===")
	if hasGardenWorld && !manualMode {
		fmt.Println("  Garden world - using special mass generation")
	}
	primaryMass := GeneratePrimaryMass(hasGardenWorld)
	fmt.Printf("Primary star mass: %.2f solar masses\n\n", primaryMass)
	
	// Step 17: Star System Age
	fmt.Println("=== Step 17: Star System Age ===")
	if hasGardenWorld && !manualMode {
		fmt.Println("  Garden world - using 2d+2 for population")
	}
	age, pop := GenerateStarSystemAge(hasGardenWorld)
	system.Age = age
	
	fmt.Printf("System age: %.2f billion years (%s)\n\n", age, PopulationName(pop))
	
	// Step 18: Stellar Characteristics
	fmt.Println("=== Step 18: Stellar Characteristics ===")
	system.Stars = make([]Star, system.NumStars)
	
	// Primary star
	system.Stars[0] = GenerateStarDetails("A", primaryMass, age)
	fmt.Printf("Star A: %s (%.2f M☉, %.3f L☉)\n", system.Stars[0].SpectralType, primaryMass, system.Stars[0].Luminosity)
	
	// Companion stars
	for i := 1; i < system.NumStars; i++ {
		name := string(rune('A' + i))
		companionMass := GenerateCompanionMass(primaryMass)
		system.Stars[i] = GenerateStarDetails(name, companionMass, age)
		fmt.Printf("Star %s: %s (%.2f M☉, %.3f L☉)\n", name, system.Stars[i].SpectralType, companionMass, system.Stars[i].Luminosity)
	}
	fmt.Println()
	
	// Step 19: Companion Star Orbits
	if system.NumStars > 1 {
		fmt.Println("=== Step 19: Companion Star Orbits ===")
		if hasGardenWorld && !manualMode {
			fmt.Println("  Garden world - orbital separation modifier +4")
		}
		system.CompanionOrbits = make([]CompanionOrbit, 0)
		
		for i := 1; i < system.NumStars; i++ {
			fmt.Printf("\nGenerating orbit for Star %s:\n", system.Stars[i].Name)
			isSecondCompanion := (i == 2)
			orbit := GenerateCompanionOrbit(system.Stars[i].Name, hasGardenWorld, isSecondCompanion)
			
			// Calculate orbital period
			orbit.OrbitalPeriod = CalculateOrbitalPeriod(
				orbit.AverageRadius,
				system.Stars[0].Mass,
				system.Stars[i].Mass,
			)
			
			system.CompanionOrbits = append(system.CompanionOrbits, orbit)
			
			// Check for sub-companions on distant companions
			if CheckDistantCompanion(orbit.Separation) {
				fmt.Printf("  Note: Star %s could have its own sub-companion (not yet implemented)\n", orbit.CompanionName)
			}
		}
		fmt.Println()
	}
	
	// Calculate orbital zones for each star
	system.OrbitalZones = make(map[string]OrbitalZones)
	for i, star := range system.Stars {
		var closestOrbit *CompanionOrbit
		if i < len(system.CompanionOrbits) {
			closestOrbit = &system.CompanionOrbits[i]
		}
		zones := CalculateOrbitalZones(star, closestOrbit)
		system.OrbitalZones[star.Name] = zones
	}
	
	// Steps 20-22: Generate planetary systems
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("PLANETARY SYSTEM GENERATION")
	fmt.Println(strings.Repeat("=", 50))
	
	system.PlanetarySystems = make(map[string]StarPlanetarySystem)
	for _, star := range system.Stars {
		zones := system.OrbitalZones[star.Name]
		planetarySystem := GeneratePlanetarySystem(star, zones, system.Age)
		system.PlanetarySystems[star.Name] = planetarySystem
	}
	
	return system
}

// GenerateNumberOfStars determines how many stars are in the system
func GenerateNumberOfStars(inOpenCluster bool) int {
	modifier := 0
	reason := ""
	if inOpenCluster {
		modifier = 3
		reason = "open cluster"
	}
	
	roll := Roll3dWithModifier(modifier, reason)
	
	switch {
	case roll >= 3 && roll <= 10:
		return 1
	case roll >= 11 && roll <= 15:
		return 2
	default:
		return 3
	}
}

// GenerateStarDetails creates a complete Star with all characteristics
func GenerateStarDetails(name string, mass float64, systemAge float64) Star {
	// Get base stellar characteristics
	data := GetStellarCharacteristics(mass)
	
	// Determine current evolutionary stage and luminosity
	stage, luminosity, isMainSeq := CalculateCurrentEvolution(data, systemAge)
	
	star := Star{
		Name:              name,
		Mass:              mass,
		SpectralType:      data.Type,
		Temperature:       data.Temperature,
		Luminosity:        luminosity,
		LMin:              data.LMin,
		IsMainSequence:    isMainSeq,
		EvolutionaryStage: stage,
	}
	
	return star
}

// PrintStarSystem displays the star system details
func PrintStarSystem(system StarSystem) {
	fmt.Println("\n=== Star System Generated ===")
	fmt.Printf("Age: %.2f billion years\n", system.Age)
	fmt.Printf("Number of Stars: %d\n\n", system.NumStars)
	
	for _, star := range system.Stars {
		fmt.Printf("--- Star %s ---\n", star.Name)
		fmt.Printf("  Mass: %.2f solar masses\n", star.Mass)
		fmt.Printf("  Spectral Type: %s V\n", star.SpectralType)
		fmt.Printf("  Temperature: %d K\n", star.Temperature)
		fmt.Printf("  Luminosity: %.3f solar luminosities\n", star.Luminosity)
		fmt.Printf("  Evolutionary Stage: %s\n", star.EvolutionaryStage)
		
		if !star.IsMainSequence {
			fmt.Printf("  ⚠ This star has evolved beyond the main sequence!\n")
		}
		
		// Display orbital zones
		if zones, ok := system.OrbitalZones[star.Name]; ok {
			fmt.Printf("\n  Orbital Zones:\n")
			fmt.Printf("    Inner Limit: %.3f AU\n", zones.InnerLimitRadius)
			fmt.Printf("    Outer Limit: %.2f AU\n", zones.OuterLimitRadius)
			fmt.Printf("    Snow Line: %.2f AU\n", zones.SnowLine)
			
			if zones.ForbiddenZoneInner > 0 {
				fmt.Printf("    Forbidden Zone: %.2f - %.2f AU\n", 
					zones.ForbiddenZoneInner, zones.ForbiddenZoneOuter)
				
				// Check if forbidden zone affects planet formation
				if zones.ForbiddenZoneInner < zones.OuterLimitRadius {
					fmt.Printf("    ⚠ Companion star limits planetary formation!\n")
				} else {
					fmt.Printf("    ✓ Companion has no effect on planetary formation\n")
				}
			}
		}
		
		fmt.Println()
	}
	
	// Display companion orbits
	if len(system.CompanionOrbits) > 0 {
		fmt.Println("=== Companion Star Orbits ===")
		for _, orbit := range system.CompanionOrbits {
			fmt.Printf("\nStar %s orbit around Star A:\n", orbit.CompanionName)
			fmt.Printf("  Separation: %s\n", orbit.Separation)
			fmt.Printf("  Average Radius: %.2f AU\n", orbit.AverageRadius)
			fmt.Printf("  Eccentricity: %.2f\n", orbit.Eccentricity)
			fmt.Printf("  Minimum Separation: %.2f AU\n", orbit.MinSeparation)
			fmt.Printf("  Maximum Separation: %.2f AU\n", orbit.MaxSeparation)
			fmt.Printf("  Orbital Period: %.1f years\n", orbit.OrbitalPeriod)
		}
		fmt.Println()
	}
	
	// Display planetary systems
	fmt.Println("\n=== Planetary Systems ===")
	for _, star := range system.Stars {
		if planetSys, ok := system.PlanetarySystems[star.Name]; ok {
			fmt.Printf("\nStar %s Planetary System:\n", star.Name)
			fmt.Printf("  Gas Giant Arrangement: %s\n", planetSys.GasGiantArrangement)
			if planetSys.FirstGasGiantRadius > 0 {
				fmt.Printf("  First Gas Giant at: %.3f AU\n", planetSys.FirstGasGiantRadius)
			}
			fmt.Printf("  Total Orbits: %d\n", len(planetSys.Orbits))
			
			// Count world types
			gasGiants := 0
			terrestrials := 0
			asteroidBelts := 0
			empty := 0
			
			for _, orbit := range planetSys.Orbits {
				switch orbit.Contents {
				case "Gas Giant":
					gasGiants++
				case "Terrestrial":
					terrestrials++
				case "Asteroid Belt":
					asteroidBelts++
				case "Empty":
					empty++
				}
			}
			
			fmt.Printf("  Composition: %d gas giants, %d terrestrial planets, %d asteroid belts, %d empty orbits\n",
				gasGiants, terrestrials, asteroidBelts, empty)
			
			fmt.Println("\n  Orbital Structure:")
			// Sort orbits by radius for display
			sortedOrbits := make([]PlanetaryOrbit, len(planetSys.Orbits))
			copy(sortedOrbits, planetSys.Orbits)
			
			// Simple bubble sort by radius
			for i := 0; i < len(sortedOrbits); i++ {
				for j := i + 1; j < len(sortedOrbits); j++ {
					if sortedOrbits[i].Radius > sortedOrbits[j].Radius {
						sortedOrbits[i], sortedOrbits[j] = sortedOrbits[j], sortedOrbits[i]
					}
				}
			}
			
			for idx, orbit := range sortedOrbits {
				description := orbit.Contents
				if orbit.Contents == "Gas Giant" {
					description = fmt.Sprintf("%s Gas Giant", orbit.GasGiantSize)
					if orbit.Details != nil {
						description += fmt.Sprintf(" (%d major moons, %d moonlets)", 
							orbit.Details.NumMajorMoons, orbit.Details.NumMoonlets)
					}
				} else if orbit.Contents == "Terrestrial" {
					if orbit.Details != nil {
						description = fmt.Sprintf("%s %s", orbit.WorldSize, orbit.Details.WorldType)
						description += fmt.Sprintf(" [%dK, %s atm", 
							orbit.Details.BlackbodyTemp, orbit.Details.Atmosphere)
						if orbit.Details.Hydrographics > 0 {
							description += fmt.Sprintf(", %d%% water", orbit.Details.Hydrographics)
						}
						if orbit.Details.NumMajorMoons > 0 || orbit.Details.NumMoonlets > 0 {
							description += fmt.Sprintf(", %d moons", 
								orbit.Details.NumMajorMoons+orbit.Details.NumMoonlets)
						}
						description += "]"
					} else {
						description = fmt.Sprintf("%s Terrestrial", orbit.WorldSize)
					}
				}
				fmt.Printf("    %2d. %.3f AU - %s\n", idx+1, orbit.Radius, description)
			}
		}
	}
}
