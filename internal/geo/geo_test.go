package geo

import (
	"math"
	"testing"

	"geo-coords/internal/parse"
)

func TestHaversineNYCLondon(t *testing.T) {
	a := parse.Coord{Lat: 40.7, Lon: -74.0}
	b := parse.Coord{Lat: 51.5, Lon: -0.1}
	d, err := Haversine(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(d-5572.8) > 10 {
		t.Fatalf("distance got %v km, want ~5572.8 km", d)
	}
}

func TestHaversineAxis(t *testing.T) {
	d, err := Haversine(parse.Coord{Lat: 0, Lon: 0}, parse.Coord{Lat: 0, Lon: 90})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(d-10007.5) > 1 {
		t.Fatalf("got %v km, want ~10007.5 km", d)
	}
	d2, err := Haversine(parse.Coord{Lat: 0, Lon: 0}, parse.Coord{Lat: 0, Lon: 180})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(d2-20015.1) > 1 {
		t.Fatalf("got %v km, want ~20015.1 km", d2)
	}
}

func TestHaversineSamePoint(t *testing.T) {
	d, err := Haversine(parse.Coord{Lat: 12.3, Lon: 45.6}, parse.Coord{Lat: 12.3, Lon: 45.6})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 0 {
		t.Fatalf("same point should be 0 km, got %v", d)
	}
}

func TestHaversineInvalid(t *testing.T) {
	if _, err := Haversine(parse.Coord{Lat: 200, Lon: 0}, parse.Coord{Lat: 0, Lon: 0}); err == nil {
		t.Fatal("expected error for out-of-range coordinate")
	}
	if _, err := Haversine(parse.Coord{Lat: 0, Lon: 0}, parse.Coord{Lat: 91, Lon: 0}); err == nil {
		t.Fatal("expected error for out-of-range coordinate")
	}
}

func TestBearingCardinal(t *testing.T) {
	n, err := Bearing(parse.Coord{Lat: 0, Lon: 0}, parse.Coord{Lat: 1, Lon: 0})
	if err != nil || n != 0 {
		t.Fatalf("due north got %v err %v, want 0", n, err)
	}
	e, err := Bearing(parse.Coord{Lat: 0, Lon: 0}, parse.Coord{Lat: 0, Lon: 1})
	if err != nil || math.Abs(e-90) > 1e-6 {
		t.Fatalf("due east got %v err %v, want 90", e, err)
	}
}

func TestBounds(t *testing.T) {
	if _, _, err := Bounds(nil); err == nil {
		t.Fatal("nil slice should error")
	}
	if _, _, err := Bounds([]parse.Coord{}); err == nil {
		t.Fatal("empty slice should error")
	}
	min, max, err := Bounds([]parse.Coord{
		{Lat: 10, Lon: -20},
		{Lat: 30, Lon: 5},
		{Lat: -5, Lon: 40},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if min != (parse.Coord{Lat: -5, Lon: -20}) {
		t.Fatalf("min got %+v", min)
	}
	if max != (parse.Coord{Lat: 30, Lon: 40}) {
		t.Fatalf("max got %+v", max)
	}
}
