package anime

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/hourinX/gdenticon/v2/pkg/asset"
)

func TestGenerate(t *testing.T) {
	avatar, err := Generate("hourinX", GenerateOptions{
		Style:  StyleStandard,
		Format: FormatPNG,
	})
	if err != nil {
		t.Fatal(err)
	}
	if avatar.Style != StyleStandard {
		t.Fatalf("style = %v, want %v", avatar.Style, StyleStandard)
	}
	if avatar.Format != FormatPNG {
		t.Fatalf("format = %v, want %v", avatar.Format, FormatPNG)
	}

	var output bytes.Buffer
	if err := png.Encode(&output, RenderDebug(avatar, 512)); err != nil {
		t.Fatal(err)
	}
	outputDir := filepath.Join(os.TempDir(), asset.FolderName)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	outputPath := filepath.Join(outputDir, "anime-head-debug.png")
	if err := os.WriteFile(outputPath, output.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("generated Anime head construction debug image: %s (%d bytes)", outputPath, output.Len())
}

func TestGenerateIsDeterministic(t *testing.T) {
	first, err := Generate("13800138000", GenerateOptions{Style: StyleMoe, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("13800138000", GenerateOptions{Style: StyleMoe, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("same identifier and options produced different avatars")
	}
}

func TestGenerateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name       string
		identifier string
		options    GenerateOptions
	}{
		{name: "empty identifier"},
		{name: "style", identifier: "user-1", options: GenerateOptions{Style: Style(255)}},
		{name: "format", identifier: "user-1", options: GenerateOptions{Format: Format("invalid")}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Generate(test.identifier, test.options); err == nil {
				t.Fatal("Generate succeeded with invalid input")
			}
		})
	}
}
