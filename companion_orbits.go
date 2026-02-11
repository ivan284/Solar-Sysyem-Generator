package main

import (
	"math"
	"strings"
)

// CompanionOrbit represents the orbital parameters of a companion star
type CompanionOrbit struct {
	CompanionName     string
	Separation        string  // "Very Close", "Close", "Moderate", "Wide", "Distant"
	AverageRadius     float64 // in AU
	Eccentricity      float64
	MinSeparation     float64 // in AU
	MaxSeparation     float64 // in AU
	OrbitalPeriod     float64 // in years (optional calculation)
}

// OrbitalZones contains the orbital limits for a star
type OrbitalZones struct {
	InnerLimitRadius float64 // in AU
	OuterLimitRadius float64 // in AU
	SnowLine         float64 // in AU
	ForbiddenZoneInner float64 // in AU (0 if no companion)
	ForbiddenZoneOuter float64 // in AU (0 if no companion)
}

// GenerateCompanionOrbit generates orbital parameters for a companion star
func GenerateCompanionOrbit(companionName string, hasGardenWorld bool, isSecondCompanion bool) CompanionOrbit {
	orbit := CompanionOrbit{
		CompanionName: companionName,
	}
	
	// Roll for separation
	modifier := 0
	reasons := []string{}
	if hasGardenWorld {
		modifier += 4
		reasons = append(reasons, "Garden world")
	}
	if isSecondCompanion {
		modifier += 6
		reasons = append(reasons, "second companion")
	}
	
	reason := ""
	if len(reasons) > 0 {
		reason = "for " + strings.Join(reasons, " and ")
	}
	
	separationRoll := Roll3dWithModifier(modifier, reason)
	separation, radiusMultiplier := DetermineSeparation(separationRoll)
	orbit.Separation = separation
	
	// Calculate average orbital radius
	radiusRoll := Roll2d()
	orbit.AverageRadius = float64(radiusRoll) * radiusMultiplier
	
	// Calculate eccentricity
	eccModifier := 0
	eccReason := ""
	switch orbit.Separation {
	case "Very Close":
		eccModifier = -6
		eccReason = "Very Close separation"
	case "Close":
		eccModifier = -4
		eccReason = "Close separation"
	case "Moderate":
		eccModifier = -2
		eccReason = "Moderate separation"
	}
	
	eccentricityRoll := Roll3dWithModifier(eccModifier, eccReason)
	orbit.Eccentricity = DetermineEccentricity(eccentricityRoll)
	
	// Calculate min and max separation
	orbit.MinSeparation = (1 - orbit.Eccentricity) * orbit.AverageRadius
	orbit.MaxSeparation = (1 + orbit.Eccentricity) * orbit.AverageRadius
	
	return orbit
}

// DetermineSeparation converts a 3d roll to separation category and radius multiplier
func DetermineSeparation(roll int) (string, float64) {
	switch {
	case roll <= 6:
		return "Very Close", 0.05
	case roll >= 7 && roll <= 9:
		return "Close", 0.5
	case roll >= 10 && roll <= 11:
		return "Moderate", 2.0
	case roll >= 12 && roll <= 14:
		return "Wide", 10.0
	default: // 15 or more
		return "Distant", 50.0
	}
}

// DetermineEccentricity converts a 3d roll to orbital eccentricity
func DetermineEccentricity(roll int) float64 {
	switch {
	case roll <= 3:
		return 0.0
	case roll == 4:
		return 0.1
	case roll == 5:
		return 0.2
	case roll == 6:
		return 0.3
	case roll >= 7 && roll <= 8:
		return 0.4
	case roll >= 9 && roll <= 11:
		return 0.5
	case roll >= 12 && roll <= 13:
		return 0.6
	case roll >= 14 && roll <= 15:
		return 0.7
	case roll == 16:
		return 0.8
	case roll == 17:
		return 0.9
	default: // 18 or more
		return 0.95
	}
}

// CalculateOrbitalPeriod calculates the orbital period using Kepler's third law
// Period in years, radius in AU, total mass in solar masses
func CalculateOrbitalPeriod(radius float64, primaryMass float64, companionMass float64) float64 {
	totalMass := primaryMass + companionMass
	// P^2 = a^3 / M (in units where G=1, masses in solar masses, distance in AU, time in years)
	period := math.Sqrt(math.Pow(radius, 3) / totalMass)
	return period
}

// CalculateOrbitalZones computes the orbital limits for a star
func CalculateOrbitalZones(star Star, closestCompanionOrbit *CompanionOrbit) OrbitalZones {
	zones := OrbitalZones{}
	
	// Inner limit radius - use the larger of two formulas
	innerLimit1 := 0.1 * star.Mass
	innerLimit2 := 0.01 * math.Sqrt(star.Luminosity)
	zones.InnerLimitRadius = math.Max(innerLimit1, innerLimit2)
	
	// Outer limit radius
	zones.OuterLimitRadius = 40.0 * star.Mass
	
	// Snow line (use L-Min, which we need to add to Star struct)
	// For now, using current luminosity as approximation
	zones.SnowLine = 4.85 * math.Sqrt(star.Luminosity)
	
	// Forbidden zones (if there's a companion)
	if closestCompanionOrbit != nil {
		zones.ForbiddenZoneInner = closestCompanionOrbit.MinSeparation / 3.0
		zones.ForbiddenZoneOuter = closestCompanionOrbit.MaxSeparation * 3.0
	}
	
	return zones
}

// CheckDistantCompanion checks if a distant companion has its own subcompanion
func CheckDistantCompanion(separation string) bool {
	if separation == "Distant" {
		return Roll3d() >= 11
	}
	return false
}
