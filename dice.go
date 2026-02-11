package main

import (
	"fmt"
	"math/rand"
)

// Roll3d rolls 3 six-sided dice
func Roll3d() int {
	if manualMode {
		roll := GetIntInput("Enter raw 3d roll", 3, 18)
		return roll
	}
	result := rand.Intn(6) + 1 + rand.Intn(6) + 1 + rand.Intn(6) + 1
	fmt.Printf("  [Rolled 3d: %d]\n", result)
	return result
}

// Roll3dWithModifier rolls 3d and applies a modifier
func Roll3dWithModifier(modifier int, reason string) int {
	if manualMode {
		if modifier != 0 {
			fmt.Printf("  (Modifier: %+d for %s)\n", modifier, reason)
		}
		roll := GetIntInput("Enter raw 3d roll", 3, 18)
		result := roll + modifier
		if modifier != 0 {
			fmt.Printf("  %d %+d = %d\n", roll, modifier, result)
		}
		return result
	}
	roll := rand.Intn(6) + 1 + rand.Intn(6) + 1 + rand.Intn(6) + 1
	result := roll + modifier
	if modifier != 0 {
		fmt.Printf("  [Rolled 3d%+d: %d %+d = %d (%s)]\n", modifier, roll, modifier, result, reason)
	} else {
		fmt.Printf("  [Rolled 3d: %d]\n", result)
	}
	return result
}

// Roll2d rolls 2 six-sided dice
func Roll2d() int {
	if manualMode {
		roll := GetIntInput("Enter raw 2d roll", 2, 12)
		return roll
	}
	result := rand.Intn(6) + 1 + rand.Intn(6) + 1
	fmt.Printf("  [Rolled 2d: %d]\n", result)
	return result
}

// Roll2dWithModifier rolls 2d and applies a modifier
func Roll2dWithModifier(modifier int, reason string) int {
	if manualMode {
		if modifier != 0 {
			fmt.Printf("  (Modifier: %+d for %s)\n", modifier, reason)
		}
		roll := GetIntInput("Enter raw 2d roll", 2, 12)
		result := roll + modifier
		if modifier != 0 {
			fmt.Printf("  %d %+d = %d\n", roll, modifier, result)
		}
		return result
	}
	roll := rand.Intn(6) + 1 + rand.Intn(6) + 1
	result := roll + modifier
	if modifier != 0 {
		fmt.Printf("  [Rolled 2d%+d: %d %+d = %d (%s)]\n", modifier, roll, modifier, result, reason)
	} else {
		fmt.Printf("  [Rolled 2d: %d]\n", result)
	}
	return result
}

// Roll1d rolls 1 six-sided die
func Roll1d() int {
	if manualMode {
		roll := GetIntInput("Enter raw 1d roll", 1, 6)
		return roll
	}
	result := rand.Intn(6) + 1
	fmt.Printf("  [Rolled 1d: %d]\n", result)
	return result
}

// Roll1dMinus1 rolls 1d-1 (ranges from 0 to 5)
func Roll1dMinus1() int {
	if manualMode {
		roll := GetIntInput("Enter raw 1d roll", 1, 6)
		result := roll - 1
		fmt.Printf("  %d - 1 = %d\n", roll, result)
		return result
	}
	result := rand.Intn(6)
	fmt.Printf("  [Rolled 1d-1: %d]\n", result)
	return result
}
