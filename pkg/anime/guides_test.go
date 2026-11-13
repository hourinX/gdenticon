package anime

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
)

func TestHeadConstructionIsDeterministic(t *testing.T) {
	first, err := Generate("construction@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("construction@example.com", GenerateOptions{Style: StyleStandard, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Construction, second.Construction) {
		t.Fatal("format changed head construction geometry")
	}
}

func TestHeadConstructionUsesFrontPoseAndOrderedBaselines(t *testing.T) {
	for _, style := range []Style{StyleStandard, StyleMoe} {
		avatar, err := Generate("guide-order@example.com", GenerateOptions{Style: style, Format: FormatPNG})
		if err != nil {
			t.Fatal(err)
		}
		guides := avatar.Construction
		if guides.Pose.Yaw != 0 || guides.Pose.Pitch != 0 || guides.Pose.Roll != 0 {
			t.Fatalf("style %d did not use the phase-two front pose: %+v", style, guides.Pose)
		}
		if !(guides.EyeCenter.Y < guides.NoseCenter.Y && guides.NoseCenter.Y < guides.MouthCenter.Y &&
			guides.MouthCenter.Y < guides.ChinCenter.Y) {
			t.Fatalf("style %d has unordered facial baselines: %+v", style, guides)
		}
		if len(guides.CenterLine.Points) == 0 || len(guides.Cranial.Points) == 0 ||
			len(guides.Eyes.Points) == 0 || len(guides.Nose.Points) == 0 || len(guides.Mouth.Points) == 0 {
			t.Fatalf("style %d has an empty construction guide", style)
		}
	}
}

func TestStandardAndMoeUseDifferentFacialLayoutRules(t *testing.T) {
	standard, err := Generate("style-layout@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	moe, err := Generate("style-layout@example.com", GenerateOptions{Style: StyleMoe, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	standardEyeRatio := (standard.Construction.EyeCenter.Y - standard.Head.Params.TopY) / standard.Head.Params.TotalHeight
	moeEyeRatio := (moe.Construction.EyeCenter.Y - moe.Head.Params.TopY) / moe.Head.Params.TotalHeight
	if moeEyeRatio <= standardEyeRatio {
		t.Fatalf("Moe eye ratio %.4f is not below Standard eye ratio %.4f", moeEyeRatio, standardEyeRatio)
	}
}

func TestFacialBaselinesStayNearStyleReferences(t *testing.T) {
	for _, test := range []struct {
		style Style
		eye   float64
		nose  float64
		mouth float64
	}{
		{style: StyleStandard, eye: standardEyeBaseline, nose: standardNoseBaseline, mouth: standardMouthBaseline},
		{style: StyleMoe, eye: moeEyeBaseline, nose: moeNoseBaseline, mouth: moeMouthBaseline},
	} {
		for index := range 256 {
			root := newRootSeed(fmt.Sprintf("facial-layout-%d-%03d", test.style, index))
			head := generateHeadParams(root, test.style)
			guides := buildHeadConstruction(root, test.style, head)
			modelRatios := []struct {
				name     string
				actual   float64
				expected float64
			}{
				{name: "eye", actual: guideModelRatio(guides.EyeCenter, head), expected: test.eye},
				{name: "nose", actual: guideModelRatio(guides.NoseCenter, head), expected: test.nose},
				{name: "mouth", actual: guideModelRatio(guides.MouthCenter, head), expected: test.mouth},
			}
			for _, ratio := range modelRatios {
				if difference := abs(ratio.actual - ratio.expected); difference > facialBaselineVariation+0.035 {
					t.Fatalf("style %d %s ratio %.4f escaped baseline %.4f", test.style, ratio.name, ratio.actual, ratio.expected)
				}
			}
			mouthToChin := (guides.ChinCenter.Y - guides.MouthCenter.Y) / head.TotalHeight
			if mouthToChin < 0.15 || mouthToChin > 0.27 {
				t.Fatalf("style %d mouth-to-chin ratio %.4f is outside the quality boundary", test.style, mouthToChin)
			}
		}
	}
}

func guideModelRatio(point gdenticon.Point, head HeadParams) float64 {
	return (point.Y - head.TopY) / head.TotalHeight
}
