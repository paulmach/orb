package planar

import "github.com/paulmach/orb"

// RingContains returns true if the point is inside the ring.
// Points on the boundary are considered in.
func RingContains(r orb.Ring, point orb.Point) bool {
	contains, _ := ringContains(r, point)
	return contains
}

func ringContains(r orb.Ring, point orb.Point) (contains, onBoundary bool) {
	if !r.Bound().Contains(point) {
		return false, false
	}

	c, on := rayIntersect(point, r[0], r[len(r)-1])
	if on {
		return true, true
	}

	for i := 0; i < len(r)-1; i++ {
		inter, on := rayIntersect(point, r[i], r[i+1])
		if on {
			return true, true
		}

		if inter {
			c = !c
		}
	}

	return c, false
}

// PolygonContains checks if the point is within the polygon.
// Points on the boundary are considered in.
func PolygonContains(p orb.Polygon, point orb.Point) bool {
	if len(p) == 0 {
		return false
	}

	if !RingContains(p[0], point) {
		return false
	}

	for i := 1; i < len(p); i++ {
		if contains, onBoundary := ringContains(p[i], point); contains {
			// The boundary of a hole is part of the polygon.
			return onBoundary
		}
	}

	return true
}

// MultiPolygonContains checks if the point is within the multi-polygon.
// Points on the boundary are considered in.
func MultiPolygonContains(mp orb.MultiPolygon, point orb.Point) bool {
	for _, p := range mp {
		if PolygonContains(p, point) {
			return true
		}
	}

	return false
}

// Original implementation: http://rosettacode.org/wiki/Ray-casting_algorithm#Go
func rayIntersect(p, s, e orb.Point) (intersects, on bool) {
	if s[0] > e[0] {
		s, e = e, s
	}

	if p[0] < s[0] || p[0] > e[0] {
		return false, false
	}

	// Count crossings on [s.x, e.x), but include both endpoints on the boundary.
	// Shifting p by even one float can move it across a nearly vertical edge.
	switch p[0] {
	case s[0]:
		if s[0] == e[0] {
			return false, (s[1] <= p[1] && p[1] <= e[1]) || (e[1] <= p[1] && p[1] <= s[1])
		}
		return p[1] < s[1], p[1] == s[1]
	case e[0]:
		return false, p[1] == e[1]
	}

	if s[1] > e[1] {
		if p[1] > s[1] {
			return false, false
		} else if p[1] < e[1] {
			return true, false
		}
	} else {
		if p[1] > e[1] {
			return false, false
		} else if p[1] < s[1] {
			return true, false
		}
	}

	rs := (p[1] - s[1]) / (p[0] - s[0])
	ds := (e[1] - s[1]) / (e[0] - s[0])

	if rs == ds {
		return false, true
	}

	return rs <= ds, false
}
