package service

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestParseFraction(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"30000/1001", 29.97002997002997},
		{"24/1", 24},
		{"60", 60},
		{"0/0", 0},
	}
	for _, tc := range cases {
		got := parseFraction(tc.in)
		if got < tc.want-0.01 || got > tc.want+0.01 {
			t.Fatalf("parseFraction(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestDetectSubtitleBandFromImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	// Draw high-contrast alternating pixels in bottom subtitle band (y=80..88)
	for y := 80; y <= 88; y++ {
		for x := 15; x <= 85; x++ {
			if x%2 == 0 {
				img.Set(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			} else {
				img.Set(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 255})
			}
		}
	}

	roi := detectSubtitleBandFromImage(img)
	if roi == nil {
		t.Fatal("expected non-nil DetectedROI")
	}
	if roi.Y < 70 || roi.Y > 85 {
		t.Fatalf("unexpected ROI Y: %v", roi.Y)
	}
	if roi.Confidence < 0.8 {
		t.Fatalf("unexpected ROI confidence: %v", roi.Confidence)
	}
}

func TestStorageServiceCRUDAndBundle(t *testing.T) {
	tmp := t.TempDir()
	store := &StorageService{baseDir: tmp}
	// Ensure subdirectories exist
	for _, sub := range []string{"projects", "batch"} {
		if err := os.MkdirAll(filepath.Join(tmp, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	proj := ProjectRecord{
		ID:         "proj-1",
		Name:       "Demo",
		VideoPath:  "/tmp/demo.mp4",
		DurationMs: 10000,
		Width:      1920,
		Height:     1080,
		FPS:        30,
		ROIJson:    `{"x":0.1,"y":0.8,"width":0.8,"height":0.15}`,
		CreatedAt:  1000,
		UpdatedAt:  2000,
	}
	subs := []SubtitleRecord{
		{
			ID:          "sub-1",
			ProjectID:   "proj-1",
			StartTimeMs: 500,
			EndTimeMs:   2500,
			TextRaw:     "Hello VidGlyph",
			Confidence:  0.96,
			CreatedAt:   1000,
		},
	}

	if err := store.SaveProject(proj, subs); err != nil {
		t.Fatalf("SaveProject failed: %v", err)
	}

	loaded, err := store.LoadProject("proj-1")
	if err != nil {
		t.Fatalf("LoadProject failed: %v", err)
	}
	if loaded.Project.Name != "Demo" || len(loaded.Subtitles) != 1 {
		t.Fatalf("unexpected loaded project: %+v", loaded)
	}

	list, err := store.ListProjects()
	if err != nil || len(list) != 1 {
		t.Fatalf("ListProjects failed: len=%d err=%v", len(list), err)
	}

	bundlePath := filepath.Join(tmp, "demo.vidglyph")
	if err := store.ExportProjectBundle("proj-1", bundlePath); err != nil {
		t.Fatalf("ExportProjectBundle failed: %v", err)
	}
	if err := store.DeleteProject("proj-1"); err != nil {
		t.Fatalf("DeleteProject failed: %v", err)
	}
	imported, err := store.ImportProjectBundle(bundlePath)
	if err != nil {
		t.Fatalf("ImportProjectBundle failed: %v", err)
	}
	if imported.Project.ID != "proj-1" || len(imported.Subtitles) != 1 {
		t.Fatalf("unexpected imported bundle: %+v", imported)
	}

	// Reject path traversal IDs
	badProj := proj
	badProj.ID = "../../evil"
	if err := store.SaveProject(badProj, subs); err == nil {
		t.Fatal("expected error for path traversal project ID in SaveProject")
	}
	if _, err := store.LoadProject("../evil"); err == nil {
		t.Fatal("expected error for path traversal project ID in LoadProject")
	}
	if err := store.DeleteProject("../evil"); err == nil {
		t.Fatal("expected error for path traversal project ID in DeleteProject")
	}
}

func TestKeyringFallbackRoundTrip(t *testing.T) {
	kr := NewKeyringService()
	if err := kr.SaveSecureCredential("test-api-key", "secret-val"); err != nil {
		t.Fatalf("SaveSecureCredential failed: %v", err)
	}
	val, err := kr.GetSecureCredential("test-api-key")
	if err != nil || val != "secret-val" {
		t.Fatalf("GetSecureCredential = %q, err=%v", val, err)
	}
	if err := kr.DeleteSecureCredential("test-api-key"); err != nil {
		t.Fatalf("DeleteSecureCredential failed: %v", err)
	}
}

func TestDownsamplePCM16Peaks(t *testing.T) {
	// 4 samples: 0, 16384, -32768, 8192 -> 2 buckets: [0.5, 1.0]
	pcm := []byte{
		0x00, 0x00, // 0
		0x00, 0x40, // 16384
		0x00, 0x80, // -32768
		0x00, 0x20, // 8192
	}
	peaks := downsamplePCM16Peaks(pcm, 2)
	if len(peaks) != 2 {
		t.Fatalf("expected 2 buckets, got %d", len(peaks))
	}
	if peaks[0] < 0.49 || peaks[0] > 0.51 {
		t.Fatalf("expected bucket 0 ~0.5, got %v", peaks[0])
	}
	if peaks[1] < 0.99 || peaks[1] > 1.01 {
		t.Fatalf("expected bucket 1 ~1.0, got %v", peaks[1])
	}
}
