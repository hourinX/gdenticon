package gdenticon

import (
	"image/color"
	"testing"
)

func TestShapeConstructorsPreserveStraightAlpha(t *testing.T) {
	var path Path
	path.MoveTo(Point{X: 0, Y: 0})
	path.LineTo(Point{X: 1, Y: 0})
	path.LineTo(Point{X: 1, Y: 1})
	path.Close()
	fill := color.RGBA{R: 220, G: 90, B: 110, A: 64}

	shape := NewShape(path, fill)
	if shape.Fill != (color.NRGBA{R: 220, G: 90, B: 110, A: 64}) {
		t.Fatalf("unexpected fill: %#v", shape.Fill)
	}
	clipped := NewClippedShape(path, path, fill)
	if clipped.Clip == nil || len(clipped.Clip.Commands) != len(path.Commands) {
		t.Fatal("clipped shape did not retain its clip path")
	}
}

func TestTransformPathScalesAroundOrigin(t *testing.T) {
	var path Path
	path.MoveTo(Point{X: 0.25, Y: 0.25})
	path.LineTo(Point{X: 0.75, Y: 0.75})
	result := TransformPath(path, Point{X: 0.5, Y: 0.5}, 0.5, 0.5)
	if got := result.Commands[0].P1; got != (Point{X: 0.375, Y: 0.375}) {
		t.Fatalf("unexpected transformed point: %#v", got)
	}
	if got := result.Commands[1].P1; got != (Point{X: 0.625, Y: 0.625}) {
		t.Fatalf("unexpected transformed point: %#v", got)
	}
}
