package main

import (
	"fmt"
)

// StellarMassEntry represents an entry in the stellar mass table
type StellarMassEntry struct {
	FirstRoll  int
	SecondRoll []int // range of valid second rolls
	Mass       float64
}

// GetStellarMassTable returns the stellar mass lookup table
func GetStellarMassTable() []StellarMassEntry {
	return []StellarMassEntry{
		{3, []int{3, 10}, 2.00},
		{3, []int{11, 18}, 1.90},
		{4, []int{3, 8}, 1.80},
		{4, []int{9, 11}, 1.70},
		{4, []int{12, 18}, 1.60},
		{5, []int{3, 7}, 1.50},
		{5, []int{8, 10}, 1.45},
		{5, []int{11, 12}, 1.40},
		{5, []int{13, 18}, 1.35},
		{6, []int{3, 7}, 1.30},
		{6, []int{8, 9}, 1.25},
		{6, []int{10, 10}, 1.20},
		{6, []int{11, 12}, 1.15},
		{6, []int{13, 18}, 1.10},
		{7, []int{3, 7}, 1.05},
		{7, []int{8, 9}, 1.00},
		{7, []int{10, 10}, 0.95},
		{7, []int{11, 12}, 0.90},
		{7, []int{13, 18}, 0.85},
		{8, []int{3, 7}, 0.80},
		{8, []int{8, 9}, 0.75},
		{8, []int{10, 10}, 0.70},
		{8, []int{11, 12}, 0.65},
		{8, []int{13, 18}, 0.60},
		{9, []int{3, 8}, 0.55},
		{9, []int{9, 11}, 0.50},
		{9, []int{12, 18}, 0.45},
		{10, []int{3, 8}, 0.40},
		{10, []int{9, 11}, 0.35},
		{10, []int{12, 18}, 0.30},
		{11, []int{3, 18}, 0.25},
		{12, []int{3, 18}, 0.20},
		{13, []int{3, 18}, 0.15},
		{14, []int{3, 18}, 0.10},
	}
}

// LookupStellarMass finds the mass given first and second roll results
func LookupStellarMass(firstRoll, secondRoll int) float64 {
	table := GetStellarMassTable()
	for _, entry := range table {
		if entry.FirstRoll == firstRoll {
			if secondRoll >= entry.SecondRoll[0] && secondRoll <= entry.SecondRoll[1] {
				return entry.Mass
			}
		}
	}
	return 0.10 // default minimum
}

// GeneratePrimaryMass generates the mass for the primary star
func GeneratePrimaryMass(hasGardenWorld bool) float64 {
	var firstRoll int
	
	if hasGardenWorld {
		// Special handling for systems with Garden worlds
		if manualMode {
			fmt.Println("  Garden world detected - using special 1d roll for first table lookup")
		}
		d := Roll1d()
		switch {
		case d == 1:
			firstRoll = 5
		case d == 2:
			firstRoll = 6
		case d >= 3 && d <= 4:
			firstRoll = 7
		default:
			firstRoll = 8
		}
		if manualMode {
			fmt.Printf("  1d=%d translates to first roll of %d\n", d, firstRoll)
		}
	} else {
		firstRoll = Roll3d()
	}
	
	secondRoll := Roll3d()
	mass := LookupStellarMass(firstRoll, secondRoll)
	if manualMode {
		fmt.Printf("  Looked up mass: %.2f solar masses\n", mass)
	}
	return mass
}

// GenerateCompanionMass generates a companion star's mass based on primary
func GenerateCompanionMass(primaryMass float64) float64 {
	steps := Roll1dMinus1()
	
	if steps == 0 {
		// Same mass as primary
		return primaryMass
	}
	
	// Find the primary's index in the table
	table := GetStellarMassTable()
	primaryIndex := -1
	for i, entry := range table {
		if entry.Mass == primaryMass {
			primaryIndex = i
			break
		}
	}
	
	if primaryIndex == -1 {
		// If exact match not found, find closest
		for i, entry := range table {
			if entry.Mass <= primaryMass {
				primaryIndex = i
				break
			}
		}
	}
	
	// Roll dice to determine how many steps down
	totalSteps := 0
	for i := 0; i < steps; i++ {
		totalSteps += Roll1d()
	}
	
	// Count down in the table
	newIndex := primaryIndex + totalSteps
	if newIndex >= len(table) {
		newIndex = len(table) - 1
	}
	
	return table[newIndex].Mass
}
