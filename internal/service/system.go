package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// SystemService exposes system dependency, GPU, and OCR model diagnostics.
type SystemService struct{}

// NewSystemService creates a SystemService instance.
func NewSystemService() *SystemService {
	return &SystemService{}
}

// CheckSystemDependencies checks ffmpeg, ffprobe, and tesseract availability.
func (s *SystemService) CheckSystemDependencies() SystemDependencies {
	_, ffmpegErr := exec.LookPath("ffmpeg")
	_, ffprobeErr := exec.LookPath("ffprobe")
	_, tessErr := exec.LookPath("tesseract")

	ver := ""
	if ffmpegErr == nil {
		if out, err := exec.Command("ffmpeg", "-version").Output(); err == nil {
			lines := strings.Split(string(out), "\n")
			if len(lines) > 0 {
				ver = strings.TrimSpace(lines[0])
			}
		}
	}

	return SystemDependencies{
		FFmpeg:    ffmpegErr == nil,
		FFprobe:   ffprobeErr == nil,
		Tesseract: tessErr == nil,
		FFmpegVer: ver,
	}
}

// CheckGpuCapability probes FFmpeg hardware acceleration backends.
func (s *SystemService) CheckGpuCapability() GpuCapability {
	out, err := exec.Command("ffmpeg", "-hide_banner", "-hwaccels").Output()
	if err != nil {
		return GpuCapability{Available: false, Backends: []string{}, Preferred: "cpu"}
	}

	var backends []string
	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "Hardware acceleration") {
			continue
		}
		backends = append(backends, trimmed)
	}

	preferred := "cpu"
	for _, b := range backends {
		if runtime.GOOS == "darwin" && b == "videotoolbox" {
			preferred = "videotoolbox"
			break
		}
		if runtime.GOOS == "windows" && (b == "cuda" || b == "d3d11va" || b == "qsv") {
			preferred = b
			break
		}
		if runtime.GOOS == "linux" && (b == "cuda" || b == "vaapi") {
			preferred = b
			break
		}
	}

	return GpuCapability{
		Available: len(backends) > 0,
		Backends:  backends,
		Preferred: preferred,
	}
}

// CheckNativeOcrReady inspects local ONNX PP-OCR model directory.
func (s *SystemService) CheckNativeOcrReady() NativeOcrStatus {
	home, _ := os.UserHomeDir()
	modelDir := filepath.Join(home, ".vidglyph", "models")
	detPath := filepath.Join(modelDir, "ch_PP-OCRv4_det_infer.onnx")
	recPath := filepath.Join(modelDir, "ch_PP-OCRv4_rec_infer.onnx")

	_, detErr := os.Stat(detPath)
	_, recErr := os.Stat(recPath)
	detExists := detErr == nil
	recExists := recErr == nil

	return NativeOcrStatus{
		Ready:     detExists && recExists,
		DetExists: detExists,
		RecExists: recExists,
		ModelDir:  modelDir,
	}
}

// GetTesseractLanguages lists installed Tesseract OCR language packs.
func (s *SystemService) GetTesseractLanguages() ([]string, error) {
	out, err := exec.Command("tesseract", "--list-langs").Output()
	if err != nil {
		return []string{}, err
	}
	var langs []string
	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "List of available languages") {
			continue
		}
		langs = append(langs, trimmed)
	}
	return langs, nil
}
