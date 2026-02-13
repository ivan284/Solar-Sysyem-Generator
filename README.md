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
- **Step 20**: Orbital Zones (inner/outer limits, snow line, forbidden zones)
- **Step 21**: Gas Giant Placement (4 arrangement types)
- **Step 22**: Planetary Orbit Generation (logarithmic spacing, ratio-based)
- **Step 23**: World Placement (gas giants, terrestrial planets, asteroid belts)
  - Gas giant sizing (Small, Medium, Large)
  - Terrestrial planet sizing (Tiny, Small, Standard, Large)
  - Asteroid belt placement
  - Empty orbit determination
- Evolutionary stage determination (Main Sequence, Subgiant, Giant, White Dwarf)
- Complete planetary system generation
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

### System Configuration

**In Manual Mode:**
You'll be prompted to configure:
- **Is this system in an open cluster?** (affects star multiplicity)
- **Does this system have a pre-existing Garden world?** (affects star mass, age, and orbits)

**In Random Mode:**
You'll be asked:
- **Does this system have a pre-existing Garden world?** (always asked)
- Open cluster is automatically set to "no" for simplicity

The configuration affects:
- **Open cluster**: +3 modifier to number of stars (more multi-star systems)
- **Garden world**: Biases toward sun-like primary stars, older systems (+2 age), wider companion orbits (+4)

Example Manual mode:
```
=== System Configuration ===
Is this system in an open cluster? (y/n): y
Does this system have a pre-existing Garden world? (y/n): n

=== Step 15: Number of Stars ===
  System is in an open cluster (+3 to roll)
Enter raw 3d roll (3-18): 11
  11 +3 = 14
```

Example Random mode:
```
=== System Configuration ===
Does this system have a pre-existing Garden world? (y/n): n

=== Step 15: Number of Stars ===
  [Rolled 3d: 12]
```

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
- `planetary_orbits.go` - Planetary orbit generation (Steps 20-22)
- `generator.go` - Main generation logic
- `generator_test.go` - Unit tests

## Future Enhancements

The following features from GURPS Space could be added:

- Step 19b: Sub-companion generation for distant companions
- Step 24-25: Detailed World Properties
  - World subtypes (Ice, Rock, Hadean, Ammonia, Garden, Ocean, Greenhouse, Chthonian)
  - Atmospheric composition and pressure
  - Blackbody temperature and climate zones
  - Hydrosphere percentage
  - Axial tilt and day length
- Step 26-27: Advanced World Details
  - Volcanism and tectonic activity
  - Resource value rating
  - Habitability rating
  - Native life and biosphere
- Step 28+: Civilization Details
  - Population and society type
  - Tech level and control rating
  - Spaceports and installations
  - World tags and features

## GURPS Space Rules

This generator follows the star system creation rules from:
- **GURPS Space** by Jon F. Zeigler, James L. Cambias, and Wil Upchurch
- Chapter 4 (Basic Worldbuilding) - Steps 15-18
- Chapter 5 (Advanced Worldbuilding) - Stellar characteristics

## License

This is a fan-made tool for generating content compatible with GURPS Space.
GURPS is a trademark of Steve Jackson Games, used under fair use.
