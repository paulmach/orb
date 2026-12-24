package project

import (
	"testing"

	"github.com/paulmach/orb"
)

func TestBoundPreservesEmpty(t *testing.T) {
	empty := orb.MultiPoint{}.Bound()
	identity := func(p orb.Point) orb.Point { return p }
	if got := Bound(empty, identity); !got.IsEmpty() {
		t.Fatalf("identity projection turned an empty bound into %v", got)
	}
	if got := Geometry(empty, Mercator.ToWGS84); !got.Bound().IsEmpty() {
		t.Fatalf("projected empty geometry has bound %v", got.Bound())
	}
}

func TestGeometry(t *testing.T) {
	for _, g := range orb.AllGeometries {
		// should not panic with unsupported type
		Geometry(g, Mercator.ToWGS84)
	}
}
