package anime

import (
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/hourinX/gdenticon/v2/pkg/anime/nose"
	"github.com/hourinX/gdenticon/v2/pkg/asset"
)

func TestNoseIsDeterministicAndFormatIndependent(t *testing.T) {
	first, err := Generate("nose@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("nose@example.com", GenerateOptions{Style: StyleStandard, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Nose, second.Nose) {
		t.Fatal("format changed deterministic nose geometry")
	}
}

func TestNoseFollowsConstructionGuide(t *testing.T) {
	for _, style := range []Style{StyleStandard, StyleMoe} {
		for index := range 256 {
			avatar, err := Generate(fmt.Sprintf("nose-boundary-%d-%03d", style, index), GenerateOptions{Style: style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			params := avatar.Nose.Params
			if abs(avatar.Nose.Geometry.Anchor.X-avatar.Construction.NoseCenter.X) > avatar.Head.Params.CheekWidth*0.0046 {
				t.Fatalf("style %d nose deviates too far from the facial center", style)
			}
			if abs(avatar.Nose.Geometry.Anchor.Y-avatar.Construction.NoseCenter.Y) > avatar.Head.Params.TotalHeight*0.0061 {
				t.Fatalf("style %d nose deviates too far from the nose baseline", style)
			}
			ratio := params.MarkLength / avatar.Eyes.Params.Width
			if ratio < 0.035 || ratio > 0.095 {
				t.Fatalf("style %d nose mark ratio %.4f is invalid", style, ratio)
			}
			if len(avatar.Nose.Geometry.Mark.Commands) == 0 {
				t.Fatalf("style %d generated an empty nose-tip mark", style)
			}
		}
	}
}

func TestNoseGeneratesConcurrently(t *testing.T) {
	const workers = 32
	results := make([]NoseGeometry, workers)
	var group sync.WaitGroup
	for index := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			avatar, err := Generate("concurrent-nose", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
			if err != nil {
				t.Error(err)
				return
			}
			results[index] = avatar.Nose
		}()
	}
	group.Wait()
	for index := 1; index < workers; index++ {
		if !reflect.DeepEqual(results[0], results[index]) {
			t.Fatalf("worker %d produced different nose geometry", index)
		}
	}
}

func TestRenderNosePreviews(t *testing.T) {
	outputDir := filepath.Join(os.TempDir(), asset.FolderName)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		style Style
	}{{"standard", StyleStandard}, {"moe", StyleMoe}} {
		matrix := image.NewRGBA(image.Rect(0, 0, 640, 640))
		for index := range 25 {
			avatar, err := Generate(fmt.Sprintf("nose-matrix-%s-%02d", test.name, index), GenerateOptions{Style: test.style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			cell := RenderAvatar(avatar, 128)
			destination := image.Rect(index%5*128, index/5*128, index%5*128+128, index/5*128+128)
			draw.Draw(matrix, destination, cell, image.Point{}, draw.Src)
		}
		writePNG(t, filepath.Join(outputDir, fmt.Sprintf("anime-nose-%s-25.png", test.name)), matrix)
	}
	avatar, err := Generate("nose-detail@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	detail := eyeLayerCanvas(768)
	nose.Render(detail, avatar.Nose.Geometry, avatar.Nose.Params)
	writePNG(t, filepath.Join(outputDir, "anime-nose-standard-detail.png"), detail)
	writePNG(t, filepath.Join(outputDir, "anime-nose-standard-head-debug.png"), RenderDebug(avatar, 512))
}
