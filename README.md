# GURPS Space Solar System Generator

A Go program that generates star systems following the rules from **GURPS Space** (Chapters 4 & 5).

## Current Features

This prototype currently implements:

- **Interactive Mode Selection** - Choose between random or manual dice entry
- **Step 15**: Number of Stars (single, binary, or trinary systems)
- **Step 16**: Star Masses (primary and companion stars)
- **Step 17**: Star System Age (with population types)
- **Step 18**: Stellar Characteristics (spectral type, temperature, luminosity)
- **Step 19**: Companion Star Orbits (separation, eccentricity, orbital periods)
- Evolutionary stage determination (Main Sequence, Subgiant, Giant, White Dwarf)
- Orbital zones calculation (inner/outer limits, snow line, forbidden zones)
- Clear step-by-step output showing generation progress

## Installation

Make sure you have Go installed (1.16 or later):

```bash
go version
```

If not installed, download from: https://go.dev/dl/

## Usage

1. Download all the `.go` files to a directory
2. Run the generator:

```bash
go run .
```

Or build an executable:

```bash
go build -o gurps-generator
./gurps-generator
```

### Generation Modes

When you run the generator, you'll be prompted to choose a mode:

**1. Random Mode (Automatic)**
- All dice rolls are generated automatically
- Fastest way to generate a system
- Great for quick generation or randomization
- Shows the dice results and applied modifiers

**2. Manual Mode (Interactive)**
- You enter only the **raw dice roll results** (what you actually rolled)
- The program automatically applies all modifiers and shows the math
- Perfect for rolling physical dice alongside the program
- Great for following along with the GURPS Space book

Example manual mode session:
```
=== Step 19: Companion Star Orbits ===

Generating orbit for Star B:
  (Modifier: +4 for Garden world)
Enter raw 3d roll (3-18): 11
  11 +4 = 15

Enter raw 2d roll (2-12): 7

  (Modifier: -2 for Moderate separation)
Enter raw 3d roll (3-18): 10
  10 -2 = 8
```

The program handles all the modifiers from the GURPS rules - you just enter what you rolled!

## Example Output

```
=== GURPS Space Solar System Generator ===

Generating 2-star system...
System age: 3.20 billion years (Intermediate Population I)

=== Star System Generated ===
Age: 3.20 billion years
Number of Stars: 2

--- Star A ---
  Mass: 0.90 solar masses
  Spectral Type: G6 V
  Temperature: 5500 K
  Luminosity: 0.573 solar luminosities
  Evolutionary Stage: Main Sequence

  Orbital Zones:
    Inner Limit: 0.090 AU
    Outer Limit: 36.00 AU
    Snow Line: 3.18 AU
    Forbidden Zone: 46.67 - 560.00 AU
    ✓ Companion has no effect on planetary formation

--- Star B ---
  Mass: 0.20 solar masses
  Spectral Type: M5 V
  Temperature: 3200 K
  Luminosity: 0.008 solar luminosities
  Evolutionary Stage: Main Sequence

  Orbital Zones:
    Inner Limit: 0.020 AU
    Outer Limit: 8.00 AU
    Snow Line: 0.43 AU

=== Companion Star Orbits ===

Star B orbit around Star A:
  Separation: Distant
  Average Radius: 350.00 AU
  Eccentricity: 0.60
  Minimum Separation: 140.00 AU
  Maximum Separation: 560.00 AU
  Orbital Period: 6538.2 years
```

## Files

- `main.go` - Entry point with mode selection
- `input.go` - User input utilities for manual mode
- `types.go` - Data structures
- `dice.go` - Dice rolling utilities (supports both random and manual)
- `stellar_mass.go` - Mass generation tables (Step 16)
- `star_age.go` - Age generation (Step 17)
- `stellar_evolution.go` - Stellar characteristics tables (Step 18)
- `companion_orbits.go` - Companion orbit mechanics (Step 19)
- `generator.go` - Main generation logic
- `generator_test.go` - Unit tests

## Future Enhancements

The following features from GURPS Space could be added:

- Step 19b: Sub-companion generation for distant companions
- Step 20-22: Orbital Structure
  - Placing gas giants
  - Generating orbital slots
  - Determining number of planets
- Step 23-25: World Basics
  - World size and type (terrestrial, gas giant, asteroid belt, etc.)
  - Atmospheric composition
  - Blackbody temperature
- Step 26-27: Hydrosphere & Climate
  - Water coverage
  - Temperature zones
  - Habitability assessment
- Step 28+: Life & Civilization
  - Biosphere and native life forms
  - Population and society type
  - Tech level and control rating

## GURPS Space Rules

This generator follows the star system creation rules from:
- **GURPS Space** by Jon F. Zeigler, James L. Cambias, and Wil Upchurch
- Chapter 4 (Basic Worldbuilding) - Steps 15-18
- Chapter 5 (Advanced Worldbuilding) - Stellar characteristics

## License

This is a fan-made tool for generating content compatible with GURPS Space.
GURPS is a trademark of Steve Jackson Games, used under fair use.
