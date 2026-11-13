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

	"github.com/hourinX/gdenticon/v2/pkg/anime/mouth"
	"github.com/hourinX/gdenticon/v2/pkg/asset"
	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

func TestMouthIsDeterministicAndFormatIndependent(t *testing.T) {
	first, err := Generate("mouth@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("mouth@example.com", GenerateOptions{Style: StyleStandard, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Mouth, second.Mouth) {
		t.Fatal("format changed deterministic mouth geometry")
	}
}

func TestMouthFollowsConstructionGuide(t *testing.T) {
	seen := [4]bool{}
	for _, style := range []Style{StyleStandard, StyleMoe} {
		for index := range 512 {
			avatar, err := Generate(fmt.Sprintf("mouth-boundary-%d-%03d", style, index), GenerateOptions{Style: style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			params := avatar.Mouth.Params
			seen[params.Shape] = true
			if abs(avatar.Mouth.Geometry.Anchor.X-avatar.Construction.MouthCenter.X) > avatar.Head.Params.CheekWidth*0.0061 {
				t.Fatalf("style %d mouth deviates too far from the facial center", style)
			}
			if abs(avatar.Mouth.Geometry.Anchor.Y-avatar.Construction.MouthCenter.Y) > avatar.Head.Params.TotalHeight*0.0061 {
				t.Fatalf("style %d mouth deviates too far from the mouth baseline", style)
			}
			widthRatio := params.Width / avatar.Head.Params.CheekWidth
			if widthRatio < 0.065 || widthRatio > 0.165 {
				t.Fatalf("style %d mouth width ratio %.4f is invalid", style, widthRatio)
			}
			if len(avatar.Mouth.Geometry.Path.Commands) == 0 {
				t.Fatalf("style %d generated an empty mouth", style)
			}
		}
	}
	for shape, found := range seen {
		if !found {
			t.Fatalf("mouth shape %d was never generated", shape)
		}
	}
}

func TestMouthGeneratesConcurrently(t *testing.T) {
	const workers = 32
	results := make([]MouthGeometry, workers)
	var group sync.WaitGroup
	for index := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			avatar, err := Generate("concurrent-mouth", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
			if err != nil {
				t.Error(err)
				return
			}
			results[index] = avatar.Mouth
		}()
	}
	group.Wait()
	for index := 1; index < workers; index++ {
		if !reflect.DeepEqual(results[0], results[index]) {
			t.Fatalf("worker %d produced different mouth geometry", index)
		}
	}
}

func TestRenderMouthPreviews(t *testing.T) {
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
			avatar, err := Generate(fmt.Sprintf("mouth-matrix-%s-%02d", test.name, index), GenerateOptions{Style: test.style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			cell := RenderAvatar(avatar, 128)
			destination := image.Rect(index%5*128, index/5*128, index%5*128+128, index/5*128+128)
			draw.Draw(matrix, destination, cell, image.Point{}, draw.Src)
		}
		writePNG(t, filepath.Join(outputDir, fmt.Sprintf("anime-mouth-%s-25.png", test.name)), matrix)
	}
	for target := mouth.Neutral; target <= mouth.SoftSurprise; target++ {
		avatar := findMouthShape(t, target)
		detail := eyeLayerCanvas(768)
		enlarged := avatar.Mouth.Geometry
		enlarged.Path = gdenticon.TransformPath(enlarged.Path, enlarged.Anchor, 5, 5)
		mouth.Render(detail, enlarged, avatar.Mouth.Params)
		writePNG(t, filepath.Join(outputDir, fmt.Sprintf("anime-mouth-shape-%d.png", target)), detail)
	}
	avatar, err := Generate("mouth-detail@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(outputDir, "anime-mouth-standard-head-debug.png"), RenderDebug(avatar, 512))
}

func findMouthShape(t *testing.T, target mouth.Shape) Avatar {
	t.Helper()
	for index := range 4096 {
		avatar, err := Generate(fmt.Sprintf("mouth-shape-%d-%04d", target, index), GenerateOptions{Style: StyleStandard, Format: FormatPNG})
		if err != nil {
			t.Fatal(err)
		}
		if avatar.Mouth.Params.Shape == target {
			return avatar
		}
	}
	t.Fatalf("could not find deterministic identifier for mouth shape %d", target)
	return Avatar{}
}
