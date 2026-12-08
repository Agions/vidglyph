package service

import (
	"bufio"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"
)

func TestReadNextPNGStream(t *testing.T) {
	var stream bytes.Buffer
	for i := 0; i < 3; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 8, 8))
		img.Set(0, 0, color.RGBA{R: uint8(i * 40), G: 100, B: 200, A: 255})
		if err := png.Encode(&stream, img); err != nil {
			t.Fatal(err)
		}
	}

	r := bufio.NewReader(&stream)
	count := 0
	for {
		frame, err := readNextPNG(r)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("readNextPNG failed at frame %d: %v", count, err)
		}
		if _, err := png.Decode(bytes.NewReader(frame)); err != nil {
			t.Fatalf("decoded frame %d invalid PNG: %v", count, err)
		}
		count++
	}
	if count != 3 {
		t.Fatalf("expected 3 PNG frames, got %d", count)
	}
}

func TestComputeLumaDiffAndSimilarity(t *testing.T) {
	imgA := image.NewRGBA(image.Rect(0, 0, 32, 16))
	imgB := image.NewRGBA(image.Rect(0, 0, 32, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 32; x++ {
			imgA.Set(x, y, color.RGBA{R: 10, G: 10, B: 10, A: 255})
			imgB.Set(x, y, color.RGBA{R: 200, G: 200, B: 200, A: 255})
		}
	}

	lumaA := downsampleLuma(imgA, 32, 16)
	lumaB := downsampleLuma(imgB, 32, 16)
	if diff := computeLumaDiff(lumaA, lumaA); diff != 0 {
		t.Fatalf("expected 0 diff for identical frames, got %v", diff)
	}
	if diff := computeLumaDiff(lumaA, lumaB); diff < 150 {
		t.Fatalf("expected large diff between dark and bright frames, got %v", diff)
	}

	if sim := textSimilarity("你好世界", "你好世界!"); sim < 0.8 {
		t.Fatalf("expected high similarity, got %v", sim)
	}
	if sim := textSimilarity("hello", "world"); sim > 0.5 {
		t.Fatalf("expected low similarity, got %v", sim)
	}
}
