# orb/planar [![Godoc Reference](https://pkg.go.dev/badge/github.com/paulmach/orb)](https://pkg.go.dev/github.com/paulmach/orb/planar)

The geometries defined in the `orb` package are generic 2d geometries.
Depending on what projection they're in, e.g. lon/lat or flat on the plane,
area and distance calculations are different. This package implements methods
that assume the planar or Euclidean context.

## Examples

Area of 3-4-5 triangle:

```go
r := orb.Ring{{0, 0}, {3, 0}, {0, 4}, {0, 0}}
a := planar.Area(r)

fmt.Println(a)
// Output:
// 6
```

Distance between two points:

```go
d := planar.Distance(orb.Point{0, 0}, orb.Point{3, 4})

fmt.Println(d)
// Output:
// 5
```

Length/circumference of a 3-4-5 triangle:

```go
r := orb.Ring{{0, 0}, {3, 0}, {0, 4}, {0, 0}}
l := planar.Length(r)

fmt.Println(l)
// Output:
// 12
```

To test whether a point is on land, represent the lake as a hole in the
mainland polygon and the island as a separate polygon.

```go
coast := orb.Ring{{0, 0}, {6, 0}, {6, 6}, {0, 6}, {0, 0}}
lake := orb.Ring{{2, 2}, {2, 4}, {4, 4}, {4, 2}, {2, 2}}
island := orb.Ring{{8, 0}, {10, 0}, {10, 2}, {8, 2}, {8, 0}}

land := orb.MultiPolygon{{coast, lake}, {island}}

fmt.Println(planar.MultiPolygonContains(land, orb.Point{1, 1})) // mainland
fmt.Println(planar.MultiPolygonContains(land, orb.Point{3, 3})) // lake
fmt.Println(planar.MultiPolygonContains(land, orb.Point{9, 1})) // island
// Output:
// true
// false
// true
```
