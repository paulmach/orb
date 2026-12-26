package planar

import (
	"testing"

	"github.com/paulmach/orb"
)

func TestLength(t *testing.T) {
	for _, g := range orb.AllGeometries {
		Length(g)
	}
}

func TestLength_LineString(t *testing.T) {
	ls := orb.LineString{{0, 0}, {0, 3}, {4, 3}}
	if d := Length(ls); d != 7 {
		t.Errorf("length got: %f != 7.0", d)
	}
}

func TestLengthBound(t *testing.T) {
	if got := Length(orb.MultiPoint{}.Bound()); got != 0 {
		t.Errorf("empty bound length = %v, want 0", got)
	}

	// A bound with zero width still has two vertical edges.
	line := orb.Bound{Min: orb.Point{2, 1}, Max: orb.Point{2, 4}}
	if got := Length(line); got != 6 {
		t.Errorf("zero-width bound length = %v, want 6", got)
	}
}
