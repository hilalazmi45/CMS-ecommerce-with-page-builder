package media

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"testing"
)

func picture(width, height int) *image.RGBA {
	result := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(result, image.Rect(0, 0, width/2, height), image.NewUniform(color.RGBA{255, 0, 0, 255}), image.Point{}, draw.Src)
	draw.Draw(result, image.Rect(width/2, 0, width, height), image.NewUniform(color.RGBA{0, 0, 255, 255}), image.Point{}, draw.Src)

	return result
}

func TestDetectReadsTheContent(t *testing.T) {
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, picture(4, 4), nil); err != nil {
		t.Fatal(err)
	}
	for content, want := range map[string]string{
		photo.String():                                   "jpg",
		"GIF89a\x01\x00\x01\x00":                         "gif",
		"%PDF-1.7\n":                                     "pdf",
		"RIFF\x24\x00\x00\x00WAVEfmt ":                   "wav",
		"\xff\xfb\x90\x64\x00\x00":                       "mp3",
		"\x00\x00\x00\x18ftypmp42\x00\x00\x00":           "mp4",
		`<svg xmlns="http://www.w3.org/2000/svg"></svg>`: "svg",
		`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"></svg>`: "svg",
		`<!-- a --><svg xmlns="http://www.w3.org/2000/svg"></svg>`:            "svg",
		"\xef\xbb\xbf<svg></svg>":                  "svg",
		`<!DOCTYPE svg PUBLIC "a" "b"><svg></svg>`: "svg",
		"<html><script>alert(1)</script></html>":   "",
		"<!DOCTYPE html><svg></svg>":               "",
		"<?php echo 1;":                            "",
		"MZ\x90\x00":                               "",
		"PK\x03\x04":                               "",
		"#!/bin/sh":                                "",
		"plain text":                               "",
		"":                                         "",
	} {
		if _, got := detect([]byte(content)); got != want {
			t.Errorf("detect(%.60q) = %q; want %q", content, got, want)
		}
	}
}

func TestShrinkKeepsColoursAndShape(t *testing.T) {
	for _, size := range [][4]int{{100, 50, 10, 5}, {1000, 333, 320, 107}, {7, 7, 3, 3}, {321, 1, 320, 1}} {
		small := shrink(picture(size[0], size[1]), size[2], size[3])
		if small.Rect.Dx() != size[2] || small.Rect.Dy() != size[3] {
			t.Fatalf("size = %v; want %v", small.Rect, size)
		}
		for y := range size[3] {
			if got := small.RGBAAt(0, y); got != (color.RGBA{255, 0, 0, 255}) {
				t.Errorf("%v: left at row %d = %v", size, y, got)
			}
			if got := small.RGBAAt(size[2]-1, y); got != (color.RGBA{0, 0, 255, 255}) {
				t.Errorf("%v: right at row %d = %v", size, y, got)
			}
		}
	}
}

func BenchmarkPhoto(b *testing.B) {
	photo := picture(4000, 3000)
	b.Run("shrink", func(b *testing.B) {
		for b.Loop() {
			shrink(photo, 1920, 1440)
		}
	})
	b.Run("webp", func(b *testing.B) {
		for b.Loop() {
			if _, err := asWebP(photo); err != nil {
				b.Fatal(err)
			}
		}
	})
}
