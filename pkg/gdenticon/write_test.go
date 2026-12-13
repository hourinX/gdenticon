package gdenticon

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

func testIcon(format Format) Icon {
	return Icon{
		GridSize:   2,
		Filled:     []bool{true, false, false, true},
		Background: color.White,
		Foreground: color.Black,
		Format:     format,
	}
}

func TestWriteFormats(t *testing.T) {
	tests := []struct {
		format Format
		prefix []byte
	}{
		{FormatPNG, []byte("\x89PNG")},
		{FormatSVG, []byte("<svg")},
		{FormatJPEG, []byte("\xff\xd8")},
		{FormatGIF, []byte("GIF8")},
		{FormatBMP, []byte("BM")},
		{FormatTIFF, []byte("II*")},
	}

	for _, test := range tests {
		t.Run(string(test.format), func(t *testing.T) {
			var output bytes.Buffer
			if err := Write(&output, testIcon(test.format), WriteOptions{Size: 17}); err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(output.Bytes(), test.prefix) {
				t.Fatalf("output prefix is %x, want %x", output.Bytes()[:len(test.prefix)], test.prefix)
			}
			if test.format != FormatSVG {
				decoded, _, err := image.Decode(bytes.NewReader(output.Bytes()))
				if err != nil {
					t.Fatal(err)
				}
				if decoded.Bounds().Dx() != 17 || decoded.Bounds().Dy() != 17 {
					t.Fatalf("image bounds are %v", decoded.Bounds())
				}
			}
		})
	}
}

func TestWriteDefaultsAndErrors(t *testing.T) {
	var output bytes.Buffer
	if err := Write(&output, testIcon(FormatPNG), WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	decoded, _, err := image.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != DefaultImageSize {
		t.Fatalf("default size is %d, want %d", decoded.Bounds().Dx(), DefaultImageSize)
	}

	tests := []struct {
		name string
		icon Icon
		opts WriteOptions
		want string
	}{
		{"format", testIcon(Format("webp")), WriteOptions{Size: 10}, "unsupported image format"},
		{"quality low", testIcon(FormatJPEG), WriteOptions{Size: 10, JPEGQuality: -1}, "JPEG quality"},
		{"quality high", testIcon(FormatJPEG), WriteOptions{Size: 10, JPEGQuality: 101}, "JPEG quality"},
		{"small raster", testIcon(FormatPNG), WriteOptions{Size: 1}, "at least the grid size"},
		{"large raster", testIcon(FormatPNG), WriteOptions{Size: MaxImageSize + 1}, "at most"},
		{"empty cells", Icon{GridSize: 2, Background: color.White, Foreground: color.Black, Format: FormatPNG}, WriteOptions{Size: 10}, "cells"},
		{"nil colour", Icon{GridSize: 1, Filled: []bool{true}, Format: FormatSVG}, WriteOptions{Size: 10}, "colours"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := Write(io.Discard, test.icon, test.opts)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error is %v, want substring %q", err, test.want)
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestWritePropagatesWriterError(t *testing.T) {
	if err := Write(failingWriter{}, testIcon(FormatSVG), WriteOptions{Size: 10}); err == nil {
		t.Fatal("Write returned nil for a failing writer")
	}
}

func TestWriteGIFPreservesTwoColourIndexes(t *testing.T) {
	icon := Icon{
		GridSize: 3,
		Filled: []bool{
			true, false, true,
			false, true, false,
			true, false, false,
		},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff},
		Format:     FormatGIF,
	}
	const size = 11

	var output bytes.Buffer
	if err := Write(&output, icon, WriteOptions{Size: size}); err != nil {
		t.Fatal(err)
	}
	decodedImage, err := gif.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := decodedImage.(*image.Paletted)
	if !ok {
		t.Fatalf("decoded GIF type is %T, want *image.Paletted", decodedImage)
	}
	if len(decoded.Palette) != 2 {
		t.Fatalf("GIF palette has %d colours, want 2", len(decoded.Palette))
	}

	want := rasterPaletted(icon, size)
	for y := range size {
		for x := range size {
			if gotIndex, wantIndex := decoded.ColorIndexAt(x, y), want.ColorIndexAt(x, y); gotIndex != wantIndex {
				t.Fatalf("GIF index at (%d,%d) = %d, want %d", x, y, gotIndex, wantIndex)
			}
		}
	}
	for i, wantColour := range want.Palette {
		got := color.NRGBAModel.Convert(decoded.Palette[i]).(color.NRGBA)
		want := color.NRGBAModel.Convert(wantColour).(color.NRGBA)
		if got != want {
			t.Fatalf("GIF palette colour %d = %v, want %v", i, got, want)
		}
	}
}

func TestWriteGIFTransparency(t *testing.T) {
	icon := Icon{
		GridSize:   1,
		Filled:     []bool{true},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x00},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80},
		Format:     FormatGIF,
	}

	var output bytes.Buffer
	if err := Write(&output, icon, WriteOptions{Size: 3}); err != nil {
		t.Fatal(err)
	}
	decodedImage, err := gif.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := decodedImage.(*image.Paletted)
	if !ok {
		t.Fatalf("decoded GIF type is %T, want *image.Paletted", decodedImage)
	}
	_, _, _, backgroundAlpha := decoded.Palette[0].RGBA()
	if backgroundAlpha != 0 {
		t.Fatalf("GIF background alpha = %d, want 0", backgroundAlpha)
	}
	_, _, _, foregroundAlpha := decoded.Palette[1].RGBA()
	if foregroundAlpha != 0xffff {
		t.Fatalf("partially transparent GIF foreground alpha = %d, want opaque", foregroundAlpha)
	}
}

func TestWriteJPEGMatchesNRGBAReference(t *testing.T) {
	icon := Icon{
		GridSize: 3,
		Filled: []bool{
			true, false, true,
			false, true, false,
			true, false, false,
		},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff},
		Format:     FormatJPEG,
	}
	const (
		size    = 19
		quality = 90
	)

	var got bytes.Buffer
	if err := Write(&got, icon, WriteOptions{Size: size, JPEGQuality: quality}); err != nil {
		t.Fatal(err)
	}

	var want bytes.Buffer
	if err := jpeg.Encode(&want, rasterNRGBA(icon, size), &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatal("RGBA JPEG differs from the previous NRGBA path for opaque colours")
	}
}

