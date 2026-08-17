// Package parse parses and normalizes geographic coordinates expressed either
// as decimal "lat,lon" pairs or as DMS strings such as 40°26'46"N 79°58'56"W.
package parse

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Coord is a normalized geographic coordinate in decimal degrees.
type Coord struct {
	Lat float64
	Lon float64
}

var dmsRe = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*°\s*(\d+(?:\.\d+)?)\s*['′]\s*(\d+(?:\.\d+)?)\s*["″]?\s*([NSEW])$`)

// Parse interprets s as a coordinate. It accepts a decimal pair "lat,lon" or a
// DMS pair "40°26'46"N 79°58'56"W". Malformed input or non-numeric values
// yield an error.
func Parse(s string) (Coord, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Coord{}, fmt.Errorf("parse: empty input")
	}
	if strings.ContainsAny(s, "°'\"") {
		return parseDMS(s)
	}
	return parseDecimal(s)
}

func parseDecimal(s string) (Coord, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return Coord{}, fmt.Errorf("parse: decimal requires exactly lat,lon: %q", s)
	}
	lat, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return Coord{}, fmt.Errorf("parse: invalid latitude %q: %v", parts[0], err)
	}
	lon, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return Coord{}, fmt.Errorf("parse: invalid longitude %q: %v", parts[1], err)
	}
	return Coord{Lat: lat, Lon: lon}, nil
}

func parseDMS(s string) (Coord, error) {
	fields := strings.Fields(s)
	if len(fields) != 2 {
		return Coord{}, fmt.Errorf("parse: DMS requires two components, got %d in %q", len(fields), s)
	}
	lat, err := parseDMSComponent(fields[0], true)
	if err != nil {
		return Coord{}, err
	}
	lon, err := parseDMSComponent(fields[1], false)
	if err != nil {
		return Coord{}, err
	}
	return Coord{Lat: lat, Lon: lon}, nil
}

func parseDMSComponent(tok string, isLat bool) (float64, error) {
	m := dmsRe.FindStringSubmatch(strings.TrimSpace(tok))
	if m == nil {
		return 0, fmt.Errorf("parse: invalid DMS component %q", tok)
	}
	deg, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, fmt.Errorf("parse: invalid degrees %q: %v", m[1], err)
	}
	min, err := strconv.ParseFloat(m[2], 64)
	if err != nil {
		return 0, fmt.Errorf("parse: invalid minutes %q: %v", m[2], err)
	}
	sec, err := strconv.ParseFloat(m[3], 64)
	if err != nil {
		return 0, fmt.Errorf("parse: invalid seconds %q: %v", m[3], err)
	}
	hemi := m[4]
	if isLat && (hemi != "N" && hemi != "S") {
		return 0, fmt.Errorf("parse: latitude must use N/S, got %q", hemi)
	}
	if !isLat && (hemi != "E" && hemi != "W") {
		return 0, fmt.Errorf("parse: longitude must use E/W, got %q", hemi)
	}
	value := deg + min/60 + sec/3600
	if hemi == "S" || hemi == "W" {
		value = -value
	}
	return value, nil
}
