package anime

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/hourinX/gdenticon/v2/pkg/asset"
)

func TestHeadGeometryIsDeterministic(t *testing.T) {
	for _, style := range []Style{StyleStandard, StyleMoe} {
		first, err := Generate("stable-head@example.com", GenerateOptions{Style: style, Format: FormatPNG})
		if err != nil {
			t.Fatal(err)
		}
		second, err := Generate("stable-head@example.com", GenerateOptions{Style: style, Format: FormatPNG})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(first.Head, second.Head) {
			t.Fatalf("style %d produced unstable head geometry", style)
		}
	}
}

func TestNamedHeadSamplesRemainDistinct(t *testing.T) {
	var previous HeadParams
	var previousPixels []byte
	for index, identifier := range []string{"user", "alice", "header"} {
		avatar, err := Generate(identifier, GenerateOptions{Style: StyleStandard, Format: FormatPNG})
		if err != nil {
			t.Fatal(err)
		}
		params := avatar.Head.Params
		t.Logf("%s: profile=%d height=%.4f cranium=%.4f cheek=%.4f jaw=%.4f transition=%.4f chin=%.4f/%.4f",
			identifier, avatar.seed.derive("head/profile").choice(0, 5), params.TotalHeight, params.CranialWidth, params.CheekWidth,
			params.JawWidth, params.JawTransition, params.ChinWidth, params.ChinLength)
		if index > 0 && headParameterDistance(previous, params) < 0.035 {
			t.Fatalf("%s is visually too close to the previous named sample", identifier)
		}
		pixels := RenderHead(avatar.Head, 256).Pix
		if bytes.Equal(previousPixels, pixels) {
			t.Fatalf("%s rendered the same head pixels as the previous named sample", identifier)
		}
		previous = params
		previousPixels = append(previousPixels[:0], pixels...)
	}
}

func TestHeadParameterConstraints(t *testing.T) {
	for _, style := range []Style{StyleStandard, StyleMoe} {
		seen := make(map[[5]int]struct{})
		for index := range 256 {
			avatar, err := Generate(fmt.Sprintf("head-%d-%03d", style, index), GenerateOptions{Style: style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			params := avatar.Head.Params
			if params.ForeheadWidth > params.CranialWidth || params.TempleWidth > params.CranialWidth ||
				params.ForeheadWidth < params.CranialWidth*0.97 || params.TempleWidth < params.CranialWidth*0.97 {
				t.Fatalf("style %d has invalid upper-head widths: %+v", style, params)
			}
			if params.JawWidth >= params.CheekWidth || params.JawWidth < params.CheekWidth*0.66 {
				t.Fatalf("style %d has invalid jaw width: %+v", style, params)
			}
			if params.ChinWidth >= params.JawWidth || params.ChinLength <= 0 {
				t.Fatalf("style %d has invalid chin: %+v", style, params)
			}
			if params.TopY+params.TotalHeight >= 0.82 {
				t.Fatalf("style %d exceeds head canvas: %+v", style, params)
			}
			signature := [5]int{
				int(params.CranialWidth * 1000),
				int(params.CheekWidth * 1000),
				int(params.JawWidth * 1000),
				int(params.ChinWidth * 1000),
				int(params.TotalHeight * 1000),
			}
			seen[signature] = struct{}{}
		}
		if len(seen) < 220 {
			t.Fatalf("style %d collapsed to %d head signatures", style, len(seen))
		}
	}
}

func TestRenderHeadMatrices(t *testing.T) {
	outputDir := filepath.Join(os.TempDir(), asset.FolderName)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		style Style
	}{
		{name: "anime-head-standard-guides-25.png", style: StyleStandard},
		{name: "anime-head-moe-guides-25.png", style: StyleMoe},
	} {
		matrix := image.NewRGBA(image.Rect(0, 0, 640, 640))
		for index := range 25 {
			identifier := fmt.Sprintf("head-matrix-%02d", index)
			avatar, err := Generate(identifier, GenerateOptions{Style: test.style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			tile := RenderDebug(avatar, 128)
			destination := image.Rect(index%5*128, index/5*128, index%5*128+128, index/5*128+128)
			draw.Draw(matrix, destination, tile, image.Point{}, draw.Src)
		}
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, matrix); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(outputDir, test.name)
		if err := os.WriteFile(path, encoded.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("generated head matrix: %s", path)
	}
}

func headParameterDistance(left, right HeadParams) float64 {
	return abs(left.TotalHeight-right.TotalHeight) +
		abs(left.CranialWidth-right.CranialWidth) +
		abs(left.CheekWidth-right.CheekWidth) +
		abs(left.JawWidth-right.JawWidth) +
		abs(left.ChinWidth-right.ChinWidth) +
		abs(left.JawTransition-right.JawTransition)*0.5
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