func TestWriteJPEGPreservesPremultipliedAlphaSemantics(t *testing.T) {
	icon := Icon{
		GridSize:   2,
		Filled:     []bool{true, false, false, true},
		Background: color.NRGBA{R: 0x20, G: 0x80, B: 0xe0, A: 0x40},
		Foreground: color.NRGBA{R: 0xe0, G: 0x80, B: 0x20, A: 0x80},
		Format:     FormatJPEG,
	}
	const (
		size    = 17
		quality = 100
	)

	var gotOutput bytes.Buffer
	if err := Write(&gotOutput, icon, WriteOptions{Size: size, JPEGQuality: quality}); err != nil {
		t.Fatal(err)
	}
	got, err := jpeg.Decode(bytes.NewReader(gotOutput.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	var wantOutput bytes.Buffer
	if err := jpeg.Encode(&wantOutput, rasterNRGBA(icon, size), &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	want, err := jpeg.Decode(bytes.NewReader(wantOutput.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	for y := range size {
		for x := range size {
			gotColour := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			wantColour := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
			if channelDelta(gotColour.R, wantColour.R) > 1 ||
				channelDelta(gotColour.G, wantColour.G) > 1 ||
				channelDelta(gotColour.B, wantColour.B) > 1 {
				t.Fatalf("JPEG pixel (%d,%d) = %v, want approximately %v", x, y, gotColour, wantColour)
			}
		}
	}
}

func TestWriteJPEGQualityBoundsSucceed(t *testing.T) {
	for _, quality := range []int{1, 90, 100} {
		t.Run(strconv.Itoa(quality), func(t *testing.T) {
			var output bytes.Buffer
			if err := Write(&output, testIcon(FormatJPEG), WriteOptions{Size: 17, JPEGQuality: quality}); err != nil {
				t.Fatal(err)
			}
			decoded, err := jpeg.Decode(bytes.NewReader(output.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			if decoded.Bounds() != image.Rect(0, 0, 17, 17) {
				t.Fatalf("JPEG bounds = %v", decoded.Bounds())
			}
		})
	}
}

func channelDelta(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestWriteBMPUsesPaletteForOpaqueColours(t *testing.T) {
	icon := Icon{
		GridSize: 3,
		Filled: []bool{
			true, false, true,
			false, true, false,
			true, false, false,
		},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff},
		Format:     FormatBMP,
	}
	const size = 11

	var output bytes.Buffer
	if err := Write(&output, icon, WriteOptions{Size: size}); err != nil {
		t.Fatal(err)
	}
	decodedImage, _, err := image.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := decodedImage.(*image.Paletted)
	if !ok {
		t.Fatalf("decoded opaque BMP type is %T, want *image.Paletted", decodedImage)
	}

	want := rasterPaletted(icon, size)
	for y := range size {
		for x := range size {
			if gotIndex, wantIndex := decoded.ColorIndexAt(x, y), want.ColorIndexAt(x, y); gotIndex != wantIndex {
				t.Fatalf("BMP index at (%d,%d) = %d, want %d", x, y, gotIndex, wantIndex)
			}
		}
	}
	for i, wantColour := range want.Palette {
		got := color.NRGBAModel.Convert(decoded.Palette[i]).(color.NRGBA)
		want := color.NRGBAModel.Convert(wantColour).(color.NRGBA)
		if got != want {
			t.Fatalf("BMP palette colour %d = %v, want %v", i, got, want)
		}
	}
}

func TestWriteBMPMatchesNRGBAReferenceWhenColoursHaveAlpha(t *testing.T) {
	icon := Icon{
		GridSize:   2,
		Filled:     []bool{true, false, false, true},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x40},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80},
		Format:     FormatBMP,
	}
	const size = 7

	var output bytes.Buffer
	if err := Write(&output, icon, WriteOptions{Size: size}); err != nil {
		t.Fatal(err)
	}

	var want bytes.Buffer
	if err := bmp.Encode(&want, rasterNRGBA(icon, size)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(output.Bytes(), want.Bytes()) {
		t.Fatal("BMP with alpha differs from the previous NRGBA path")
	}
}

func TestWriteTIFFUsesPaletteForOpaqueColours(t *testing.T) {
	icon := Icon{
		GridSize: 3,
		Filled: []bool{
			true, false, true,
			false, true, false,
			true, false, false,
		},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff},
		Format:     FormatTIFF,
	}
	const size = 11

	var output bytes.Buffer
	if err := Write(&output, icon, WriteOptions{Size: size}); err != nil {
		t.Fatal(err)
	}
	decodedImage, _, err := image.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := decodedImage.(*image.Paletted)
	if !ok {
		t.Fatalf("decoded opaque TIFF type is %T, want *image.Paletted", decodedImage)
	}

	want := rasterPaletted(icon, size)
	for y := range size {
		for x := range size {
			if gotIndex, wantIndex := decoded.ColorIndexAt(x, y), want.ColorIndexAt(x, y); gotIndex != wantIndex {
				t.Fatalf("TIFF index at (%d,%d) = %d, want %d", x, y, gotIndex, wantIndex)
			}
		}
	}
	for i, wantColour := range want.Palette {
		got := color.NRGBAModel.Convert(decoded.Palette[i]).(color.NRGBA)
		want := color.NRGBAModel.Convert(wantColour).(color.NRGBA)
		if got != want {
			t.Fatalf("TIFF palette colour %d = %v, want %v", i, got, want)
		}
	}
}

func TestWriteTIFFPreservesAlphaWithNRGBA(t *testing.T) {
	icon := Icon{
		GridSize:   2,
		Filled:     []bool{true, false, false, true},
		Background: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x40},
		Foreground: color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80},
		Format:     FormatTIFF,
	}
	const size = 7

	var output bytes.Buffer
	if err := Write(&output, icon, WriteOptions{Size: size}); err != nil {
		t.Fatal(err)
	}

	var wantOutput bytes.Buffer
	if err := tiff.Encode(&wantOutput, rasterNRGBA(icon, size), nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(output.Bytes(), wantOutput.Bytes()) {
		t.Fatal("TIFF with alpha differs from the previous NRGBA path")
	}

	decoded, _, err := image.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	want := rasterNRGBA(icon, size)
	for y := range size {
		for x := range size {
			point := image.Pt(x, y)
			if gotColour, wantColour := nrgbaAt(decoded, point), nrgbaAt(want, point); gotColour != wantColour {
				t.Fatalf("TIFF pixel (%d,%d) = %v, want %v", x, y, gotColour, wantColour)
			}
		}
	}
}

func TestPNGPalettedMatchesNRGBA(t *testing.T) {
	tests := []struct {
		name       string
		background color.Color
		foreground color.Color
	}{
		{"opaque", color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff}},
		{"transparent background", color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x00}, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff}},
		{"partial foreground", color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80}},
		{"partial both", color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x40}, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80}},
		{"same RGB different alpha", color.NRGBA{R: 0x44, G: 0x55, B: 0x66, A: 0x40}, color.NRGBA{R: 0x44, G: 0x55, B: 0x66, A: 0xc0}},
		{"same colour", color.NRGBA{R: 0x44, G: 0x55, B: 0x66, A: 0x77}, color.NRGBA{R: 0x44, G: 0x55, B: 0x66, A: 0x77}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			icon := Icon{
				GridSize: 3,
				Filled: []bool{
					true, false, true,
					false, true, false,
					true, false, false,
				},
				Background: test.background,
				Foreground: test.foreground,
				Format:     FormatPNG,
			}
			const size = 17

			got := encodeAndDecodePNG(t, rasterPaletted(icon, size))
			want := encodeAndDecodePNG(t, rasterNRGBA(icon, size))
			for y := range size {
				for x := range size {
					point := image.Pt(x, y)
					if gotColour, wantColour := nrgbaAt(got, point), nrgbaAt(want, point); gotColour != wantColour {
						t.Fatalf("PNG pixel (%d,%d) = %v, want %v", x, y, gotColour, wantColour)
					}
				}
			}
		})
	}
}

