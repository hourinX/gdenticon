package anime

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/hourinX/gdenticon/v2/pkg/anime/eyes"
	"github.com/hourinX/gdenticon/v2/pkg/asset"
	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
	xdraw "golang.org/x/image/draw"
)

func TestEyesAreDeterministicAndFormatIndependent(t *testing.T) {
	first, err := Generate("eyes@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("eyes@example.com", GenerateOptions{Style: StyleStandard, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Eyes, second.Eyes) {
		t.Fatal("format changed deterministic eye geometry")
	}
}

func TestEyesRespectHeadAndStyleBoundaries(t *testing.T) {
	for _, style := range []Style{StyleStandard, StyleMoe} {
		for index := range 256 {
			avatar, err := Generate(fmt.Sprintf("eye-boundary-%d-%03d", style, index), GenerateOptions{Style: style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			params := avatar.Eyes.Params
			faceWidth := avatar.Head.Params.CheekWidth
			if params.Width*2+params.Gap > faceWidth*0.84 {
				t.Fatalf("style %d eyes exceed face width: %+v", style, params)
			}
			if params.IrisWidth >= params.Width || params.PupilScale < 0.28 || params.PupilScale > 0.36 {
				t.Fatalf("style %d has invalid iris proportions: %+v", style, params)
			}
			if params.MiddleThickness <= params.InnerThickness || params.MiddleThickness <= params.OuterThickness {
				t.Fatalf("style %d does not locally thicken the middle upper lash: %+v", style, params)
			}
			if params.LowerLidDepth <= 0 || params.LowerLidDepth >= params.EyeAperture*0.35 {
				t.Fatalf("style %d has a lower lid too flat or too deep: %+v", style, params)
			}
			if params.IrisVisibility < 0.82 || params.IrisVisibility > 0.98 {
				t.Fatalf("style %d has invalid iris visibility: %+v", style, params)
			}
			aspect := params.Height / params.Width
			if aspect < 0.50 || aspect > 1.05 {
				t.Fatalf("style %d eye aspect %.4f remains too flat or became excessive", style, aspect)
			}
			center := avatar.Construction.EyeCenter.X
			leftDistance := center - avatar.Eyes.Left.Center.X
			rightDistance := avatar.Eyes.Right.Center.X - center
			if difference := abs(leftDistance - rightDistance); difference > 1e-12 {
				t.Fatalf("style %d eyes are not coordinated around the center: %.12f", style, difference)
			}
		}
	}
}

func TestMoeEyesUseLargerVerticalProportions(t *testing.T) {
	standard, err := Generate("eye-style@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	moe, err := Generate("eye-style@example.com", GenerateOptions{Style: StyleMoe, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	standardRatio := standard.Eyes.Params.Height / standard.Head.Params.TotalHeight
	moeRatio := moe.Eyes.Params.Height / moe.Head.Params.TotalHeight
	if moeRatio <= standardRatio+0.025 {
		t.Fatalf("Moe eye ratio %.4f is not distinct from Standard %.4f", moeRatio, standardRatio)
	}
}

func TestEyeTopologySeparatesOpeningAndVisibleInk(t *testing.T) {
	for _, style := range []Style{StyleStandard, StyleMoe} {
		for index := range 64 {
			avatar, err := Generate(fmt.Sprintf("eye-topology-%d-%03d", style, index), GenerateOptions{Style: style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			for _, geometry := range []eyes.Geometry{avatar.Eyes.Left, avatar.Eyes.Right} {
				if len(geometry.OpeningPath.Commands) == 0 || geometry.OpeningPath.Commands[len(geometry.OpeningPath.Commands)-1].Kind != gdenticon.PathClose {
					t.Fatalf("style %d opening is not a closed clipping path", style)
				}
				if len(geometry.UpperInk) == 0 {
					t.Fatalf("style %d has no visible upper ink", style)
				}
				openingAnchor := geometry.OpeningPath.Commands[0].P1
				visibleStart := geometry.UpperInk[0].Commands[0].P1
				if abs(openingAnchor.X-visibleStart.X)+abs(openingAnchor.Y-visibleStart.Y) < 0.001 {
					t.Fatalf("style %d still shares its internal anchor with visible upper ink", style)
				}
				if len(geometry.LowerLines) < 2 || len(geometry.LowerLines) > 3 {
					t.Fatalf("style %d generated %d lower-lid and lash paths, want 2 to 3", style, len(geometry.LowerLines))
				}
			}
		}
	}
}

func TestEyesGenerateConcurrently(t *testing.T) {
	const workers = 32
	results := make([]EyesGeometry, workers)
	var group sync.WaitGroup
	for index := range workers {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			avatar, err := Generate("concurrent-eyes", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
			if err != nil {
				t.Errorf("Generate failed: %v", err)
				return
			}
			results[index] = avatar.Eyes
		}(index)
	}
	group.Wait()
	for index := 1; index < workers; index++ {
		if !reflect.DeepEqual(results[0], results[index]) {
			t.Fatalf("worker %d produced different eye geometry", index)
		}
	}
}

func TestRenderEyePreviewMatrices(t *testing.T) {
	outputDir := filepath.Join(os.TempDir(), asset.FolderName)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		style Style
	}{
		{name: "standard", style: StyleStandard},
		{name: "moe", style: StyleMoe},
	} {
		lineArtMatrix := image.NewRGBA(image.Rect(0, 0, 640, 640))
		structureMatrix := image.NewRGBA(image.Rect(0, 0, 640, 640))
		headMatrix := image.NewRGBA(image.Rect(0, 0, 640, 640))
		for index := range 25 {
			avatar, err := Generate(fmt.Sprintf("eye-matrix-%02d", index), GenerateOptions{Style: test.style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			lineArt := eyeLayerCanvas(128)
			eyes.RenderLineArt(lineArt, avatar.Eyes)
			structure := eyeLayerCanvas(128)
			eyes.Render(structure, avatar.Eyes)
			head := RenderDebug(avatar, 128)
			destination := image.Rect(index%5*128, index/5*128, index%5*128+128, index/5*128+128)
			draw.Draw(lineArtMatrix, destination, lineArt, image.Point{}, draw.Src)
			draw.Draw(structureMatrix, destination, structure, image.Point{}, draw.Src)
			draw.Draw(headMatrix, destination, head, image.Point{}, draw.Src)
		}
		writePNG(t, filepath.Join(outputDir, fmt.Sprintf("anime-eyes-%s-lineart-25.png", test.name)), lineArtMatrix)
		writePNG(t, filepath.Join(outputDir, fmt.Sprintf("anime-eyes-%s-structure-25.png", test.name)), structureMatrix)
		writePNG(t, filepath.Join(outputDir, fmt.Sprintf("anime-eyes-%s-head-debug-25.png", test.name)), headMatrix)
	}
	avatar, err := Generate("eye-detail@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	detail := image.NewRGBA(image.Rect(0, 0, 768, 768))
	gdenticon.FillPath(detail, fullCanvasPath(), color.RGBA{R: 245, G: 220, B: 203, A: 255})
	eyes.Render(detail, avatar.Eyes)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-detail.png"), detail)
	scleraDetail := image.NewRGBA(image.Rect(0, 0, 768, 768))
	gdenticon.FillPath(scleraDetail, fullCanvasPath(), color.RGBA{R: 245, G: 220, B: 203, A: 255})
	eyes.RenderScleraOnly(scleraDetail, avatar.Eyes)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-sclera-only.png"), scleraDetail)
	lineArtDetail := eyeLayerCanvas(768)
	eyes.RenderLineArt(lineArtDetail, avatar.Eyes)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-lineart-detail.png"), lineArtDetail)
	controlDetail := eyeLayerCanvas(768)
	eyes.RenderControlDebug(controlDetail, avatar.Eyes)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-controls.png"), controlDetail)
	upperInkDetail := eyeLayerCanvas(768)
	eyes.RenderUpperInk(upperInkDetail, avatar.Eyes)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-upper-ink.png"), upperInkDetail)
	openingDetail := eyeLayerCanvas(768)
	eyes.RenderOpeningDebug(openingDetail, avatar.Eyes)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-opening.png"), openingDetail)
	lowerDetail := eyeLayerCanvas(768)
	eyes.RenderLowerLines(lowerDetail, avatar.Eyes)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-lower-lines.png"), lowerDetail)
	fullSize := 1536
	innerSource := eyeLayerCanvas(fullSize)
	eyes.Render(innerSource, avatar.Eyes)
	innerCrop := image.Rect(int(float64(fullSize)*0.37), int(float64(fullSize)*0.27), int(float64(fullSize)*0.63), int(float64(fullSize)*0.43))
	innerDetail := image.NewRGBA(image.Rect(0, 0, 936, 576))
	xdraw.CatmullRom.Scale(innerDetail, innerDetail.Bounds(), innerSource, innerCrop, draw.Src, nil)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-inner-corners.png"), innerDetail)
	before := eyeLayerCanvas(768)
	eyes.RenderConnectedInnerDebug(before, avatar.Eyes)
	after := eyeLayerCanvas(768)
	eyes.Render(after, avatar.Eyes)
	comparison := image.NewRGBA(image.Rect(0, 0, 1536, 768))
	draw.Draw(comparison, image.Rect(0, 0, 768, 768), before, image.Point{}, draw.Src)
	draw.Draw(comparison, image.Rect(768, 0, 1536, 768), after, image.Point{}, draw.Src)
	writePNG(t, filepath.Join(outputDir, "anime-eyes-standard-inner-before-after.png"), comparison)
}

func eyeLayerCanvas(size int) *image.RGBA {
	result := image.NewRGBA(image.Rect(0, 0, size, size))
	gdenticon.FillPath(result, fullCanvasPath(), color.RGBA{R: 245, G: 220, B: 203, A: 255})
	return result
}

func writePNG(t *testing.T, path string, source image.Image) {
	t.Helper()
	var output bytes.Buffer
	if err := png.Encode(&output, source); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, output.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("generated eye preview: %s", path)
}
