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

	"github.com/hourinX/gdenticon/v2/pkg/anime/hair"
	"github.com/hourinX/gdenticon/v2/pkg/asset"
)

func TestHairIsDeterministicAndFormatIndependent(t *testing.T) {
	first, err := Generate("hair@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("hair@example.com", GenerateOptions{Style: StyleStandard, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Hair, second.Hair) {
		t.Fatal("format changed deterministic hair geometry")
	}
}

func TestHairCapUsesBoundedHeadRelativeParameters(t *testing.T) {
	seen := [4]bool{}
	for _, style := range []Style{StyleStandard, StyleMoe} {
		for index := range 512 {
			avatar, err := Generate(fmt.Sprintf("hair-boundary-%d-%03d", style, index), GenerateOptions{Style: style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			params := avatar.Hair.Params
			seen[params.Topology] = true
			topRatio := params.TopVolume / avatar.Head.Params.TotalHeight
			sideRatio := params.SideVolume / avatar.Head.Params.CranialWidth
			if style == StyleStandard && (topRatio < 0.045 || topRatio > 0.075 || sideRatio < 0.025 || sideRatio > 0.055) {
				t.Fatalf("standard Hair Cap escaped bounds: top %.4f side %.4f", topRatio, sideRatio)
			}
			if style == StyleMoe && (topRatio < 0.065 || topRatio > 0.100 || sideRatio < 0.045 || sideRatio > 0.075) {
				t.Fatalf("moe Hair Cap escaped bounds: top %.4f side %.4f", topRatio, sideRatio)
			}
			if len(avatar.Hair.Geometry.Cap.Commands) == 0 {
				t.Fatal("generated an empty Hair Cap")
			}
		}
	}
	for topology, found := range seen {
		if !found {
			t.Fatalf("hair topology %d was never generated", topology)
		}
	}
}

func TestHairGeneratesConcurrently(t *testing.T) {
	const workers = 32
	results := make([]HairGeometry, workers)
	var group sync.WaitGroup
	for index := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			avatar, err := Generate("concurrent-hair", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
			if err != nil {
				t.Error(err)
				return
			}
			results[index] = avatar.Hair
		}()
	}
	group.Wait()
	for index := 1; index < workers; index++ {
		if !reflect.DeepEqual(results[0], results[index]) {
			t.Fatalf("worker %d produced different hair geometry", index)
		}
	}
}

func TestRenderHairCapPreviews(t *testing.T) {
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
			avatar, err := Generate(fmt.Sprintf("hair-matrix-%s-%02d", test.name, index), GenerateOptions{Style: test.style, Format: FormatPNG})
			if err != nil {
				t.Fatal(err)
			}
			cell := RenderDebug(avatar, 128)
			destination := image.Rect(index%5*128, index/5*128, index%5*128+128, index/5*128+128)
			draw.Draw(matrix, destination, cell, image.Point{}, draw.Src)
		}
		writePNG(t, filepath.Join(outputDir, fmt.Sprintf("anime-hair-%s-25.png", test.name)), matrix)
	}
	avatar, err := Generate("hair-cap-detail@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	capOnly := eyeLayerCanvas(512)
	hair.RenderCap(capOnly, avatar.Hair)
	writePNG(t, filepath.Join(outputDir, "anime-hair-cap-standard.png"), capOnly)
	writePNG(t, filepath.Join(outputDir, "anime-hair-standard-head-debug.png"), RenderDebug(avatar, 512))
}