func TestWritePNGPoolMatchesStandardEncoder(t *testing.T) {
	opaque := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ink := color.RGBA{R: 0x20, G: 0x40, B: 0x80, A: 0xff}

	tests := []struct {
		name       string
		gridSize   int
		size       int
		background color.Color
		foreground color.Color
	}{
		{"single cell", 1, 1, opaque, ink},
		{"two cells", 2, 64, opaque, ink},
		{"odd size", 3, 17, opaque, ink},
		{"wide cells", 5, 63, opaque, ink},
		{"uneven cells", 7, 100, opaque, ink},
		{"power of two", 16, 64, opaque, ink},
		{"full grid", 64, 64, opaque, ink},
		{"partial background", 5, 33, color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x40}, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80}},
		{"transparent background", 5, 33, color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x00}, ink},
		{"transparent foreground", 5, 33, opaque, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			icon := gridTestIcon(test.gridSize, test.background, test.foreground)

			var want bytes.Buffer
			if err := png.Encode(&want, rasterPaletted(icon, test.size)); err != nil {
				t.Fatal(err)
			}

			var got bytes.Buffer
			if err := Write(&got, icon, WriteOptions{Size: test.size}); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Fatalf("PNG output differs from the standard encoder (grid %d, size %d)", test.gridSize, test.size)
			}
		})
	}
}

