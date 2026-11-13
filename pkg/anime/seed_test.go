package anime

import "testing"

func TestRootSeedIsDeterministic(t *testing.T) {
	first := newRootSeed("user@example.com")
	second := newRootSeed("user@example.com")
	if first != second {
		t.Fatal("same identifier produced different root seeds")
	}
	if first == newRootSeed("another@example.com") {
		t.Fatal("different identifiers produced the same root seed")
	}
}

func TestSeedDomainsAreIndependent(t *testing.T) {
	root := newRootSeed("user@example.com")
	face := root.derive("face")
	hair := root.derive("hair")
	if face == hair {
		t.Fatal("different domains produced the same seed")
	}
	if face != root.derive("face") {
		t.Fatal("same domain produced different seeds")
	}
}

func TestSeedSamplingIsStableAndBounded(t *testing.T) {
	domain := newRootSeed("user@example.com").derive("face")
	for index := uint32(0); index < 128; index++ {
		value := domain.unit(index)
		if value < 0 || value >= 1 {
			t.Fatalf("unit(%d) = %f, want [0, 1)", index, value)
		}
		if got := domain.choice(index, 7); got < 0 || got >= 7 {
			t.Fatalf("choice(%d, 7) = %d", index, got)
		}
	}
}

func TestStyleAndFormatDoNotChangeRootSeed(t *testing.T) {
	standard, err := Generate("user@example.com", GenerateOptions{Style: StyleStandard, Format: FormatPNG})
	if err != nil {
		t.Fatal(err)
	}
	moe, err := Generate("user@example.com", GenerateOptions{Style: StyleMoe, Format: FormatSVG})
	if err != nil {
		t.Fatal(err)
	}
	if standard.seed != moe.seed {
		t.Fatal("style or format changed the identifier root seed")
	}
}
