package planar_test

import (
	"fmt"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
)

func ExampleArea() {
	// +
	// |\
	// | \
	// |  \
	// +---+

	r := orb.Ring{{0, 0}, {3, 0}, {0, 4}, {0, 0}}
	a := planar.Area(r)

	fmt.Println(a)
	// Output:
	// 6
}

func ExampleDistance() {
	d := planar.Distance(orb.Point{0, 0}, orb.Point{3, 4})

	fmt.Println(d)
	// Output:
	// 5
}

func ExampleLength() {
	// +
	// |\
	// | \
	// |  \
	// +---+

	r := orb.Ring{{0, 0}, {3, 0}, {0, 4}, {0, 0}}
	l := planar.Length(r)

	fmt.Println(l)
	// Output:
	// 12
}

func ExampleMultiPolygonContains() {
	coast := orb.Ring{{0, 0}, {6, 0}, {6, 6}, {0, 6}, {0, 0}}
	lake := orb.Ring{{2, 2}, {2, 4}, {4, 4}, {4, 2}, {2, 2}}
	island := orb.Ring{{8, 0}, {10, 0}, {10, 2}, {8, 2}, {8, 0}}

	// Rings after the first in a polygon are holes. Give the island its own polygon.
	land := orb.MultiPolygon{{coast, lake}, {island}}

	fmt.Println(planar.MultiPolygonContains(land, orb.Point{1, 1})) // mainland
	fmt.Println(planar.MultiPolygonContains(land, orb.Point{3, 3})) // lake
	fmt.Println(planar.MultiPolygonContains(land, orb.Point{9, 1})) // island
	// Output:
	// true
	// false
	// true
}
