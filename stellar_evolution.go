package main

// StellarEvolutionData contains all characteristics for a star
type StellarEvolutionData struct {
	Mass        float64
	Type        string
	Temperature int
	LMin        float64
	LMax        float64
	MSpan       float64 // Main sequence span in billions of years
	SSpan       float64 // Subgiant span in billions of years
	GSpan       float64 // Giant span in billions of years
}

// GetStellarEvolutionTable returns the stellar evolution lookup table
func GetStellarEvolutionTable() []StellarEvolutionData {
	return []StellarEvolutionData{
		{0.10, "M7", 3100, 0.0012, 0, 0, 0, 0},
		{0.15, "M6", 3200, 0.0036, 0, 0, 0, 0},
		{0.20, "M5", 3200, 0.0079, 0, 0, 0, 0},
		{0.25, "M4", 3300, 0.015, 0, 0, 0, 0},
		{0.30, "M4", 3300, 0.024, 0, 0, 0, 0},
		{0.35, "M3", 3400, 0.037, 0, 0, 0, 0},
		{0.40, "M2", 3500, 0.054, 0, 0, 0, 0},
		{0.45, "M1", 3600, 0.07, 0.08, 70, 0, 0},
		{0.50, "M0", 3800, 0.09, 0.11, 59, 0, 0},
		{0.55, "K8", 4000, 0.11, 0.15, 50, 0, 0},
		{0.60, "K6", 4200, 0.13, 0.20, 42, 0, 0},
		{0.65, "K5", 4400, 0.15, 0.25, 37, 0, 0},
		{0.70, "K4", 4600, 0.19, 0.35, 30, 0, 0},
		{0.75, "K2", 4900, 0.23, 0.48, 24, 0, 0},
		{0.80, "K0", 5200, 0.28, 0.65, 20, 0, 0},
		{0.85, "G8", 5400, 0.36, 0.84, 17, 0, 0},
		{0.90, "G6", 5500, 0.45, 1.0, 14, 0, 0},
		{0.95, "G4", 5700, 0.56, 1.3, 12, 1.8, 1.1},
		{1.00, "G2", 5800, 0.68, 1.6, 10, 1.6, 1.0},
		{1.05, "G1", 5900, 0.87, 1.9, 8.8, 1.4, 0.8},
		{1.10, "G0", 6000, 1.1, 2.2, 7.7, 1.2, 0.7},
		{1.15, "F9", 6100, 1.4, 2.6, 6.7, 1.0, 0.6},
		{1.20, "F8", 6300, 1.7, 3.0, 5.9, 0.9, 0.6},
		{1.25, "F7", 6400, 2.1, 3.5, 5.2, 0.8, 0.5},
		{1.30, "F6", 6500, 2.5, 3.9, 4.6, 0.7, 0.4},
		{1.35, "F5", 6600, 3.1, 4.5, 4.1, 0.6, 0.4},
		{1.40, "F4", 6700, 3.7, 5.1, 3.7, 0.6, 0.4},
		{1.45, "F3", 6900, 4.3, 5.7, 3.3, 0.5, 0.3},
		{1.50, "F2", 7000, 5.1, 6.5, 3.0, 0.5, 0.3},
		{1.60, "F0", 7300, 6.7, 8.2, 2.5, 0.4, 0.2},
		{1.70, "A9", 7500, 8.6, 10, 2.1, 0.3, 0.2},
		{1.80, "A7", 7800, 11, 13, 1.8, 0.3, 0.2},
		{1.90, "A6", 8000, 13, 16, 1.5, 0.2, 0.1},
		{2.00, "A5", 8200, 16, 20, 1.3, 0.2, 0.1},
	}
}

// GetStellarCharacteristics returns characteristics for a given mass, interpolating if needed
func GetStellarCharacteristics(mass float64) StellarEvolutionData {
	table := GetStellarEvolutionTable()
	
	// Find exact match or interpolate
	for i, entry := range table {
		if entry.Mass == mass {
			return entry
		}
		if entry.Mass > mass && i > 0 {
			// Interpolate between this and previous entry
			prev := table[i-1]
			ratio := (mass - prev.Mass) / (entry.Mass - prev.Mass)
			
			return StellarEvolutionData{
				Mass:        mass,
				Type:        prev.Type, // Use lower type
				Temperature: prev.Temperature + int(float64(entry.Temperature-prev.Temperature)*ratio),
				LMin:        prev.LMin + (entry.LMin-prev.LMin)*ratio,
				LMax:        prev.LMax + (entry.LMax-prev.LMax)*ratio,
				MSpan:       prev.MSpan + (entry.MSpan-prev.MSpan)*ratio,
				SSpan:       prev.SSpan + (entry.SSpan-prev.SSpan)*ratio,
				GSpan:       prev.GSpan + (entry.GSpan-prev.GSpan)*ratio,
			}
		}
	}
	
	// If mass is higher than table, return last entry
	return table[len(table)-1]
}

// CalculateCurrentEvolution determines the star's current evolutionary stage
func CalculateCurrentEvolution(data StellarEvolutionData, age float64) (string, float64, bool) {
	// Check if still in main sequence
	if age < data.MSpan {
		// Current luminosity increases from LMin toward LMax
		progress := age / data.MSpan
		currentLuminosity := data.LMin + (data.LMax-data.LMin)*progress
		return "Main Sequence", currentLuminosity, true
	}
	
	// Check if in subgiant phase
	ageAfterMain := age - data.MSpan
	if data.SSpan > 0 && ageAfterMain < data.SSpan {
		return "Subgiant", data.LMax * 1.5, false
	}
	
	// Check if in giant phase
	ageAfterSubgiant := ageAfterMain - data.SSpan
	if data.GSpan > 0 && ageAfterSubgiant < data.GSpan {
		return "Giant", data.LMax * 25, false
	}
	
	// Star has died - became white dwarf
	return "White Dwarf", 0.001, false
}
