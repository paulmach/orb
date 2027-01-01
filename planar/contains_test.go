package planar

import (
	"math"
	"testing"

	"github.com/paulmach/orb"
)

func TestRingContains(t *testing.T) {
	ring := orb.Ring{
		{0, 0}, {0, 1}, {1, 1}, {1, 0.5}, {2, 0.5},
		{2, 1}, {3, 1}, {3, 0}, {0, 0},
	}

	// +-+ +-+
	// | | | |
	// | +-+ |
	// |     |
	// +-----+

	cases := []struct {
		name   string
		point  orb.Point
		result bool
	}{
		{
			name:   "in base",
			point:  orb.Point{1.5, 0.25},
			result: true,
		},
		{
			name:   "in right tower",
			point:  orb.Point{0.5, 0.75},
			result: true,
		},
		{
			name:   "in middle",
			point:  orb.Point{1.5, 0.75},
			result: false,
		},
		{
			name:   "in left tower",
			point:  orb.Point{2.5, 0.75},
			result: true,
		},
		{
			name:   "in tp middle",
			point:  orb.Point{1.5, 1.0},
			result: false,
		},
		{
			name:   "above",
			point:  orb.Point{2.5, 1.75},
			result: false,
		},
		{
			name:   "below",
			point:  orb.Point{2.5, -1.75},
			result: false,
		},
		{
			name:   "left",
			point:  orb.Point{-2.5, -0.75},
			result: false,
		},
		{
			name:   "right",
			point:  orb.Point{3.5, 0.75},
			result: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ring.Reverse()
			val := RingContains(ring, tc.point)

			if val != tc.result {
				t.Errorf("wrong containment: %v != %v", val, tc.result)
			}

			// should not care about orientation
			ring.Reverse()
			val = RingContains(ring, tc.point)
			if val != tc.result {
				t.Errorf("wrong containment: %v != %v", val, tc.result)
			}
		})
	}

	// points should all be in
	for i, p := range ring {
		if !RingContains(ring, p) {
			t.Errorf("point index %d: should be inside", i)
		}
	}

	// on all the segments should be in.
	for i := 1; i < len(ring); i++ {
		c := interpolate(ring[i], ring[i-1], 0.5)
		if !RingContains(ring, c) {
			t.Errorf("index %d centroid: should be inside", i)
		}
	}

	// collinear with segments but outside
	for i := 1; i < len(ring); i++ {
		p := interpolate(ring[i], ring[i-1], 5)
		if RingContains(ring, p) {
			t.Errorf("index %d centroid: should not be inside", i)
		}

		p = interpolate(ring[i], ring[i-1], -5)
		if RingContains(ring, p) {
			t.Errorf("index %d centroid: should not be inside", i)
		}
	}
}

func TestRingContainsNearlyVerticalEdge(t *testing.T) {
	// The triangles share an edge with adjacent floating-point x coordinates.
	// At y = 1 the edge is strictly to the right of x = 1.
	a := orb.Point{1, 0}
	b := orb.Point{math.Nextafter(1, 2), 2}
	left := orb.Ring{{0, 0}, a, b, {0, 0}}
	right := orb.Ring{a, {2, 0}, b, a}
	p := orb.Point{1, 1}

	if !RingContains(left, p) {
		t.Errorf("%v should be inside the left triangle", p)
	}
	if RingContains(right, p) {
		t.Errorf("%v should be outside the right triangle", p)
	}
}

func TestPolygonContainsHoleBoundary(t *testing.T) {
	p := orb.Polygon{
		{{190, 190}, {360, 20}, {20, 20}, {190, 190}},
		{{280, 50}, {100, 50}, {190, 140}, {280, 50}},
	}

	for _, tc := range []struct {
		point orb.Point
		want  bool
	}{
		{orb.Point{280, 50}, true},   // first and last vertex of the hole
		{orb.Point{190, 50}, true},   // on a hole edge
		{orb.Point{190, 51}, false},  // inside the hole
		{orb.Point{190, 49}, true},   // just outside the hole
		{orb.Point{190, 190}, true},  // outer boundary
		{orb.Point{190, 191}, false}, // outside the polygon
	} {
		if got := PolygonContains(p, tc.point); got != tc.want {
			t.Errorf("PolygonContains(%v) = %v, want %v", tc.point, got, tc.want)
		}
		if got := MultiPolygonContains(orb.MultiPolygon{p}, tc.point); got != tc.want {
			t.Errorf("MultiPolygonContains(%v) = %v, want %v", tc.point, got, tc.want)
		}
	}
}

func TestPolygonContains(t *testing.T) {
	// should exclude holes
	p := orb.Polygon{
		{{0, 0}, {3, 0}, {3, 3}, {0, 3}, {0, 0}},
	}

	if !PolygonContains(p, orb.Point{1.5, 1.5}) {
		t.Errorf("should contain point")
	}

	// ring oriented same as outer ring
	p = append(p, orb.Ring{{1, 1}, {2, 1}, {2, 2}, {1, 2}, {1, 1}})
	if PolygonContains(p, orb.Point{1.5, 1.5}) {
		t.Errorf("should not contain point in hole")
	}

	p[1].Reverse() // oriented correctly as opposite of outer
	if PolygonContains(p, orb.Point{1.5, 1.5}) {
		t.Errorf("should not contain point in hole")
	}
}

func TestEmptyContains(t *testing.T) {
	point := orb.Point{0.5, 0.5}

	if RingContains(orb.Ring{}, point) {
		t.Errorf("empty ring should not contain point")
	}

	if RingContains(nil, point) {
		t.Errorf("nil ring should not contain point")
	}

	if PolygonContains(orb.Polygon{}, point) {
		t.Errorf("empty polygon should not contain point")
	}

	if PolygonContains(nil, point) {
		t.Errorf("nil polygon should not contain point")
	}

	mp := orb.MultiPolygon{orb.Polygon{}}
	if MultiPolygonContains(mp, point) {
		t.Errorf("multi-polygon with an empty polygon should not contain point")
	}
}

func TestMultiPolygonContains(t *testing.T) {
	// should exclude holes
	mp := orb.MultiPolygon{
		{{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0, 0}}},
	}

	if !MultiPolygonContains(mp, orb.Point{0.5, 0.5}) {
		t.Errorf("should contain point")
	}

	if MultiPolygonContains(mp, orb.Point{1.5, 1.5}) {
		t.Errorf("should not contain point")
	}

	mp = append(mp, orb.Polygon{{{2, 0}, {3, 0}, {3, 1}, {2, 1}, {2, 0}}})

	if !MultiPolygonContains(mp, orb.Point{2.5, 0.5}) {
		t.Errorf("should contain point")
	}

	if MultiPolygonContains(mp, orb.Point{1.5, 0.5}) {
		t.Errorf("should not contain point")
	}
}

func interpolate(a, b orb.Point, percent float64) orb.Point {
	return orb.Point{
		a[0] + percent*(b[0]-a[0]),
		a[1] + percent*(b[1]-a[1]),
	}
}
