// SPDX-License-Identifier: MIT
// Copyright (c) 2026 hourinX

package gdenticon

import (
	"io"
	"runtime"
	"testing"
)

var benchmarkIconSink Icon

var benchmarkPNG64Options = GenerateOptions{
	GridSize: 7,
	Mirror:   true,
	Style:    PatternBalanced,
	Digest:   SHA256,
	Format:   FormatPNG,
}

func BenchmarkPNG64Single(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		icon, err := Generate("first@example.com", benchmarkPNG64Options)
		if err != nil {
			b.Fatal(err)
		}
		if err := Write(io.Discard, icon, WriteOptions{Size: 64}); err != nil {
			b.Fatal(err)
		}
	}

	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "icons/s")
}

func BenchmarkPNG64Parallel8(b *testing.B) {
	b.ReportAllocs()
	b.SetParallelism(1)
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			icon, err := Generate("first@example.com", benchmarkPNG64Options)
			if err != nil {
				b.Error(err)
				return
			}
			if err := Write(io.Discard, icon, WriteOptions{Size: 64}); err != nil {
				b.Error(err)
				return
			}
		}
	})

	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "icons/s")
}

func BenchmarkGenerate(b *testing.B) {
	tests := []struct {
		name string
		opts GenerateOptions
	}{
		{
			name: "Grid5BalancedMD5",
			opts: GenerateOptions{
				GridSize: 5,
				Mirror:   true,
				Style:    PatternBalanced,
				Digest:   MD5,
				Format:   FormatPNG,
			},
		},
		{
			name: "Grid7BalancedSHA256",
			opts: GenerateOptions{
				GridSize: 7,
				Mirror:   true,
				Style:    PatternBalanced,
				Digest:   SHA256,
				Format:   FormatPNG,
			},
		},
		{
			name: "Grid7ClassicSHA256",
			opts: GenerateOptions{
				GridSize: 7,
				Mirror:   true,
				Style:    PatternClassic,
				Digest:   SHA256,
				Format:   FormatPNG,
			},
		},
		{
			name: "Grid11BalancedSHA256",
			opts: GenerateOptions{
				GridSize: 11,
				Mirror:   true,
				Style:    PatternBalanced,
				Digest:   SHA256,
				Format:   FormatPNG,
			},
		},
		{
			name: "Grid32BalancedSHA256",
			opts: GenerateOptions{
				GridSize: 32,
				Mirror:   true,
				Style:    PatternBalanced,
				Digest:   SHA256,
				Format:   FormatPNG,
			},
		},
		{
			name: "Grid64BalancedSHA256",
			opts: GenerateOptions{
				GridSize: 64,
				Mirror:   true,
				Style:    PatternBalanced,
				Digest:   SHA256,
				Format:   FormatPNG,
			},
		},
		{
			name: "Grid64ClassicSHA256",
			opts: GenerateOptions{
				GridSize: 64,
				Mirror:   true,
				Style:    PatternClassic,
				Digest:   SHA256,
				Format:   FormatPNG,
			},
		},
	}

	for _, test := range tests {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				icon, err := Generate("first@example.com", test.opts)
				if err != nil {
					b.Fatal(err)
				}
				benchmarkIconSink = icon
			}
		})
	}
}

func BenchmarkWrite(b *testing.B) {
	formats := []Format{
		FormatPNG,
		FormatSVG,
		FormatJPEG,
		FormatGIF,
		FormatBMP,
		FormatTIFF,
	}

	sizes := []int{64, 128, 256, 512, 1024}

	for _, format := range formats {
		b.Run(string(format), func(b *testing.B) {
			icon, err := Generate("first@example.com", GenerateOptions{
				GridSize: 7,
				Mirror:   true,
				Style:    PatternBalanced,
				Digest:   SHA256,
				Format:   format,
			})
			if err != nil {
				b.Fatal(err)
			}

			for _, size := range sizes {
				b.Run(sizeName(size), func(b *testing.B) {
					b.ReportAllocs()

					opts := WriteOptions{
						Size:        size,
						JPEGQuality: 90,
					}

					for b.Loop() {
						if err := Write(io.Discard, icon, opts); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}

func BenchmarkRaster(b *testing.B) {
	icon, err := Generate("first@example.com", GenerateOptions{
		GridSize: 7,
		Mirror:   true,
		Style:    PatternBalanced,
		Digest:   SHA256,
		Format:   FormatPNG,
	})
	if err != nil {
		b.Fatal(err)
	}

	for _, size := range []int{64, 256, 1024} {
		b.Run("Paletted"+sizeName(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				runtime.KeepAlive(rasterPaletted(icon, size))
			}
		})
		b.Run("RGBA"+sizeName(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				runtime.KeepAlive(rasterRGBA(icon, size))
			}
		})
		b.Run("NRGBA"+sizeName(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				runtime.KeepAlive(rasterNRGBA(icon, size))
			}
		})
	}

	grid64Icon, err := Generate("first@example.com", GenerateOptions{
		GridSize: 64,
		Mirror:   true,
		Style:    PatternClassic,
		Digest:   SHA256,
		Format:   FormatPNG,
	})
	if err != nil {
		b.Fatal(err)
	}
	b.Run("Paletted64Grid64", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			runtime.KeepAlive(rasterPaletted(grid64Icon, 64))
		}
	})
}

func BenchmarkWriteGrid64(b *testing.B) {
	icon, err := Generate("first@example.com", GenerateOptions{
		GridSize: 64,
		Mirror:   true,
		Style:    PatternClassic,
		Digest:   SHA256,
		Format:   FormatPNG,
	})
	if err != nil {
		b.Fatal(err)
	}

	for _, format := range []Format{FormatPNG, FormatGIF, FormatBMP, FormatTIFF} {
		b.Run(string(format), func(b *testing.B) {
			b.ReportAllocs()
			formatted := icon
			formatted.Format = format
			for b.Loop() {
				if err := Write(io.Discard, formatted, WriteOptions{Size: 64}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkGenerateAndWrite(b *testing.B) {
	tests := []struct {
		name   string
		format Format
		size   int
	}{
		{name: "PNG256", format: FormatPNG, size: 256},
		{name: "PNG512", format: FormatPNG, size: 512},
		{name: "SVG256", format: FormatSVG, size: 256},
		{name: "JPEG256", format: FormatJPEG, size: 256},
	}

	for _, test := range tests {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				icon, err := Generate("first@example.com", GenerateOptions{
					GridSize: 7,
					Mirror:   true,
					Style:    PatternBalanced,
					Digest:   SHA256,
					Format:   test.format,
				})
				if err != nil {
					b.Fatal(err)
				}

				if err := Write(io.Discard, icon, WriteOptions{
					Size:        test.size,
					JPEGQuality: 90,
				}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkGenerateAndWriteParallel(b *testing.B) {
	opts := GenerateOptions{
		GridSize: 7,
		Mirror:   true,
		Style:    PatternBalanced,
		Digest:   SHA256,
		Format:   FormatPNG,
	}

	b.ReportAllocs()
	b.SetParallelism(1)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			icon, err := Generate("first@example.com", opts)
			if err != nil {
				b.Error(err)
				return
			}

			if err := Write(io.Discard, icon, WriteOptions{
				Size: 256,
			}); err != nil {
				b.Error(err)
				return
			}

			runtime.KeepAlive(icon)
		}
	})
}

func sizeName(size int) string {
	switch size {
	case 64:
		return "64"
	case 128:
		return "128"
	case 256:
		return "256"
	case 512:
		return "512"
	case 1024:
		return "1024"
	default:
		return "other"
	}
}
