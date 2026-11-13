package gdenticon

import (
	"image"
	"image/color"
	"testing"
)

func TestCubicBezierEndpoints(t *testing.T) {
	curve := CubicBezier{
		Start:    Point{X: 0, Y: 1},
		Control1: Point{X: 0.25, Y: 0},
		Control2: Point{X: 0.75, Y: 0},
		End:      Point{X: 1, Y: 1},
	}
	if got := curve.PointAt(0); got != curve.Start {
		t.Fatalf("PointAt(0) = %#v, want %#v", got, curve.Start)
	}
	if got := curve.PointAt(1); got != curve.End {
		t.Fatalf("PointAt(1) = %#v, want %#v", got, curve.End)
	}
}

func TestFillPath(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 32, 32))
	FillPath(dst, EllipsePath(Point{X: 0.5, Y: 0.5}, 0.25, 0.25), color.RGBA{R: 255, A: 255})
	if got := color.RGBAModel.Convert(dst.At(16, 16)).(color.RGBA); got.R != 255 || got.A != 255 {
		t.Fatalf("centre pixel = %#v", got)
	}
	if got := color.RGBAModel.Convert(dst.At(0, 0)).(color.RGBA); got.A != 0 {
		t.Fatalf("corner pixel = %#v", got)
	}
}
