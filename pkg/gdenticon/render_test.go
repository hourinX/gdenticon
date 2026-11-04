package gdenticon

import (
	"image"
	"image/color"
	"testing"
)

func TestRasterLayoutMatchesEdges(t *testing.T) {
	const (
		size     = 19
		gridSize = 7
	)
	layout := newRasterLayout(size, gridSize)

	if len(layout.edges) != gridSize+1 {
		t.Fatalf("layout has %d edges, want %d", len(layout.edges), gridSize+1)
	}
	for row := range gridSize {
		for col := range gridSize {
			want := image.Rect(
				edge(size, gridSize, col), edge(size, gridSize, row),
				edge(size, gridSize, col+1), edge(size, gridSize, row+1),
			)
			if got := layout.cell(col, row); got != want {
				t.Fatalf("cell (%d,%d) = %v, want %v", col, row, got, want)
			}
		}
	}
}

func TestRasterBackendsPaintSameGeometry(t *testing.T) {
	icon := Icon{
		GridSize: 3,
		Filled: []bool{
			true, false, true,
			false, true, false,
			true, false, false,
		},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff},
		Format:     FormatPNG,
	}
	const size = 11

	nrgba := rasterNRGBA(icon, size)
	rgba := rasterRGBA(icon, size)
	paletted := rasterPaletted(icon, size)

	if got := nrgbaAt(nrgba, image.Pt(0, 0)); got != color.NRGBAModel.Convert(icon.Background).(color.NRGBA) {
		t.Fatalf("margin colour = %v, want background %v", got, icon.Background)
	}

	for y := range size {
		for x := range size {
			point := image.Pt(x, y)
			want := nrgbaAt(nrgba, point)
			if got := nrgbaAt(rgba, point); got != want {
				t.Fatalf("RGBA pixel (%d,%d) = %v, want %v", x, y, got, want)
			}
			if got := nrgbaAt(paletted, point); got != want {
				t.Fatalf("Paletted pixel (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestRasterPalettedUsesStableTwoColourPalette(t *testing.T) {
	background := color.NRGBA{R: 0x44, G: 0x55, B: 0x66, A: 0x77}
	foreground := color.NRGBA{R: 0x44, G: 0x55, B: 0x66, A: 0x77}
	icon := Icon{
		GridSize:   2,
		Filled:     []bool{true, false, false, true},
		Background: background,
		Foreground: foreground,
		Format:     FormatPNG,
	}

	m := rasterPaletted(icon, 5)
	if len(m.Palette) != 2 {
		t.Fatalf("palette has %d colours, want 2", len(m.Palette))
	}
	if m.Palette[0] != icon.Background || m.Palette[1] != icon.Foreground {
		t.Fatalf("palette = %v, want background then foreground", m.Palette)
	}

	layout := newRasterLayout(5, icon.GridSize)
	foregroundPoint := layout.cell(0, 0).Min
	if got := m.ColorIndexAt(foregroundPoint.X, foregroundPoint.Y); got != 1 {
		t.Fatalf("foreground index = %d, want 1", got)
	}
	backgroundPoint := layout.cell(1, 0).Min
	if got := m.ColorIndexAt(backgroundPoint.X, backgroundPoint.Y); got != 0 {
		t.Fatalf("background index = %d, want 0", got)
	}
}

func TestRasterBackendsPreserveAlphaModel(t *testing.T) {
	icon := Icon{
		GridSize:   1,
		Filled:     []bool{true},
		Background: color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0x40},
		Foreground: color.NRGBA{R: 0xd0, G: 0xa0, B: 0x70, A: 0x80},
		Format:     FormatPNG,
	}

	nrgba := rasterNRGBA(icon, 3)
	if got := nrgbaAt(nrgba, image.Pt(1, 1)); got != icon.Foreground {
		t.Fatalf("NRGBA foreground = %v, want %v", got, icon.Foreground)
	}

	rgba := rasterRGBA(icon, 3)
	wantRGBA := color.RGBAModel.Convert(icon.Foreground).(color.RGBA)
	if got := rgba.RGBAAt(1, 1); got != wantRGBA {
		t.Fatalf("RGBA foreground = %v, want %v", got, wantRGBA)
	}

	paletted := rasterPaletted(icon, 3)
	if got := paletted.ColorIndexAt(1, 1); got != 1 {
		t.Fatalf("Paletted foreground index = %d, want 1", got)
	}
}

func TestFillFourChannelRespectsSubimageStride(t *testing.T) {
	target := image.Rect(3, 4, 7, 8)

	rgbaParent := image.NewRGBA(image.Rect(0, 0, 12, 12))
	rgba := rgbaParent.SubImage(image.Rect(2, 3, 10, 11)).(*image.RGBA)
	rgbaColour := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	fillRGBA(rgba, target, rgbaColour)

	nrgbaParent := image.NewNRGBA(image.Rect(0, 0, 12, 12))
	nrgba := nrgbaParent.SubImage(image.Rect(2, 3, 10, 11)).(*image.NRGBA)
	nrgbaColour := color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80}
	fillNRGBA(nrgba, target, nrgbaColour)

	for y := range 12 {
		for x := range 12 {
			point := image.Pt(x, y)
			if point.In(target) {
				if got := rgbaParent.RGBAAt(x, y); got != rgbaColour {
					t.Fatalf("RGBA pixel (%d,%d) = %v, want %v", x, y, got, rgbaColour)
				}
				if got := nrgbaParent.NRGBAAt(x, y); got != nrgbaColour {
					t.Fatalf("NRGBA pixel (%d,%d) = %v, want %v", x, y, got, nrgbaColour)
				}
				continue
			}
			if got := rgbaParent.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("RGBA fill changed pixel (%d,%d) outside target: %v", x, y, got)
			}
			if got := nrgbaParent.NRGBAAt(x, y); got != (color.NRGBA{}) {
				t.Fatalf("NRGBA fill changed pixel (%d,%d) outside target: %v", x, y, got)
			}
		}
	}
}

func TestFillPalettedPathsAndStride(t *testing.T) {
	parent := image.NewPaletted(image.Rect(0, 0, 16, 12), color.Palette{color.White, color.Black})
	sub := parent.SubImage(image.Rect(2, 2, 14, 10)).(*image.Paletted)
	targets := []image.Rectangle{
		image.Rect(3, 3, 7, 5),
		image.Rect(3, 6, 13, 9),
	}
	for _, target := range targets {
		fillPaletted(sub, target, 1)
	}

	for y := range 12 {
		for x := range 16 {
			point := image.Pt(x, y)
			want := uint8(0)
			for _, target := range targets {
				if point.In(target) {
					want = 1
				}
			}
			if got := parent.ColorIndexAt(x, y); got != want {
				t.Fatalf("palette index at (%d,%d) = %d, want %d", x, y, got, want)
			}
		}
	}
}

func TestFillHelpersAcceptEmptyRectangles(t *testing.T) {
	empty := image.Rect(1, 1, 1, 1)
	fillRGBA(image.NewRGBA(image.Rect(0, 0, 2, 2)), empty, color.RGBA{A: 0xff})
	fillNRGBA(image.NewNRGBA(image.Rect(0, 0, 2, 2)), empty, color.NRGBA{A: 0xff})
	fillPaletted(image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.White}), empty, 0)
}

func nrgbaAt(m image.Image, point image.Point) color.NRGBA {
	return color.NRGBAModel.Convert(m.At(point.X, point.Y)).(color.NRGBA)
}
