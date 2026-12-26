package geo

import (
	"math"
	"testing"

	"github.com/paulmach/orb"
)

func TestArea(t *testing.T) {
	for _, g := range orb.AllGeometries {
		// should not panic with unsupported type
		Area(g)
	}
}

func TestAreaBoundLongitudeSpan(t *testing.T) {
	crossing := orb.Bound{Min: orb.Point{179, -5}, Max: orb.Point{-179, 5}}
	ordinary := orb.Bound{Min: orb.Point{-1, -5}, Max: orb.Point{1, 5}}
	if got, want := Area(crossing), Area(ordinary); math.Abs(got-want) > 1 {
		t.Errorf("area across the date line = %v, want %v", got, want)
	}

	wide := orb.Bound{Min: orb.Point{-179, -5}, Max: orb.Point{179, 5}}
	band := orb.Bound{Min: orb.Point{-180, -5}, Max: orb.Point{180, 5}}
	if got, want := Area(wide)+Area(crossing), Area(band); math.Abs(got-want) > 1 {
		t.Errorf("combined area = %v, want %v", got, want)
	}
	if got := Area(orb.MultiPoint{}.Bound()); got != 0 {
		t.Errorf("empty bound area = %v, want 0", got)
	}
}

func TestSignedArea(t *testing.T) {
	area := 12392.029
	cases := []struct {
		name   string
		ring   orb.Ring
		result float64
	}{
		{
			name:   "simple box, ccw",
			ring:   orb.Ring{{0, 0}, {0.001, 0}, {0.001, 0.001}, {0, 0.001}, {0, 0}},
			result: area,
		},
		{
			name:   "simple box, cc",
			ring:   orb.Ring{{0, 0}, {0, 0.001}, {0.001, 0.001}, {0.001, 0}, {0, 0}},
			result: -area,
		},
		{
			name:   "even number of points",
			ring:   orb.Ring{{0, 0}, {0.001, 0}, {0.001, 0.001}, {0.0004, 0.001}, {0, 0.001}, {0, 0}},
			result: area,
		},
		{
			name:   "3 points",
			ring:   orb.Ring{{0, 0}, {0.001, 0}, {0.001, 0.001}},
			result: area / 2.0,
		},
		{
			name:   "4 points",
			ring:   orb.Ring{{0, 0}, {0.001, 0}, {0.001, 0.001}, {0, 0}},
			result: area / 2.0,
		},
		{
			name:   "6 points",
			ring:   orb.Ring{{0.001, 0.001}, {0.002, 0.001}, {0.002, 0.0015}, {0.002, 0.002}, {0.001, 0.002}, {0.001, 0.001}},
			result: area,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			val := SignedArea(tc.ring)
			if math.Abs(val-tc.result) > 1 {
				t.Errorf("wrong area: %v != %v", val, tc.result)
			}

			// should work without redundant last point.
			if tc.ring[0] == tc.ring[len(tc.ring)-1] {
				tc.ring = tc.ring[:len(tc.ring)-1]
				val = SignedArea(tc.ring)
				if math.Abs(val-tc.result) > 1 {
					t.Errorf("wrong area: %v != %v", val, tc.result)
				}
			}
		})
	}
}
