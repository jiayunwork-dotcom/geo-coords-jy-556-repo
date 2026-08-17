package parse

import (
	"math"
	"testing"
)

func TestParseDecimal(t *testing.T) {
	c, err := Parse("51.5074,-0.1278")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(c.Lat-51.5074) > 1e-9 || math.Abs(c.Lon+0.1278) > 1e-9 {
		t.Fatalf("got %+v, want lat=51.5074 lon=-0.1278", c)
	}
}

func TestParseDMS(t *testing.T) {
	c, err := Parse("40°26'46\"N 79°58'56\"W")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(c.Lat-40.446111) > 1e-4 {
		t.Fatalf("lat got %v want ~40.4461", c.Lat)
	}
	if math.Abs(c.Lon+79.982222) > 1e-4 {
		t.Fatalf("lon got %v want ~-79.9822", c.Lon)
	}
}

func TestParseInvalid(t *testing.T) {
	cases := []string{
		"",
		"abc",
		"1,2,3",
		"lat,lon",
		"40°X'46\"N 79°58'56\"W",
		"40°26'46\" 79°58'56\"",
	}
	for _, in := range cases {
		if _, err := Parse(in); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestParseMalformedNumeric(t *testing.T) {
	if _, err := Parse("100,200,300"); err == nil {
		t.Fatal("expected error for three-part decimal")
	}
	if _, err := Parse("91.0,0"); err != nil {
		t.Fatalf("91.0,0 should parse (range checked elsewhere): %v", err)
	}
	if _, err := Parse("40°26'46\"X 79°58'56\"W"); err == nil {
		t.Fatal("expected error for bad latitude hemisphere")
	}
}
