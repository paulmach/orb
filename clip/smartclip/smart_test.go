package smartclip

import (
	"math"
	"reflect"
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
)

func TestSmartClip(t *testing.T) {
	bound := orb.Bound{Min: orb.Point{-1, -1}, Max: orb.Point{1, 1}}
	for _, g := range orb.AllGeometries {
		Geometry(bound, g, orb.CCW)
	}
}

func TestRing(t *testing.T) {
	oneSix := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{6, 6}}

	cases := []struct {
		name     string
		bound    orb.Bound
		input    orb.Ring
		expected orb.MultiPolygon
	}{
		{
			name:     "outside the bound",
			bound:    oneSix,
			input:    orb.Ring{{12, 2}, {13, 2}, {13, 3}, {12, 3}, {12, 2}},
			expected: nil,
		},
		{
			name:     "inside the bound",
			bound:    oneSix,
			input:    orb.Ring{{2, 2}, {3, 2}, {3, 3}, {2, 3}, {2, 2}},
			expected: orb.MultiPolygon{{{{2, 2}, {3, 2}, {3, 3}, {2, 3}, {2, 2}}}},
		},
		{
			name:     "not closed with endpoints inside bound",
			bound:    oneSix,
			input:    orb.Ring{{2, 2}, {8, 2}, {8, 3}, {2, 3}},
			expected: orb.MultiPolygon{{{{2, 2}, {6, 2}, {6, 3}, {2, 3}, {2, 2}}}},
		},
		{
			name:     "not closed with first endpoint inside bound",
			bound:    oneSix,
			input:    orb.Ring{{2, 2}, {8, 2}, {8, 3}, {0, 3}},
			expected: orb.MultiPolygon{{{{6, 3}, {1, 3}, {1, 2.5}, {2, 2}, {6, 2}, {6, 3}}}},
		},
		{
			name:     "not closed with last endpoint inside bound",
			bound:    oneSix,
			input:    orb.Ring{{0, 2}, {8, 2}, {8, 3}, {2, 3}},
			expected: orb.MultiPolygon{{{{6, 3}, {2, 3}, {1, 2.5}, {1, 2}, {6, 2}, {6, 3}}}},
		},
		{
			name:     "intersects one side",
			bound:    oneSix,
			input:    orb.Ring{{0, 2}, {2, 2}, {2, 3}, {0, 3}},
			expected: orb.MultiPolygon{{{{1, 2}, {2, 2}, {2, 3}, {1, 3}, {1, 2}}}},
		},
		{
			name:     "intersects one side long connect",
			bound:    oneSix,
			input:    orb.Ring{{0, 3}, {2, 3}, {2, 2}, {0, 2}},
			expected: orb.MultiPolygon{{{{1, 3}, {2, 3}, {2, 2}, {1, 2}, {1, 1}, {3.5, 1}, {6, 1}, {6, 3.5}, {6, 6}, {3.5, 6}, {1, 6}, {1, 3}}}},
		},
		{
			name:     "intersects one side with endpoints inside",
			bound:    oneSix,
			input:    orb.Ring{{2, 2}, {2, 3}, {0, 3}, {0, 2}, {2, 2}},
			expected: orb.MultiPolygon{{{{1, 2}, {2, 2}, {2, 3}, {1, 3}, {1, 2}}}},
		},
		{
			name:     "in one side out the other",
			bound:    oneSix,
			input:    orb.Ring{{0, 2}, {2, 2}, {2, 7}},
			expected: orb.MultiPolygon{{{{1, 2}, {2, 2}, {2, 6}, {1, 6}, {1, 2}}}},
		},
		{
			name:  "intersects two sides",
			bound: oneSix,
			input: orb.Ring{{0, 2}, {2, 2}, {2, 7}, {8, 7}, {8, 5}, {4, 5}, {4, 3}, {7, 3}},
			expected: orb.MultiPolygon{
				{{{6, 5}, {4, 5}, {4, 3}, {6, 3}, {6, 5}}},
				{{{1, 2}, {2, 2}, {2, 6}, {1, 6}, {1, 2}}},
			},
		},
		{
			name:  "touches a side",
			bound: oneSix,
			input: orb.Ring{{1, 3}, {2, 2}, {3, 3}, {2, 4}, {1, 3}},
			expected: orb.MultiPolygon{
				{{{1, 3}, {2, 2}, {3, 3}, {2, 4}, {1, 3}}},
			},
		},
		{
			name:  "touches the sides a bunch of times",
			bound: oneSix,
			input: orb.Ring{{2, 3}, {1, 4}, {2, 5}, {2, 6}, {3, 5}, {4, 6}, {5, 5}, {5, 7}, {0, 7}, {0, 3}, {2, 3}},
			expected: orb.MultiPolygon{
				{{{1, 3}, {2, 3}, {1, 4}, {1, 3}}},
				{{{4, 6}, {5, 5}, {5, 6}, {4, 6}}},
				{{{2, 6}, {3, 5}, {4, 6}, {2, 6}}},
				{{{1, 4}, {2, 5}, {2, 6}, {1, 6}, {1, 4}}},
			},
		},
	}

	for _, tc := range cases {
		for i, s := range flips {
			t.Run(tc.name+" - "+s, func(t *testing.T) {
				o := orb.CCW
				if i == 1 || i == 2 {
					o = orb.CW
				}
				bound := flipBound(i, tc.bound)

				input := tc.input.Clone()
				flipRing(i, input)

				expected := tc.expected.Clone()
				flipMultiPolygon(i, expected)

				result := Ring(bound, input.Clone(), o)
				if !deepEqualMultiPolygon(result, expected) {
					t.Errorf("incorrect ring")
					t.Logf("%v", result)
					t.Logf("%v", expected)
				}

				// should give same result if polygon
				result = Polygon(bound, orb.Polygon{input.Clone()}, o)
				if !deepEqualMultiPolygon(result, expected) {
					t.Errorf("incorrect polygon")
					t.Logf("%v", result)
					t.Logf("%v", expected)
				}

				// should give same result if multipolygon
				result = MultiPolygon(bound, orb.MultiPolygon{{input}}, o)
				if !deepEqualMultiPolygon(result, expected) {
					t.Errorf("incorrect multipolygon")
					t.Logf("%v", result)
					t.Logf("%v", expected)
				}
			})
		}
	}
}

