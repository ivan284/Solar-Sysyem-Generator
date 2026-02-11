package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// Seed random number generator
	rand.Seed(time.Now().UnixNano())
	
	// Initialize the scanner first (in non-manual mode temporarily)
	InitializeInput(false)
	
	// Choose generation mode
	manual := ChooseMode()
	
	// Now set the actual mode
	manualMode = manual
	
	if manual {
		fmt.Println("\n--- Manual Mode ---")
		fmt.Println("You will be prompted to enter dice roll results.")
		fmt.Println("The program will apply all modifiers automatically.")
		fmt.Println()
	} else {
		fmt.Println("\n--- Random Mode ---")
		fmt.Println("Dice will be rolled automatically.")
		fmt.Println()
	}
	
	// Generate a complete star system
	system := GenerateStarSystem()
	
	// Display the results
	PrintStarSystem(system)
}
