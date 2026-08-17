// Command geo-coords is a CLI front-end that wires the parse, validate and geo
// packages together. It contains no business logic of its own.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"geo-coords/internal/geo"
	"geo-coords/internal/parse"
	"geo-coords/internal/validate"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run wires CLI flags and subcommands. It returns a process exit code.
func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}

	// The flag package stops at the first positional argument. Reorder so that
	// flag-style arguments are moved before positionals, letting global flags
	// coexist with subcommand positionals.
	args = reorderFlags(args)

	fs := flag.NewFlagSet("geo-coords", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	prec := fs.Int("precision", 4, "decimal places for output")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	rest := fs.Args()
	if len(rest) == 0 {
		usage()
		return 2
	}

	cmd := rest[0]
	pos := rest[1:]
	switch cmd {
	case "parse":
		return cmdParse(pos, *prec)
	case "dist":
		return cmdDist(pos, *prec)
	case "bearing":
		return cmdBearing(pos, *prec)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		usage()
		return 2
	}
}

// isFlagArg reports whether a token should be treated as a flag. Coordinates
// and negative numbers are excluded so that leading-dash values are not
// mistaken for flags.
func isFlagArg(a string) bool {
	if len(a) < 2 || a[0] != '-' {
		return false
	}
	rest := a[1:]
	if strings.ContainsAny(rest, ".,°\"'") {
		return false
	}
	if _, err := strconv.Atoi(rest); err == nil {
		return false
	}
	return true
}

func reorderFlags(args []string) []string {
	var flags, pos []string
	for _, a := range args {
		if isFlagArg(a) {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func cmdParse(pos []string, prec int) int {
	if len(pos) != 1 {
		fmt.Fprintln(os.Stderr, "usage: geo-coords parse \"lat,lon\"")
		return 2
	}
	c, err := parse.Parse(pos[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	ok := validate.InRange(c)
	cons := validate.HemisphereConsistent(c)
	fmt.Printf("lat=%.*f lon=%.*f\n", prec, c.Lat, prec, c.Lon)
	fmt.Printf("in_range=%v hemisphere_consistent=%v\n", ok, cons)
	return 0
}

func cmdDist(pos []string, prec int) int {
	if len(pos) != 2 {
		fmt.Fprintln(os.Stderr, "usage: geo-coords dist \"lat,lon\" \"lat,lon\"")
		return 2
	}
	a, err := parse.Parse(pos[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	b, err := parse.Parse(pos[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	d, err := geo.Haversine(a, b)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Printf("distance_km=%.*f\n", prec, d)
	return 0
}

func cmdBearing(pos []string, prec int) int {
	if len(pos) != 2 {
		fmt.Fprintln(os.Stderr, "usage: geo-coords bearing \"lat,lon\" \"lat,lon\"")
		return 2
	}
	a, err := parse.Parse(pos[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	b, err := parse.Parse(pos[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	br, err := geo.Bearing(a, b)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Printf("bearing_deg=%.*f\n", prec, br)
	return 0
}

func usage() {
	fmt.Fprintln(os.Stderr, "geo-coords: parse and validate geographic coordinates")
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  geo-coords parse \"lat,lon\"")
	fmt.Fprintln(os.Stderr, "  geo-coords parse \"40°26'46\\\"N 79°58'56\\\"W\"")
	fmt.Fprintln(os.Stderr, "  geo-coords dist \"lat,lon\" \"lat,lon\"")
	fmt.Fprintln(os.Stderr, "  geo-coords bearing \"lat,lon\" \"lat,lon\"")
}
