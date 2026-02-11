package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var scanner *bufio.Scanner
var manualMode bool

// InitializeInput sets up the input scanner and mode
func InitializeInput(manual bool) {
	scanner = bufio.NewScanner(os.Stdin)
	manualMode = manual
}

// GetInput prompts for user input and returns the string
func GetInput(prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

// GetIntInput prompts for an integer input with validation
func GetIntInput(prompt string, min, max int) int {
	for {
		input := GetInput(fmt.Sprintf("%s (%d-%d): ", prompt, min, max))
		val, err := strconv.Atoi(input)
		if err != nil {
			fmt.Printf("Invalid input. Please enter a number between %d and %d.\n", min, max)
			continue
		}
		if val < min || val > max {
			fmt.Printf("Out of range. Please enter a number between %d and %d.\n", min, max)
			continue
		}
		return val
	}
}

// GetFloatInput prompts for a float input with validation
func GetFloatInput(prompt string, min, max float64) float64 {
	for {
		input := GetInput(fmt.Sprintf("%s (%.2f-%.2f): ", prompt, min, max))
		val, err := strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Printf("Invalid input. Please enter a number between %.2f and %.2f.\n", min, max)
			continue
		}
		if val < min || val > max {
			fmt.Printf("Out of range. Please enter a number between %.2f and %.2f.\n", min, max)
			continue
		}
		return val
	}
}

// GetYesNoInput prompts for a yes/no question
func GetYesNoInput(prompt string) bool {
	for {
		input := GetInput(fmt.Sprintf("%s (y/n): ", prompt))
		input = strings.ToLower(input)
		if input == "y" || input == "yes" {
			return true
		}
		if input == "n" || input == "no" {
			return false
		}
		fmt.Println("Please enter 'y' or 'n'.")
	}
}

// RollOrInput either rolls dice or prompts for manual input
func RollOrInput(dice string, min, max int) int {
	if manualMode {
		return GetIntInput(fmt.Sprintf("Enter result for %s roll", dice), min, max)
	}
	
	var result int
	switch dice {
	case "1d":
		result = Roll1d()
	case "2d":
		result = Roll2d()
	case "3d":
		result = Roll3d()
	case "1d-1":
		result = Roll1dMinus1()
	default:
		result = Roll3d()
	}
	
	if manualMode {
		fmt.Printf("Rolled %s: %d\n", dice, result)
	}
	
	return result
}

// ChooseMode asks the user which generation mode to use
func ChooseMode() bool {
	fmt.Println("\n=== GURPS Space Solar System Generator ===")
	fmt.Println("\nGeneration Mode:")
	fmt.Println("1. Random (automatic dice rolls)")
	fmt.Println("2. Manual (enter your own roll results)")
	
	choice := GetIntInput("\nSelect mode", 1, 2)
	return choice == 2
}