func TestPolygon(t *testing.T) {
	oneSix := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{6, 6}}

	cases := []struct {
		name     string
		bound    orb.Bound
		input    orb.Polygon
		expected orb.MultiPolygon
	}{
		{
			name:  "with inner ring",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {5, 2}, {5, 5}, {0, 5}, {0, 2}},
				{{3, 3}, {3, 4}, {4, 4}, {4, 3}, {3, 3}},
			},
			expected: orb.MultiPolygon{{
				{{1, 2}, {5, 2}, {5, 5}, {1, 5}, {1, 2}},
				{{3, 3}, {3, 4}, {4, 4}, {4, 3}, {3, 3}},
			}},
		},
		{
			name:  "with inner ring that will share a side with the outer ring",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {3, 2}, {3, 5}, {0, 5}},
				{{0, 4}, {2, 4}, {2, 3}, {0, 3}},
			},
			expected: orb.MultiPolygon{
				{{{1, 2}, {3, 2}, {3, 5}, {1, 5}, {1, 4}, {2, 4}, {2, 3}, {1, 3}, {1, 2}}},
			},
		},
		{
			name:  "with inner endpoints touching edge",
			bound: orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{9, 9}},
			input: orb.Polygon{
				{{0, 2}, {8, 2}, {8, 8}, {0, 8}},
				{{1, 4}, {2, 5}, {3, 4}, {2, 3}, {1, 4}},
			},
			expected: orb.MultiPolygon{
				{{{1, 2}, {8, 2}, {8, 8}, {1, 8}, {1, 4}, {2, 5}, {3, 4}, {2, 3}, {1, 4}, {1, 2}}},
			},
		},
		{
			name:  "with inner endpoints touching edge and closed inner",
			bound: orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{9, 9}},
			input: orb.Polygon{
				{{0, 2}, {8, 2}, {8, 8}, {0, 8}},
				{{6, 6}, {6, 7}, {7, 7}, {7, 6}, {6, 6}},
				{{1, 4}, {2, 5}, {3, 4}, {2, 3}, {1, 4}},
			},
			expected: orb.MultiPolygon{
				{
					{{1, 2}, {8, 2}, {8, 8}, {1, 8}, {1, 4}, {2, 5}, {3, 4}, {2, 3}, {1, 4}, {1, 2}},
					{{6, 6}, {6, 7}, {7, 7}, {7, 6}, {6, 6}},
				},
			},
		},
		{
			name:  "with inner interior point touching edge",
			bound: orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{9, 9}},
			input: orb.Polygon{
				{{0, 2}, {8, 2}, {8, 8}, {0, 8}},
				{{2, 5}, {3, 4}, {2, 3}, {1, 4}, {2, 5}},
			},
			expected: orb.MultiPolygon{
				{{{1, 2}, {8, 2}, {8, 8}, {1, 8}, {1, 4}, {2, 5}, {3, 4}, {2, 3}, {1, 4}, {1, 2}}},
			},
		},
		{
			name:  "with edge of inner along side",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {3, 2}, {3, 5}, {0, 5}},
				{{2, 4}, {2, 3}, {1, 3}, {1, 4}, {2, 4}},
			},
			expected: orb.MultiPolygon{
				{{{1, 2}, {3, 2}, {3, 5}, {1, 5}, {1, 4}, {2, 4}, {2, 3}, {1, 3}, {1, 2}}},
			},
		},
		{
			name:  "with first edge of inner along side",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {3, 2}, {3, 5}, {0, 5}},
				{{1, 3}, {1, 4}, {2, 4}, {2, 3}, {1, 3}},
			},
			expected: orb.MultiPolygon{
				{{{1, 2}, {3, 2}, {3, 5}, {1, 5}, {1, 4}, {2, 4}, {2, 3}, {1, 3}, {1, 2}}},
			},
		},
		{
			name:  "with last edge of inner along side",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {3, 2}, {3, 5}, {0, 5}},
				{{1, 4}, {2, 4}, {2, 3}, {1, 3}, {1, 4}},
			},
			expected: orb.MultiPolygon{
				{{{1, 2}, {3, 2}, {3, 5}, {1, 5}, {1, 4}, {2, 4}, {2, 3}, {1, 3}, {1, 2}}},
			},
		},
		{
			name:  "with multiple edges of inner along side",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {4, 2}, {4, 7}},
				{{2, 5}, {1, 5}, {1, 6}, {2, 6}, {2, 5}},
			},
			expected: orb.MultiPolygon{
				{{{2, 6}, {2, 5}, {1, 5}, {1, 2}, {4, 2}, {4, 6}, {2, 6}}},
			},
		},
		{
			name:  "two non-continuous inner points on the boundary",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {4, 2}, {4, 7}},
				{{3, 5}, {2, 4}, {1, 5}, {2, 6}, {3, 5}},
			},
			expected: orb.MultiPolygon{
				{{{2, 6}, {3, 5}, {2, 4}, {1, 5}, {1, 2}, {4, 2}, {4, 6}, {2, 6}}},
				{{{1, 5}, {2, 6}, {1, 6}, {1, 5}}},
			},
		},
		{
			name:  "two inner points end up touching outer",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {3, 2}, {3, 7}},
				{{2, 4}, {1, 5}, {2, 6}, {3, 5}, {2, 4}},
			},
			expected: orb.MultiPolygon{
				{{{2, 6}, {3, 5}, {2, 4}, {1, 5}, {1, 2}, {3, 2}, {3, 6}, {2, 6}}},
				{{{1, 5}, {2, 6}, {1, 6}, {1, 5}}},
			},
		},
		{
			name:  "both inner and outer go outside and are open",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 2}, {3, 2}, {3, 7}},
				{{1, 7}, {3, 5}, {2, 4}, {0, 6}},
			},
			expected: orb.MultiPolygon{
				{{{2, 6}, {3, 5}, {2, 4}, {1, 5}, {1, 2}, {3, 2}, {3, 6}, {2, 6}}},
			},
		},
	}

	for _, tc := range cases {
		for i, s := range flips {
			t.Run(tc.name+" - "+s, func(t *testing.T) {
				o := orb.CCW
				if i == 1 || i == 2 {
					o = orb.CW
				}
				bound := flipBound(i, tc.bound)

				input := tc.input.Clone()
				flipPolygon(i, input)

				expected := tc.expected.Clone()
				flipMultiPolygon(i, expected)

				result := Polygon(bound, input.Clone(), o)
				if !deepEqualMultiPolygon(result, expected) {
					t.Errorf("incorrect polygon")
					t.Logf("%v", result)
					t.Logf("%v", expected)
				}

				// should give same result if inputted as multi polygon
				result = MultiPolygon(bound, orb.MultiPolygon{input}, o)
				if !deepEqualMultiPolygon(result, expected) {
					t.Errorf("incorrect multipolygon")
					t.Logf("%v", result)
					t.Logf("%v", expected)
				}
			})
		}
	}
}

