package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// SystemService exposes system dependency, GPU, and OCR model diagnostics.
type SystemService struct {
	depsOnce sync.Once
	deps     SystemDependencies
	gpuOnce  sync.Once
	gpu      GpuCapability
}

// NewSystemService creates a SystemService instance.
func NewSystemService() *SystemService {
	return &SystemService{}
}

// resolveBinary locates an external CLI binary across ~/.vidglyph/bin, PATH, and standard OS install dirs.
func resolveBinary(name string) (string, bool) {
	binName := name
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(binName), ".exe") {
		binName += ".exe"
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		managed := filepath.Join(home, ".vidglyph", "bin", binName)
		if info, statErr := os.Stat(managed); statErr == nil && !info.IsDir() {
			return managed, true
		}
	}

	if found, err := exec.LookPath(binName); err == nil {
		return found, true
	}

	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			filepath.Join("/opt/homebrew/bin", binName),
			filepath.Join("/usr/local/bin", binName),
			filepath.Join("/usr/bin", binName),
		}
	case "linux":
		candidates = []string{
			filepath.Join("/usr/local/bin", binName),
			filepath.Join("/usr/bin", binName),
			filepath.Join("/snap/bin", binName),
		}
	case "windows":
		candidates = []string{
			filepath.Join(`C:\ffmpeg\bin`, binName),
			filepath.Join(`C:\Program Files\Tesseract-OCR`, binName),
			filepath.Join(`C:\Program Files\ffmpeg\bin`, binName),
		}
	}

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, true
		}
	}
	return name, false
}

// CheckSystemDependencies checks ffmpeg, ffprobe, and tesseract availability (cached).
func (s *SystemService) CheckSystemDependencies() SystemDependencies {
	s.depsOnce.Do(func() {
		ffmpegPath, hasFFmpeg := resolveBinary("ffmpeg")
		_, hasFFprobe := resolveBinary("ffprobe")
		_, hasTess := resolveBinary("tesseract")

		ver := ""
		if hasFFmpeg {
			if out, err := exec.Command(ffmpegPath, "-version").Output(); err == nil {
				lines := strings.Split(string(out), "\n")
				if len(lines) > 0 {
					ver = strings.TrimSpace(lines[0])
				}
			}
		}

		s.deps = SystemDependencies{
			FFmpeg:    hasFFmpeg,
			FFprobe:   hasFFprobe,
			Tesseract: hasTess,
			FFmpegVer: ver,
		}
	})
	return s.deps
}

// CheckGpuCapability probes FFmpeg hardware acceleration backends (cached).
func (s *SystemService) CheckGpuCapability() GpuCapability {
	s.gpuOnce.Do(func() {
		ffmpegPath, ok := resolveBinary("ffmpeg")
		if !ok {
			s.gpu = GpuCapability{Available: false, Backends: []string{}, Preferred: "cpu"}
			return
		}
		out, err := exec.Command(ffmpegPath, "-hide_banner", "-hwaccels").Output()
		if err != nil {
			s.gpu = GpuCapability{Available: false, Backends: []string{}, Preferred: "cpu"}
			return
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

		s.gpu = GpuCapability{
			Available: len(backends) > 0,
			Backends:  backends,
			Preferred: preferred,
		}
	})
	return s.gpu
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
	tessPath, _ := resolveBinary("tesseract")
	out, err := exec.Command(tessPath, "--list-langs").Output()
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
