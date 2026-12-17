package mvt

import "github.com/paulmach/orb"

// Rewind changes polygon winding in place in all layers.
// Call it after projecting the geometries to tile coordinates.
func (ls Layers) Rewind() {
	for _, l := range ls {
		l.Rewind()
	}
}

// Rewind changes polygon winding in place to match the vector tile specification.
// In tile coordinates an exterior ring has positive signed area (clockwise on
// screen), and an interior ring has negative signed area.
func (l *Layer) Rewind() {
	for _, f := range l.Features {
		rewindGeometry(f.Geometry)
	}
}

func rewindGeometry(g orb.Geometry) {
	switch g := g.(type) {
	case orb.Ring:
		rewindRing(g, orb.CCW)
	case orb.Polygon:
		for i, r := range g {
			if i == 0 {
				rewindRing(r, orb.CCW)
			} else {
				rewindRing(r, orb.CW)
			}
		}
	case orb.MultiPolygon:
		for _, p := range g {
			rewindGeometry(p)
		}
	case orb.Collection:
		for _, child := range g {
			rewindGeometry(child)
		}
	}
}

func rewindRing(r orb.Ring, want orb.Orientation) {
	if len(r) >= 3 && r.Orientation() == -want {
		r.Reverse()
	}
}