func TestClipMultiPolygon(t *testing.T) {
	oneSix := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{6, 6}}

	cases := []struct {
		name     string
		bound    orb.Bound
		input    orb.MultiPolygon
		expected orb.MultiPolygon
	}{
		{
			name:  "two open rings",
			bound: oneSix,
			input: orb.MultiPolygon{
				{{{0, 2}, {2, 2}, {2, 7}, {8, 7}}},
				{{{8, 5}, {4, 5}, {4, 3}, {7, 3}}},
			},
			expected: orb.MultiPolygon{
				{{{6, 5}, {4, 5}, {4, 3}, {6, 3}, {6, 5}}},
				{{{1, 2}, {2, 2}, {2, 6}, {1, 6}, {1, 2}}},
			},
		},
		{
			name:  "two closed rings within the bound",
			bound: oneSix,
			input: orb.MultiPolygon{
				{{{2, 2}, {3, 2}, {3, 3}, {2, 3}, {2, 2}}},
				{{{4, 4}, {5, 4}, {5, 5}, {4, 5}, {4, 4}}},
			},
			expected: orb.MultiPolygon{
				{{{2, 2}, {3, 2}, {3, 3}, {2, 3}, {2, 2}}},
				{{{4, 4}, {5, 4}, {5, 5}, {4, 5}, {4, 4}}},
			},
		},
		{
			name:  "two open outer rings within each other",
			bound: oneSix,
			input: orb.MultiPolygon{
				{{{0, 2}, {3, 2}, {3, 5}, {0, 5}}},
				{{{0, 4}, {2, 4}, {2, 3}, {0, 3}}},
			},
			expected: orb.MultiPolygon{
				{{{1, 2}, {3, 2}, {3, 5}, {1, 5}, {1, 4}, {2, 4}, {2, 3}, {1, 3}, {1, 2}}},
			},
		},
		{
			name:  "polygon with inner ring and single ring polygon",
			bound: orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{9, 9}},
			input: orb.MultiPolygon{
				{
					{{0, 2}, {5, 2}, {5, 5}, {0, 5}, {0, 2}},
					{{3, 3}, {3, 4}, {4, 4}, {4, 3}, {3, 3}},
				},
				{
					{{7, 7}, {8, 7}, {8, 8}, {7, 8}, {7, 7}},
				},
			},
			expected: orb.MultiPolygon{
				{
					{{1, 2}, {5, 2}, {5, 5}, {1, 5}, {1, 2}},
					{{3, 3}, {3, 4}, {4, 4}, {4, 3}, {3, 3}},
				},
				{
					{{7, 7}, {8, 7}, {8, 8}, {7, 8}, {7, 7}},
				},
			},
		},
	}

	for _, tc := range cases {
		for i, s := range flips {
			t.Run(tc.name+" - "+s, func(t *testing.T) {
				o := orb.CCW
				if i == 1 || i == 2 {
					o = orb.CW
				}
				bound := flipBound(i, tc.bound)

				input := tc.input.Clone()
				flipMultiPolygon(i, input)

				expected := tc.expected.Clone()
				flipMultiPolygon(i, expected)

				result := MultiPolygon(bound, input, o)
				if !deepEqualMultiPolygon(result, expected) {
					t.Errorf("incorrect multipolygon")
					t.Logf("%v", result)
					t.Logf("%v", expected)
				}
			})
		}
	}
}

