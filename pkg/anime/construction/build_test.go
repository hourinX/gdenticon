package construction

import "testing"

func TestBuildFrontConstruction(t *testing.T) {
	model := Model{
		CenterX: 0.5, TopY: 0.1, Height: 0.55, CranialWidth: 0.44,
		TempleWidth: 0.43, CheekWidth: 0.42, JawWidth: 0.35, ChinWidth: 0.18,
		JawTransition: 0.74, ChinLength: 0.035, CranialGuideRatio: 0.33,
		EyeRatio: 0.47, NoseRatio: 0.62, MouthRatio: 0.72, Depth: 0.18,
	}
	guides := Build(model, Pose{})
	for _, point := range guides.CenterLine.Points {
		if difference := point.X - model.CenterX; difference < -1e-12 || difference > 1e-12 {
			t.Fatalf("front center line escaped the center axis: %.12f", point.X)
		}
	}
	if !(guides.EyeCenter.Y < guides.NoseCenter.Y && guides.NoseCenter.Y < guides.MouthCenter.Y &&
		guides.MouthCenter.Y < guides.ChinCenter.Y) {
		t.Fatalf("construction baselines are unordered: %+v", guides)
	}
}
