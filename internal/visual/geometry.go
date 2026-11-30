package visual

import "math"

type Point struct{ X, Y float64 }
type Route struct {
	ID, Kind string
	Points   []Point
	lengths  []float64
	total    float64
}

func NovaRota(id, kind string, points []Point) Route {
	r := Route{ID: id, Kind: kind, Points: points}
	for i := 1; i < len(points); i++ {
		d := math.Hypot(points[i].X-points[i-1].X, points[i].Y-points[i-1].Y)
		r.lengths = append(r.lengths, d)
		r.total += d
	}
	return r
}
func (r Route) PontoEm(fraction float64) Point {
	if len(r.Points) == 0 {
		return Point{}
	}
	remaining := math.Max(0, math.Min(1, fraction)) * r.total
	for i, d := range r.lengths {
		if remaining <= d && d > 0 {
			a, b := r.Points[i], r.Points[i+1]
			t := remaining / d
			return Point{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t}
		}
		remaining -= d
	}
	return r.Points[len(r.Points)-1]
}