func TestSmartWrap(t *testing.T) {
	cases := []struct {
		name     string
		bound    orb.Bound
		rings    []orb.LineString
		expected orb.MultiPolygon
	}{
		{
			name:  "basic example",
			bound: orb.Bound{Min: orb.Point{0, 0}, Max: orb.Point{5, 5}},
			rings: []orb.LineString{
				{{0, 1}, {4, 1}, {4, 4}, {0, 4}},
				{{0, 3}, {3, 3}, {3, 2}, {0, 2}},
			},
			expected: orb.MultiPolygon{
				{{{0, 1}, {4, 1}, {4, 4}, {0, 4}, {0, 3}, {3, 3}, {3, 2}, {0, 2}, {0, 1}}},
			},
		},
		{
			name:  "two open one on each side of bound",
			bound: orb.Bound{Min: orb.Point{0, 0}, Max: orb.Point{5, 5}},
			rings: []orb.LineString{
				{{0, 2}, {2, 2}, {2, 3}, {0, 3}},
				{{5, 3}, {3, 3}, {3, 2}, {5, 2}},
			},
			expected: orb.MultiPolygon{
				{{{0, 2}, {2, 2}, {2, 3}, {0, 3}, {0, 2}}},
				{{{5, 3}, {3, 3}, {3, 2}, {5, 2}, {5, 3}}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := smartWrap(tc.bound, tc.rings, orb.CCW)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("incorrect ring")
				t.Logf("%v", result)
				t.Logf("%v", tc.expected)
			}
		})
	}
}

