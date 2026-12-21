package service

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// VideoService handles FFprobe metadata, FFmpeg zero-disk frame extraction, scene detection, and Auto-ROI.
type VideoService struct{}

// NewVideoService creates a VideoService instance.
func NewVideoService() *VideoService {
	return &VideoService{}
}

type ffprobeOutput struct {
	Streams []struct {
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		CodecName  string `json:"codec_name"`
		RFrameRate string `json:"r_frame_rate"`
		NbFrames   string `json:"nb_frames"`
		Duration   string `json:"duration"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// GetVideoMetadata inspects video dimensions, duration, FPS, and codec via ffprobe.
func (v *VideoService) GetVideoMetadata(filePath string) (*NativeVideoMetadata, error) {
	ffprobePath, _ := resolveBinary("ffprobe")
	cmd := exec.Command(
		ffprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		"-select_streams", "v:0",
		filePath,
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	var parsed ffprobeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return nil, fmt.Errorf("ffprobe parse failed: %w", err)
	}
	if len(parsed.Streams) == 0 {
		return nil, fmt.Errorf("no video stream found in %s", filePath)
	}

	stream := parsed.Streams[0]
	duration, _ := strconv.ParseFloat(stream.Duration, 64)
	if duration == 0 {
		duration, _ = strconv.ParseFloat(parsed.Format.Duration, 64)
	}
	fps := parseFraction(stream.RFrameRate)
	totalFrames, _ := strconv.ParseInt(stream.NbFrames, 10, 64)
	if totalFrames == 0 && duration > 0 && fps > 0 {
		totalFrames = int64(duration * fps)
	}

	return &NativeVideoMetadata{
		Path:        filePath,
		Width:       stream.Width,
		Height:      stream.Height,
		Duration:    duration,
		FPS:         fps,
		TotalFrames: totalFrames,
		Codec:       stream.CodecName,
	}, nil
}

// ExtractFrameAtTime decodes a single frame into memory via FFmpeg stdout pipe as base64 PNG.
func (v *VideoService) ExtractFrameAtTime(filePath string, timestamp float64) (string, error) {
	raw, err := v.extractFramePNGBytes(filePath, timestamp)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw), nil
}

func (v *VideoService) extractFramePNGBytes(filePath string, timestamp float64) ([]byte, error) {
	ts := fmt.Sprintf("%.3f", timestamp)
	ffmpegPath, _ := resolveBinary("ffmpeg")
	cmd := exec.Command(
		ffmpegPath,
		"-hide_banner",
		"-loglevel", "error",
		"-ss", ts,
		"-i", filePath,
		"-frames:v", "1",
		"-f", "image2pipe",
		"-vcodec", "png",
		"pipe:1",
	)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg frame extraction failed: %w", err)
	}
	return stdout.Bytes(), nil
}

var (
	showinfoFrameRe = regexp.MustCompile(`n:\s*(\d+)`)
	showinfoTimeRe  = regexp.MustCompile(`pts_time:([0-9.]+)`)
)

// DetectScenes uses FFmpeg scene-change filter to locate cut timestamps.
func (v *VideoService) DetectScenes(filePath string, config SceneDetectionConfig) ([]SceneChange, error) {
	thresh := config.Threshold
	if thresh <= 0 {
		thresh = 27
	}
	// Map PySceneDetect scale (0..100, default 27) to FFmpeg scene score (0..1, ~0.30)
	ffThresh := math.Min(0.9, math.Max(0.05, thresh/90.0))
	filter := fmt.Sprintf("select='gt(scene,%.3f)',showinfo", ffThresh)

	ffmpegPath, _ := resolveBinary("ffmpeg")
	cmd := exec.Command(
		ffmpegPath,
		"-hide_banner",
		"-i", filePath,
		"-vf", filter,
		"-f", "null",
		"-",
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg scene detect failed: %w", err)
	}

	var scenes []SceneChange
	for _, line := range strings.Split(stderr.String(), "\n") {
		if !strings.Contains(line, "Parsed_showinfo") {
			continue
		}
		tm := showinfoTimeRe.FindStringSubmatch(line)
		if len(tm) < 2 {
			continue
		}
		ts, _ := strconv.ParseFloat(tm[1], 64)
		var frameIdx int64
		if fm := showinfoFrameRe.FindStringSubmatch(line); len(fm) >= 2 {
			frameIdx, _ = strconv.ParseInt(fm[1], 10, 64)
		}
		scenes = append(scenes, SceneChange{
			FrameIndex: frameIdx,
			Timestamp:  ts,
			Similarity: 1.0 - ffThresh,
		})
	}
	return scenes, nil
}

// AutoDetectROI analyzes horizontal edge density in the lower frame region to locate subtitle bands (percent 0..100).
func (v *VideoService) AutoDetectROI(filePath string, timestamp float64, width int, height int) (*DetectedROI, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid video dimensions: %dx%d", width, height)
	}

	rawPNG, err := v.extractFramePNGBytes(filePath, timestamp)
	if err == nil && len(rawPNG) > 0 {
		if img, decErr := png.Decode(bytes.NewReader(rawPNG)); decErr == nil {
			if roi := detectSubtitleBandFromImage(img); roi != nil {
				return roi, nil
			}
		}
	}

	return &DetectedROI{
		X:          10.0,
		Y:          78.0,
		Width:      80.0,
		Height:     16.0,
		Confidence: 0.72,
	}, nil
}

func detectSubtitleBandFromImage(img image.Image) *DetectedROI {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < 16 || h < 16 {
		return nil
	}

	startY := int(float64(h) * 0.55)
	rowEnergy := make([]float64, h-startY)
	maxEnergy := 0.0

	for y := startY; y < h-1; y++ {
		var energy float64
		for x := int(float64(w) * 0.1); x < int(float64(w)*0.9); x += 2 {
			r1, g1, b1, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			r2, g2, b2, _ := img.At(bounds.Min.X+x+1, bounds.Min.Y+y).RGBA()
			l1 := float64(r1+g1+b1) / 3.0
			l2 := float64(r2+g2+b2) / 3.0
			energy += math.Abs(l1 - l2)
		}
		rowEnergy[y-startY] = energy
		if energy > maxEnergy {
			maxEnergy = energy
		}
	}

	if maxEnergy <= 0 {
		return nil
	}

	threshold := maxEnergy * 0.45
	minRow, maxRow := -1, -1
	for i, e := range rowEnergy {
		if e >= threshold {
			if minRow == -1 {
				minRow = i
			}
			maxRow = i
		}
	}
	if minRow == -1 || maxRow <= minRow {
		return nil
	}

	yPct := math.Max(50, float64(startY+minRow)/float64(h)*100.0-2.0)
	hPct := math.Min(98-yPct, math.Max(10.0, float64(maxRow-minRow)/float64(h)*100.0+4.0))

	return &DetectedROI{
		X:          10.0,
		Y:          math.Round(yPct*100) / 100,
		Width:      80.0,
		Height:     math.Round(hPct*100) / 100,
		Confidence: 0.88,
	}
}

func parseFraction(s string) float64 {
	parts := strings.Split(s, "/")
	if len(parts) == 2 {
		num, err1 := strconv.ParseFloat(parts[0], 64)
		den, err2 := strconv.ParseFloat(parts[1], 64)
		if err1 == nil && err2 == nil && den > 0 {
			return num / den
		}
	}
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// ExtractAudioWaveform decodes mono PCM via FFmpeg stdout pipe and returns normalized peak amplitudes (0..1).
func (v *VideoService) ExtractAudioWaveform(filePath string, buckets int) ([]float64, error) {
	if buckets <= 0 {
		buckets = 140
	}
	if buckets > 2000 {
		buckets = 2000
	}

	ffmpegPath, _ := resolveBinary("ffmpeg")
	cmd := exec.Command(
		ffmpegPath,
		"-hide_banner",
		"-loglevel", "error",
		"-i", filePath,
		"-vn",
		"-ac", "1",
		"-ar", "4000",
		"-f", "s16le",
		"pipe:1",
	)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg audio waveform extraction failed: %w", err)
	}
	return downsamplePCM16Peaks(stdout.Bytes(), buckets), nil
}

func downsamplePCM16Peaks(pcm []byte, buckets int) []float64 {
	if buckets <= 0 {
		return nil
	}
	totalSamples := len(pcm) / 2
	out := make([]float64, buckets)
	if totalSamples == 0 {
		return out
	}

	maxPeak := 0.0
	for b := 0; b < buckets; b++ {
		start := (b * totalSamples) / buckets
		end := ((b + 1) * totalSamples) / buckets
		if end <= start {
			end = start + 1
		}
		if end > totalSamples {
			end = totalSamples
		}
		var peak uint16
		for i := start; i < end; i++ {
			sample := int16(binary.LittleEndian.Uint16(pcm[i*2 : i*2+2]))
			var abs uint16
			if sample < 0 {
				if sample == -32768 {
					abs = 32768
				} else {
					abs = uint16(-sample)
				}
			} else {
				abs = uint16(sample)
			}
			if abs > peak {
				peak = abs
			}
		}
		val := float64(peak) / 32768.0
		out[b] = val
		if val > maxPeak {
			maxPeak = val
		}
	}

	if maxPeak > 0.01 {
		for i := range out {
			out[i] = math.Min(1.0, out[i]/maxPeak)
		}
	}
	return out
}
