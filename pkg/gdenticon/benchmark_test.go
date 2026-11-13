// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon_test

import (
	"io"
	"runtime"
	"testing"
	"time"

	"github.com/hourinX/gdenticon/v2/pkg/gdenticon"
	"github.com/hourinX/gdenticon/v2/pkg/pixel"
)

var benchmarkAvatarSink pixel.Icon

var benchmarkPixelPNG64Options = pixel.GenerateOptions{
	GridSize: 5,
	Mirror:   true,
	Style:    pixel.PatternBalanced,
	Digest:   gdenticon.SHA256,
	Format:   gdenticon.FormatPNG,
}

func BenchmarkPNG64Single(b *testing.B) {
	benchmarkGenerateAndWrite(b, benchmarkPixelPNG64Options, gdenticon.WriteOptions{Size: 64})
}

func BenchmarkPNG64Parallel8(b *testing.B) {
	if runtime.GOMAXPROCS(0) != 8 {
		b.Skip("run with -cpu=8")
	}
	benchmarkGenerateAndWriteParallel(b, benchmarkPixelPNG64Options, gdenticon.WriteOptions{Size: 64})
}

func BenchmarkGenerate(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		avatar, err := pixel.Generate("first@example.com", benchmarkPixelPNG64Options)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkAvatarSink = avatar
	}
}

func BenchmarkWrite(b *testing.B) {
	avatar, err := pixel.Generate("first@example.com", benchmarkPixelPNG64Options)
	if err != nil {
		b.Fatal(err)
	}

	tests := []struct {
		name   string
		format gdenticon.Format
		size   int
	}{
		{name: "Pixel/PNG64", format: gdenticon.FormatPNG, size: 64},
		{name: "Pixel/PNG256", format: gdenticon.FormatPNG, size: 256},
		{name: "Pixel/SVG256", format: gdenticon.FormatSVG, size: 256},
		{name: "Pixel/JPEG256", format: gdenticon.FormatJPEG, size: 256},
		{name: "Pixel/GIF256", format: gdenticon.FormatGIF, size: 256},
		{name: "Pixel/BMP256", format: gdenticon.FormatBMP, size: 256},
		{name: "Pixel/TIFF256", format: gdenticon.FormatTIFF, size: 256},
	}

	for _, test := range tests {
		b.Run(test.name, func(b *testing.B) {
			avatar.Format = test.format
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if err := pixel.Write(io.Discard, avatar, gdenticon.WriteOptions{Size: test.size}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func benchmarkGenerateAndWrite(b *testing.B, generate pixel.GenerateOptions, write gdenticon.WriteOptions) {
	b.Helper()
	b.ReportAllocs()
	started := time.Now()
	b.ResetTimer()
	for range b.N {
		avatar, err := pixel.Generate("first@example.com", generate)
		if err != nil {
			b.Fatal(err)
		}
		if err := pixel.Write(io.Discard, avatar, write); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/time.Since(started).Seconds(), "icons/s")
}

func benchmarkGenerateAndWriteParallel(b *testing.B, generate pixel.GenerateOptions, write gdenticon.WriteOptions) {
	b.Helper()
	b.ReportAllocs()
	b.SetParallelism(1)
	started := time.Now()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			avatar, err := pixel.Generate("first@example.com", generate)
			if err != nil {
				b.Error(err)
				return
			}
			if err := pixel.Write(io.Discard, avatar, write); err != nil {
				b.Error(err)
				return
			}
		}
	})
	b.StopTimer()
	b.ReportMetric(float64(b.N)/time.Since(started).Seconds(), "icons/s")
}