func TestBoundaryVertexContacts(t *testing.T) {
	five := orb.Bound{Min: orb.Point{-5, -5}, Max: orb.Point{5, 5}}
	oneSix := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{6, 6}}

	cases := []struct {
		name     string
		bound    orb.Bound
		input    orb.Polygon
		expected orb.MultiPolygon
		area     float64
	}{
		{
			name:  "top boundary vertex with floating point intersection",
			bound: five,
			input: orb.Polygon{
				{{8.5, 0.81}, {0.26, 5}, {-8.36, -0.11}, {-8.43, -0.39}, {5.43, -6.89}, {8.65, -1.77}, {8.5, 0.81}},
				{{1.3, 0}, {-1.21, 0.32}, {0.58, 1.2}, {0.87, 0.68}, {1.3, 0}},
			},
			area: 75.10485498134076,
		},
		{
			name:  "three vertices on different boundary sides",
			bound: five,
			input: orb.Polygon{
				{{5, 1.93}, {-5, -3.02}, {-3.98, -5}, {5, 1.93}},
			},
			expected: orb.MultiPolygon{
				{{{5, 1.93}, {-5, -3.02}, {-3.98, -5}, {5, 1.93}}},
			},
			area: 12.4245,
		},
		{
			name:  "reflex vertex touching bottom boundary",
			bound: five,
			input: orb.Polygon{
				{{2.37, 2.49}, {-4.19, -5}, {0.27, -2.54}, {0.78, -5}, {2.37, 2.49}},
			},
			expected: orb.MultiPolygon{
				{{{0.78, -5}, {2.37, 2.49}, {-4.19, -5}, {0.27, -2.54}, {0.78, -5}}},
			},
			area: 12.49955,
		},
		{
			name:  "vertex on box corner",
			bound: five,
			input: orb.Polygon{
				{{-3.84, 8.22}, {-5, -5}, {7.83, -2.47}, {-3.23, -4.28}, {-3.84, 8.22}},
			},
			area: 12.819654705526613,
		},
		{
			name:  "hole touching boundary from inside",
			bound: oneSix,
			input: orb.Polygon{
				{{0, 0}, {5, 0}, {5, 7}, {0, 7}, {0, 0}},
				{{1, 3}, {2, 4}, {3, 3}, {2, 2}, {1, 3}},
			},
			expected: orb.MultiPolygon{
				{{{1, 3}, {2, 4}, {3, 3}, {2, 2}, {1, 3}, {1, 1}, {5, 1}, {5, 6}, {1, 6}, {1, 3}}},
			},
			area: 18.0,
		},
		{
			name:  "edge through a corner",
			bound: oneSix,
			input: orb.Polygon{
				{{1, 6}, {0, 2}, {2, 0}, {1, 6}},
			},
			expected: orb.MultiPolygon{
				{{{1.8333333333333333, 1}, {1, 6}, {1, 3.5}, {1, 1}, {1.8333333333333333, 1}}},
			},
			area: 25.0 / 12,
		},
		{
			name:  "edge to the boundary and back",
			bound: oneSix,
			input: orb.Polygon{
				{{4.84, 5.33}, {6, 0}, {4.84, 5.33}, {1, 6}, {5.01, 1.67}, {4.84, 5.33}},
			},
			area: 6.97025,
		},
		{
			name:  "hole and outer ring share a boundary vertex",
			bound: oneSix,
			input: orb.Polygon{
				{{4, 2}, {6, 6}, {1, 4}, {4, 2}},
				{{3, 3}, {1, 4}, {4, 4}, {3, 3}},
			},
			area: 6.5,
		},
	}

	for _, tc := range cases {
		for i, s := range flips {
			t.Run(tc.name+" - "+s, func(t *testing.T) {
				o := orb.CCW
				if i == 1 || i == 2 {
					o = orb.CW
				}
				bound := flipBound(i, tc.bound)
				input := tc.input.Clone()
				flipPolygon(i, input)

				result := Polygon(bound, input.Clone(), o)
				gotArea := planar.Area(result)
				if math.Abs(gotArea-tc.area) > 1e-6 {
					t.Errorf("unexpected area: got %v, want %v (result=%v)", gotArea, tc.area, result)
				}

				if tc.expected != nil {
					expected := tc.expected.Clone()
					flipMultiPolygon(i, expected)
					if !deepEqualMultiPolygon(result, expected) {
						t.Errorf("incorrect polygon\ngot:  %v\nwant: %v", result, expected)
					}
				}
			})
		}
	}
}

