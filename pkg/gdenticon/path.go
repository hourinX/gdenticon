// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

type PathCommandKind uint8

const (
	PathMove PathCommandKind = iota
	PathLine
	PathQuadratic
	PathCubic
	PathClose
)

type PathCommand struct {
	Kind PathCommandKind
	P1   Point
	P2   Point
	P3   Point
}

type Path struct {
	Commands []PathCommand
}

func (p *Path) MoveTo(point Point) {
	p.Commands = append(p.Commands, PathCommand{Kind: PathMove, P1: point})
}

func (p *Path) LineTo(point Point) {
	p.Commands = append(p.Commands, PathCommand{Kind: PathLine, P1: point})
}

func (p *Path) QuadraticTo(control, end Point) {
	p.Commands = append(p.Commands, PathCommand{Kind: PathQuadratic, P1: control, P2: end})
}

func (p *Path) CubicTo(control1, control2, end Point) {
	p.Commands = append(p.Commands, PathCommand{Kind: PathCubic, P1: control1, P2: control2, P3: end})
}

func (p *Path) Close() {
	p.Commands = append(p.Commands, PathCommand{Kind: PathClose})
}

func TransformPath(path Path, origin Point, scaleX, scaleY float64) Path {
	transformed := Path{Commands: make([]PathCommand, len(path.Commands))}
	for index, command := range path.Commands {
		transformed.Commands[index] = PathCommand{
			Kind: command.Kind,
			P1:   transformPoint(command.P1, origin, scaleX, scaleY),
			P2:   transformPoint(command.P2, origin, scaleX, scaleY),
			P3:   transformPoint(command.P3, origin, scaleX, scaleY),
		}
	}
	return transformed
}

func transformPoint(point, origin Point, scaleX, scaleY float64) Point {
	return Point{
		X: origin.X + (point.X-origin.X)*scaleX,
		Y: origin.Y + (point.Y-origin.Y)*scaleY,
	}
}

func EllipsePath(center Point, radiusX, radiusY float64) Path {
	const k = 0.5522847498307936
	var path Path
	path.MoveTo(Point{X: center.X + radiusX, Y: center.Y})
	path.CubicTo(
		Point{X: center.X + radiusX, Y: center.Y + k*radiusY},
		Point{X: center.X + k*radiusX, Y: center.Y + radiusY},
		Point{X: center.X, Y: center.Y + radiusY},
	)
	path.CubicTo(
		Point{X: center.X - k*radiusX, Y: center.Y + radiusY},
		Point{X: center.X - radiusX, Y: center.Y + k*radiusY},
		Point{X: center.X - radiusX, Y: center.Y},
	)
	path.CubicTo(
		Point{X: center.X - radiusX, Y: center.Y - k*radiusY},
		Point{X: center.X - k*radiusX, Y: center.Y - radiusY},
		Point{X: center.X, Y: center.Y - radiusY},
	)
	path.CubicTo(
		Point{X: center.X + k*radiusX, Y: center.Y - radiusY},
		Point{X: center.X + radiusX, Y: center.Y - k*radiusY},
		Point{X: center.X + radiusX, Y: center.Y},
	)
	path.Close()
	return path
}
