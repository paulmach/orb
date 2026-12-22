package tilecover

import (
	"reflect"
	"testing"

	"github.com/paulmach/orb"
)

func TestPolygon_degenerateRing(t *testing.T) {
	p := orb.Point{10, 10}
	outer := orb.Ring{{0, 0}, {40, 0}, {40, 40}, {0, 40}, {0, 0}}

	expected, err := Polygon(orb.Polygon{outer}, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cases := []struct {
		name string
		ring orb.Ring
	}{
		{name: "empty", ring: orb.Ring{}},
		{name: "one point", ring: orb.Ring{p}},
		{name: "same point", ring: orb.Ring{p, p, p, p}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set, err := Ring(tc.ring, 5)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(set) != 0 {
				t.Errorf("should not cover any tiles: %v", set)
			}

			set, err = Polygon(orb.Polygon{outer, tc.ring}, 5)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(set, expected) {
				t.Errorf("hole should not change the tiles: %v != %v", len(set), len(expected))
			}
		})
	}
}

func TestRing_error(t *testing.T) {
	// not a closed ring
	f := loadFeature(t, "./testdata/line.geojson")
	l := f.Geometry.(orb.LineString)

	_, err := Ring(orb.Ring(l), 25)
	if err != ErrUnevenIntersections {
		t.Errorf("incorrect error: %v", err)
	}
}
