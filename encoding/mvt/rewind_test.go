package mvt

import (
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
)

func TestRewindPolygon(t *testing.T) {
	outer := orb.Ring{{0, 0}, {8, 0}, {8, 8}, {0, 8}, {0, 0}}
	hole := orb.Ring{{2, 2}, {2, 4}, {4, 4}, {4, 2}, {2, 2}}
	want := orb.Polygon{outer, hole}
	p := want.Clone()
	p[0].Reverse()
	p[1].Reverse()
	fc := geojson.NewFeatureCollection().Append(geojson.NewFeature(p))
	layers := Layers{NewLayer("parcels", fc)}

	layers.Rewind()
	layers.Rewind() // Already-correct rings keep their original order.
	data, err := Marshal(layers)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Unmarshal(data)
	if err != nil {
		t.Fatal(err)
	}
	geom := got[0].Features[0].Geometry
	if !orb.Equal(geom, want) {
		t.Errorf("decoded %T %v, want a polygon with one hole: %v", geom, geom, want)
	}
}

func TestRewindCollection(t *testing.T) {
	outer := orb.Ring{{0, 0}, {2, 0}, {2, 2}, {0, 0}}
	clockwise := outer.Clone()
	clockwise.Reverse()
	line := orb.LineString{{1, 0}, {0, 0}}
	flat := orb.Ring{{0, 0}, {1, 0}, {2, 0}}
	got := orb.Collection{clockwise.Clone(), orb.MultiPolygon{{clockwise.Clone()}, {}}, nil, orb.Ring(nil), flat.Clone(), line.Clone()}
	layer := NewLayer("mixed", geojson.NewFeatureCollection().Append(geojson.NewFeature(got)))
	layer.Rewind()
	want := orb.Collection{outer, orb.MultiPolygon{{outer}, {}}, nil, orb.Ring(nil), flat, line}
	if !orb.Equal(got, want) {
		t.Errorf("rewound collection: got %v, want %v", got, want)
	}
}
