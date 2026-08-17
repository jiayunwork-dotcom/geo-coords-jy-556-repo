// Package validate checks whether coordinates are within valid ranges and
// whether their hemisphere designation is consistent.
package validate

import "geo-coords/internal/parse"

// InRange reports whether c lies within the valid latitude [-90,90] and
// longitude [-180,180] bounds.
func InRange(c parse.Coord) bool {
	return c.Lat >= -90 && c.Lat <= 90 && c.Lon >= -180 && c.Lon <= 180
}

// HemisphereConsistent reports whether c is in range and not located on a
// pole or the antimeridian, where the hemisphere designation is ambiguous.
func HemisphereConsistent(c parse.Coord) bool {
	if !InRange(c) {
		return false
	}
	if c.Lat == 90 || c.Lat == -90 {
		return false
	}
	if c.Lon == 180 || c.Lon == -180 {
		return false
	}
	return true
}
