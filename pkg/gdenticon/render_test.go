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

func nrgbaAt(m image.Image, point image.Point) color.NRGBA {
	return color.NRGBAModel.Convert(m.At(point.X, point.Y)).(color.NRGBA)
}