func TestWriteSVGMatchesReference(t *testing.T) {
	opaque := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ink := color.RGBA{R: 0x20, G: 0x40, B: 0x80, A: 0xff}

	tests := []struct {
		name       string
		gridSize   int
		size       int
		background color.Color
		foreground color.Color
	}{
		{"single cell", 1, 1, opaque, ink},
		{"two cells", 2, 64, opaque, ink},
		{"odd size", 3, 17, opaque, ink},
		{"wide cells", 5, 33, opaque, ink},
		{"uneven cells", 7, 100, opaque, ink},
		{"full grid", 64, 64, opaque, ink},
		{"partial background", 5, 33, color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x40}, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0x80}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			icon := gridTestIcon(test.gridSize, test.background, test.foreground)
			icon.Format = FormatSVG

			var got bytes.Buffer
			if err := Write(&got, icon, WriteOptions{Size: test.size}); err != nil {
				t.Fatal(err)
			}
			if want := referenceSVG(icon, test.size); !bytes.Equal(got.Bytes(), want) {
				t.Fatalf("SVG output differs from the reference formatter (grid %d, size %d)", test.gridSize, test.size)
			}
		})
	}
}

// referenceSVG formats an icon with the straightforward per-cell writes the
// fast path replaces.
func referenceSVG(icon Icon, size int) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		size, size, size, size)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="%s"/>`, HexOf(icon.Background))
	foreground := HexOf(icon.Foreground)
	for row := range icon.GridSize {
		for col := range icon.GridSize {
			if !icon.Filled[row*icon.GridSize+col] {
				continue
			}
			x1, x2 := edge(size, icon.GridSize, col), edge(size, icon.GridSize, col+1)
			y1, y2 := edge(size, icon.GridSize, row), edge(size, icon.GridSize, row+1)
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`,
				x1, y1, x2-x1, y2-y1, foreground)
		}
	}
	b.WriteString("</svg>\n")
	return b.Bytes()
}

// gridTestIcon builds a deterministic pattern on a square grid.
func gridTestIcon(gridSize int, background, foreground color.Color) Icon {
	filled := make([]bool, gridSize*gridSize)
	for i := range filled {
		filled[i] = i%3 != 1
	}
	return Icon{
		GridSize:   gridSize,
		Filled:     filled,
		Background: background,
		Foreground: foreground,
		Format:     FormatPNG,
	}
}

func TestWritePNGPoolConcurrent(t *testing.T) {
	icon := testIcon(FormatPNG)
	const (
		size    = 64
		writers = 32
	)

	var want bytes.Buffer
	if err := Write(&want, icon, WriteOptions{Size: size}); err != nil {
		t.Fatal(err)
	}

	errs := make(chan error, writers)
	var wg sync.WaitGroup
	for range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var got bytes.Buffer
			if err := Write(&got, icon, WriteOptions{Size: size}); err != nil {
				errs <- err
				return
			}
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				errs <- errors.New("concurrent pooled PNG output differs")
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}
}

func encodeAndDecodePNG(t *testing.T, source image.Image) image.Image {
	t.Helper()
	var output bytes.Buffer
	if err := png.Encode(&output, source); err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}
