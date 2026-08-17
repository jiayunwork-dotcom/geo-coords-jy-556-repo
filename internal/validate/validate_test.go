package validate

import (
	"testing"

	"geo-coords/internal/parse"
)

func TestInRange(t *testing.T) {
	if !InRange(parse.Coord{Lat: 51.5074, Lon: -0.1278}) {
		t.Fatal("valid London coord should be in range")
	}
	if !InRange(parse.Coord{Lat: 90, Lon: 0}) {
		t.Fatal("pole should be in range")
	}
	if InRange(parse.Coord{Lat: 91, Lon: 0}) {
		t.Fatal("lat 91 should be out of range")
	}
	if InRange(parse.Coord{Lat: 0, Lon: 181}) {
		t.Fatal("lon 181 should be out of range")
	}
}

func TestInRangeExtremes(t *testing.T) {
	if !InRange(parse.Coord{Lat: -90, Lon: -180}) {
		t.Fatal("(-90,-180) should be in range")
	}
	if InRange(parse.Coord{Lat: -90.1, Lon: 0}) {
		t.Fatal("lat -90.1 should be out of range")
	}
}

func TestHemisphereConsistent(t *testing.T) {
	if !HemisphereConsistent(parse.Coord{Lat: 51.5, Lon: -0.1}) {
		t.Fatal("ordinary coord should be consistent")
	}
	if !HemisphereConsistent(parse.Coord{Lat: 0, Lon: 0}) {
		t.Fatal("(0,0) should be consistent")
	}
	if HemisphereConsistent(parse.Coord{Lat: 90, Lon: 0}) {
		t.Fatal("north pole should be inconsistent")
	}
	if HemisphereConsistent(parse.Coord{Lat: 0, Lon: 180}) {
		t.Fatal("antimeridian should be inconsistent")
	}
	if HemisphereConsistent(parse.Coord{Lat: 200, Lon: 0}) {
		t.Fatal("out of range should be inconsistent")
	}
}
