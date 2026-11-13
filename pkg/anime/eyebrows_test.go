package anime

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/hourinX/gdenticon/v2/pkg/anime/eyebrows"
	"github.com/hourinX/gdenticon/v2/pkg/anime/eyes"
	"github.com/hourinX/gdenticon/v2/pkg/asset"
)

func TestEyebrowsAreDeterministicAndFormatIndependent(t *testing.T) {
	first, err := Generate("eyebrows@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("eyebrows@example.com", GenerateOptions{Style: StyleStandard, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Eyebrows, second.Eyebrows) {
		t.Fatal("format changed deterministic eyebrow geometry")
	}
}

func TestEyebrowsFollowEyeGeometry(t *testing.T) {
	for _, style := range []Style{StyleStandard, StyleMoe} {
		for index := range 256 {
			avatar, err := Generate(fmt.Sprintf("eyebrow-boundary-%d-%03d", style, index), GenerateOptions{Style: style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			for _, pair := range []struct {
				eye  eyes.Geometry
				brow eyebrows.Geometry
			}{{avatar.Eyes.Left, avatar.Eyebrows.Left}, {avatar.Eyes.Right, avatar.Eyebrows.Right}} {
				top := pair.eye.UpperFront[0].Start.Y
				for _, curve := range pair.eye.UpperFront {
					for sample := range 33 {
						point := curve.PointAt(float64(sample) / 32)
						if point.Y < top {
							top = point.Y
						}
					}
				}
				if pair.brow.Center.Y >= top {
					t.Fatalf("style %d eyebrow is not above its upper lid", style)
				}
				gapRatio := (top - pair.brow.Center.Y) / avatar.Eyes.Params.Height
				if gapRatio < 0.12 || gapRatio > 0.34 {
					t.Fatalf("style %d eyebrow gap ratio %.4f is outside the compact range", style, gapRatio)
				}
				lengthRatio := abs(pair.brow.Base.End.X-pair.brow.Base.Start.X) / avatar.Eyes.Params.Width
				if lengthRatio < 0.86 || lengthRatio > 1.10 {
					t.Fatalf("style %d eyebrow length ratio %.4f is invalid", style, lengthRatio)
				}
				eyeTilt := pair.eye.UpperFront[0].Start.Y - pair.eye.UpperFront[1].End.Y
				browTilt := pair.brow.Base.Start.Y - pair.brow.Base.End.Y
				if abs(eyeTilt) > avatar.Eyes.Params.Height*0.035 && eyeTilt*browTilt < 0 {
					t.Fatalf("style %d eyebrow contradicts the eye tilt", style)
				}
				if len(pair.brow.Shape.Commands) == 0 {
					t.Fatalf("style %d generated an empty eyebrow", style)
				}
			}
			leftDistance := avatar.Construction.EyeCenter.X - avatar.Eyebrows.Left.Center.X
			rightDistance := avatar.Eyebrows.Right.Center.X - avatar.Construction.EyeCenter.X
			if difference := abs(leftDistance - rightDistance); difference > 1e-12 {
				t.Fatalf("style %d eyebrows are not coordinated: %.12f", style, difference)
			}
		}
	}
}

func TestEyebrowsGenerateConcurrently(t *testing.T) {
	const workers = 32
	results := make([]EyebrowsGeometry, workers)
	var group sync.WaitGroup
	for index := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			avatar, err := Generate("concurrent-eyebrows", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
			if err != nil {
				t.Error(err)
				return
			}
			results[index] = avatar.Eyebrows
		}()
	}
	group.Wait()
	for index := 1; index < workers; index++ {
		if !reflect.DeepEqual(results[0], results[index]) {
			t.Fatalf("worker %d produced different eyebrow geometry", index)
		}
	}
}

func TestRenderEyebrowPreviews(t *testing.T) {
	avatar, err := Generate("eyebrow-detail@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	outputDir := filepath.Join(os.TempDir(), asset.FolderName)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pure := eyeLayerCanvas(768)
	eyebrows.Render(pure, avatar.Eyebrows)
	writePNG(t, filepath.Join(outputDir, "anime-eyebrows-standard-shape.png"), pure)
	controls := eyeLayerCanvas(768)
	eyebrows.RenderControlDebug(controls, avatar.Eyebrows)
	writePNG(t, filepath.Join(outputDir, "anime-eyebrows-standard-controls.png"), controls)
	writePNG(t, filepath.Join(outputDir, "anime-eyebrows-standard-head-debug.png"), RenderDebug(avatar, 512))
}
