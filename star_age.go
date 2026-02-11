package main

// GetAgeData returns age calculation parameters for a population
func GetAgeData(pop Population) AgeData {
	switch pop {
	case ExtremePopI:
		return AgeData{BaseAge: 0, StepA: 0, StepB: 0}
	case YoungPopI:
		return AgeData{BaseAge: 0.1, StepA: 0.3, StepB: 0.05}
	case IntermediatePopI:
		return AgeData{BaseAge: 2, StepA: 0.6, StepB: 0.1}
	case OldPopI:
		return AgeData{BaseAge: 5.6, StepA: 0.6, StepB: 0.1}
	case IntermediatePopII:
		return AgeData{BaseAge: 8, StepA: 0.6, StepB: 0.1}
	case ExtremePopII:
		return AgeData{BaseAge: 10, StepA: 0.6, StepB: 0.1}
	default:
		return AgeData{BaseAge: 2, StepA: 0.6, StepB: 0.1}
	}
}

// DeterminePopulation determines the population type based on a 3d roll
func DeterminePopulation(roll int) Population {
	switch {
	case roll == 3:
		return ExtremePopI
	case roll >= 4 && roll <= 6:
		return YoungPopI
	case roll >= 7 && roll <= 10:
		return IntermediatePopI
	case roll >= 11 && roll <= 14:
		return OldPopI
	case roll >= 15 && roll <= 17:
		return IntermediatePopII
	case roll >= 18:
		return ExtremePopII
	default:
		return IntermediatePopI
	}
}

// PopulationName returns a human-readable name for the population
func PopulationName(pop Population) string {
	names := map[Population]string{
		ExtremePopI:       "Extreme Population I",
		YoungPopI:         "Young Population I",
		IntermediatePopI:  "Intermediate Population I",
		OldPopI:           "Old Population I",
		IntermediatePopII: "Intermediate Population II",
		ExtremePopII:      "Extreme Population II",
	}
	return names[pop]
}

// GenerateStarSystemAge generates the age for a star system
func GenerateStarSystemAge(hasGardenWorld bool) (float64, Population) {
	var roll int
	if hasGardenWorld {
		roll = Roll2dWithModifier(2, "Garden world")
	} else {
		roll = Roll3d()
	}
	
	pop := DeterminePopulation(roll)
	ageData := GetAgeData(pop)
	
	stepA := Roll1dMinus1()
	stepB := Roll1dMinus1()
	
	age := ageData.BaseAge + (ageData.StepA * float64(stepA)) + (ageData.StepB * float64(stepB))
	
	return age, pop
}
