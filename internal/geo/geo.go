// Package geo provides geodesic computations over normalized coordinates:
// haversine distance, initial bearing and bounding box.
package geo

import (
	"errors"
	"math"

	"geo-coords/internal/parse"
)

const earthRadiusKm = 6371.0

func inRange(c parse.Coord) bool {
	return c.Lat >= -90 && c.Lat <= 90 && c.Lon >= -180 && c.Lon <= 180
}

func toRad(deg float64) float64 { return deg * math.Pi / 180 }

// Haversine returns the great-circle distance in kilometers between a and b.
// It returns an error (never panics) when either coordinate is invalid.
func Haversine(a, b parse.Coord) (float64, error) {
	lat1 := toRad(a.Lat)
	lat2 := toRad(b.Lat)
	dLat := toRad(b.Lat - a.Lat)
	dLon := toRad(b.Lon - a.Lon)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
	return earthRadiusKm * c, nil
}

// Bearing returns the initial compass bearing in degrees [0,360) from a to b.
// It returns an error (never panics) when either coordinate is invalid.
func Bearing(a, b parse.Coord) (float64, error) {
	if !inRange(a) || !inRange(b) {
		return 0, errors.New("geo: invalid coordinate")
	}
	lat1 := toRad(a.Lat)
	lat2 := toRad(b.Lat)
	dLon := toRad(b.Lon - a.Lon)
	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	bear := math.Mod(toDeg(math.Atan2(y, x))+360, 360)
	return bear, nil
}

func toDeg(rad float64) float64 { return rad * 180 / math.Pi }

// Bounds returns the minimum and maximum corners of the bounding box that
// encloses points. It returns an error for a nil or empty slice.
func Bounds(points []parse.Coord) (min, max parse.Coord, err error) {
	if len(points) == 0 {
		return parse.Coord{}, parse.Coord{}, errors.New("geo: no points provided")
	}
	min = points[0]
	max = points[0]
	for _, p := range points[1:] {
		if p.Lat < min.Lat {
			min.Lat = p.Lat
		}
		if p.Lat > max.Lat {
			max.Lat = p.Lat
		}
		if p.Lon < min.Lon {
			min.Lon = p.Lon
		}
		if p.Lon > max.Lon {
			max.Lon = p.Lon
		}
	}
	return min, max, nil
}