func TestMultiPolygonThroughCorner(t *testing.T) {
	bound := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{6, 6}}

	cases := []struct {
		name  string
		input orb.MultiPolygon
		area  float64
	}{
		{
			name: "one polygon inside and one outside",
			input: orb.MultiPolygon{
				{{{3, 3}, {4, 3}, {4, 4}, {3, 3}}},
				{{{0, 0}, {2, 0}, {0, 2}, {0, 0}}},
			},
			area: 0.5,
		},
		{
			name: "polygon around the bound with a hole across a side",
			input: orb.MultiPolygon{
				{
					{{2, 0}, {20, 0}, {20, 20}, {0, 20}, {0, 2}, {2, 0}},
					{{3, 3}, {3, 4}, {7, 4}, {7, 3}, {3, 3}},
				},
			},
			area: 22,
		},
	}

	for _, tc := range cases {
		for i, s := range flips {
			t.Run(tc.name+" - "+s, func(t *testing.T) {
				o := orb.CCW
				if i == 1 || i == 2 {
					o = orb.CW
				}
				input := tc.input.Clone()
				flipMultiPolygon(i, input)

				result := MultiPolygon(flipBound(i, bound), input, o)
				if area := planar.Area(result); math.Abs(area-tc.area) > 1e-6 {
					t.Errorf("unexpected area: got %v, want %v (result=%v)", area, tc.area, result)
				}
				for _, p := range result {
					for _, r := range p {
						if len(r) < 4 {
							t.Errorf("ring with too few points: %v", r)
						}
					}
				}
			})
		}
	}
}
