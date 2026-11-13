// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

type Point struct {
	X float64
	Y float64
}

type CubicBezier struct {
	Start    Point
	Control1 Point
	Control2 Point
	End      Point
}

func (b CubicBezier) PointAt(t float64) Point {
	u := 1 - t
	uu := u * u
	tt := t * t
	return Point{
		X: uu*u*b.Start.X + 3*uu*t*b.Control1.X + 3*u*tt*b.Control2.X + tt*t*b.End.X,
		Y: uu*u*b.Start.Y + 3*uu*t*b.Control1.Y + 3*u*tt*b.Control2.Y + tt*t*b.End.Y,
	}
}

func (b CubicBezier) TangentAt(t float64) Point {
	u := 1 - t
	return Point{
		X: 3*u*u*(b.Control1.X-b.Start.X) + 6*u*t*(b.Control2.X-b.Control1.X) + 3*t*t*(b.End.X-b.Control2.X),
		Y: 3*u*u*(b.Control1.Y-b.Start.Y) + 6*u*t*(b.Control2.Y-b.Control1.Y) + 3*t*t*(b.End.Y-b.Control2.Y),
	}
}
