package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var pngSignature = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

// PipelineService orchestrates concurrent FFmpeg pipe decoding, frame-diff skipping, and OCR.
type PipelineService struct {
	app    *application.App
	video  *VideoService
	system *SystemService
	mu     sync.Mutex
	tasks  map[string]context.CancelFunc
	nextID int64
}

// NewPipelineService creates a PipelineService instance.
func NewPipelineService() *PipelineService {
	return &PipelineService{
		video:  NewVideoService(),
		system: NewSystemService(),
		tasks:  make(map[string]context.CancelFunc),
	}
}

// SetApp attaches the Wails application instance for event emission.
func (p *PipelineService) SetApp(app *application.App) {
	p.app = app
}

// StartNativePipeline launches a cancellable background extraction pipeline.
func (p *PipelineService) StartNativePipeline(req NativePipelineRequest) (string, error) {
	p.mu.Lock()
	taskID := req.TaskID
	if taskID == "" {
		p.nextID++
		taskID = fmt.Sprintf("go-task-%d-%d", time.Now().UnixMilli(), p.nextID)
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.tasks[taskID] = cancel
	p.mu.Unlock()

	go p.runPipeline(ctx, taskID, req)
	return taskID, nil
}

// CancelNativePipeline cancels an active extraction task.
func (p *PipelineService) CancelNativePipeline(taskID string) {
	p.mu.Lock()
	cancel, ok := p.tasks[taskID]
	if ok {
		delete(p.tasks, taskID)
	}
	p.mu.Unlock()
	if ok && cancel != nil {
		cancel()
	}
}

func (p *PipelineService) emit(name string, payload map[string]any) {
	if p.app != nil {
		p.app.Event.Emit(name, payload)
	}
}

func (p *PipelineService) runPipeline(ctx context.Context, taskID string, req NativePipelineRequest) {
	defer func() {
		p.mu.Lock()
		delete(p.tasks, taskID)
		p.mu.Unlock()
	}()

	startWall := time.Now()

	meta, err := p.video.GetVideoMetadata(req.VideoPath)
	if err != nil {
		p.emit("vidglyph://pipeline-finished", map[string]any{
			"taskId":       taskID,
			"status":       "error",
			"errorMessage": fmt.Sprintf("无法读取视频元数据: %v", err),
			"elapsedMs":    time.Since(startWall).Milliseconds(),
		})
		return
	}

	sampleInterval := req.SampleInterval
	if sampleInterval <= 0 {
		sampleInterval = 1.0
	}
	startTime := math.Max(0, req.StartTime)
	endTime := req.EndTime
	if endTime <= 0 || endTime > meta.Duration {
		endTime = meta.Duration
	}
	totalTime := math.Max(0.1, endTime-startTime)

	// Compute pixel crop from normalized ROI (0..1)
	cropX := int(math.Round(clamp01(req.ROI.X) * float64(meta.Width)))
	cropY := int(math.Round(clamp01(req.ROI.Y) * float64(meta.Height)))
	cropW := int(math.Round(clamp01(req.ROI.Width) * float64(meta.Width)))
	cropH := int(math.Round(clamp01(req.ROI.Height) * float64(meta.Height)))
	if cropW < 8 {
		cropW = meta.Width
		cropX = 0
	}
	if cropH < 8 {
		cropH = meta.Height
		cropY = 0
	}

	vf := fmt.Sprintf("fps=%.4f,crop=%d:%d:%d:%d", 1.0/sampleInterval, cropW, cropH, cropX, cropY)

	args := []string{"-hide_banner", "-loglevel", "error"}
	if gpu := p.system.CheckGpuCapability(); gpu.Available && gpu.Preferred != "" && gpu.Preferred != "cpu" {
		args = append(args, "-hwaccel", gpu.Preferred)
	}
	if startTime > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", startTime))
	}
	args = append(args, "-i", req.VideoPath)
	if endTime > startTime && endTime < meta.Duration {
		args = append(args, "-t", fmt.Sprintf("%.3f", endTime-startTime))
	}
	args = append(args, "-vf", vf, "-f", "image2pipe", "-vcodec", "png", "pipe:1")

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		p.emit("vidglyph://pipeline-finished", map[string]any{
			"taskId":       taskID,
			"status":       "error",
			"errorMessage": fmt.Sprintf("创建 FFmpeg 管道失败: %v", err),
			"elapsedMs":    time.Since(startWall).Milliseconds(),
		})
		return
	}
	if err := cmd.Start(); err != nil {
		p.emit("vidglyph://pipeline-finished", map[string]any{
			"taskId":       taskID,
			"status":       "error",
			"errorMessage": fmt.Sprintf("启动 FFmpeg 失败: %v", err),
			"elapsedMs":    time.Since(startWall).Milliseconds(),
		})
		return
	}

	hasTesseract := p.system.CheckSystemDependencies().Tesseract
	tessLang := mapTesseractLang(req.Language)

	reader := bufio.NewReaderSize(stdout, 512*1024)
	var (
		frameIdx        int
		framesProcessed int
		framesSkipped   int
		subtitlesCount  int
		prevLuma        []uint8
		activeText      string
		activeStart     float64
		activeEnd       float64
		lastProgressAt  time.Time
	)

	flushSubtitle := func() {
		if activeText == "" {
			return
		}
		subtitlesCount++
		p.emit("vidglyph://pipeline-subtitle", map[string]any{
			"taskId": taskID,
			"subtitle": map[string]any{
				"index":      subtitlesCount,
				"id":         fmt.Sprintf("%s-sub-%d", taskID, subtitlesCount),
				"start_time": activeStart,
				"end_time":   math.Max(activeEnd, activeStart+sampleInterval),
				"text":       activeText,
				"confidence": 0.90,
				"language":   req.Language,
			},
		})
		activeText = ""
	}

	for {
		if ctx.Err() != nil {
			break
		}
		pngBytes, readErr := readNextPNG(reader)
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			break
		}

		currentTime := startTime + float64(frameIdx)*sampleInterval
		frameIdx++

		img, decErr := png.Decode(bytes.NewReader(pngBytes))
		if decErr != nil {
			continue
		}

		curLuma := downsampleLuma(img, 32, 16)
		if req.EnableSceneSkip && len(prevLuma) > 0 && computeLumaDiff(prevLuma, curLuma) < 4.5 {
			framesSkipped++
			if activeText != "" {
				activeEnd = currentTime + sampleInterval
			}
		} else {
			framesProcessed++
			prevLuma = curLuma
			if hasTesseract {
				text := runTesseractPipe(ctx, pngBytes, tessLang)
				if text != "" {
					if activeText != "" && textSimilarity(activeText, text) >= 0.82 {
						activeEnd = currentTime + sampleInterval
					} else {
						flushSubtitle()
						activeText = text
						activeStart = currentTime
						activeEnd = currentTime + sampleInterval
					}
				} else {
					flushSubtitle()
				}
			}
		}

		if time.Since(lastProgressAt) >= 100*time.Millisecond {
			lastProgressAt = time.Now()
			pct := math.Min(100, ((currentTime-startTime)/totalTime)*100)
			p.emit("vidglyph://pipeline-progress", map[string]any{
				"taskId":          taskID,
				"currentTime":     currentTime,
				"totalTime":       totalTime,
				"percent":         pct,
				"framesProcessed": framesProcessed,
				"framesSkipped":   framesSkipped,
				"subtitlesCount":  subtitlesCount,
			})
		}
	}

	flushSubtitle()
	_ = cmd.Wait()

	status := "completed"
	if ctx.Err() != nil {
		status = "cancelled"
	}

	p.emit("vidglyph://pipeline-finished", map[string]any{
		"taskId":          taskID,
		"status":          status,
		"totalFrames":     frameIdx,
		"framesProcessed": framesProcessed,
		"framesSkipped":   framesSkipped,
		"subtitlesCount":  subtitlesCount,
		"elapsedMs":       time.Since(startWall).Milliseconds(),
	})
}

// readNextPNG reads a single complete PNG frame from a continuous FFmpeg image2pipe stream.
func readNextPNG(r *bufio.Reader) ([]byte, error) {
	sig := make([]byte, 8)
	if _, err := io.ReadFull(r, sig); err != nil {
		return nil, err
	}
	if !bytes.Equal(sig, pngSignature) {
		return nil, fmt.Errorf("invalid PNG signature in pipe stream")
	}

	var buf bytes.Buffer
	buf.Write(sig)

	header := make([]byte, 8)
	for {
		if _, err := io.ReadFull(r, header); err != nil {
			return nil, err
		}
		buf.Write(header)
		chunkLen := binary.BigEndian.Uint32(header[0:4])
		chunkType := string(header[4:8])

		dataAndCRC := make([]byte, int(chunkLen)+4)
		if _, err := io.ReadFull(r, dataAndCRC); err != nil {
			return nil, err
		}
		buf.Write(dataAndCRC)

		if chunkType == "IEND" {
			return buf.Bytes(), nil
		}
	}
}

func downsampleLuma(img image.Image, cols, rows int) []uint8 {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := make([]uint8, cols*rows)
	if w <= 0 || h <= 0 {
		return out
	}
	for r := 0; r < rows; r++ {
		sy := b.Min.Y + (r*h)/rows
		for c := 0; c < cols; c++ {
			sx := b.Min.X + (c*w)/cols
			cr, cg, cb, _ := img.At(sx, sy).RGBA()
			luma := (299*cr + 587*cg + 114*cb) / 1000
			out[r*cols+c] = uint8(luma >> 8)
		}
	}
	return out
}

func computeLumaDiff(a, b []uint8) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 255
	}
	var sum float64
	for i := range a {
		if a[i] > b[i] {
			sum += float64(a[i] - b[i])
		} else {
			sum += float64(b[i] - a[i])
		}
	}
	return sum / float64(len(a))
}

func runTesseractPipe(ctx context.Context, pngBytes []byte, lang string) string {
	cmd := exec.CommandContext(ctx, "tesseract", "stdin", "stdout", "-l", lang, "--psm", "6")
	cmd.Stdin = bytes.NewReader(pngBytes)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func mapTesseractLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ch", "zh", "chi_sim", "ch+en":
		return "chi_sim+eng"
	case "en", "eng":
		return "eng"
	case "jp", "ja", "jpn":
		return "jpn"
	default:
		return "eng"
	}
}

func textSimilarity(a, b string) float64 {
	ra, rb := []rune(strings.TrimSpace(a)), []rune(strings.TrimSpace(b))
	if len(ra) == 0 && len(rb) == 0 {
		return 1
	}
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	dist := levenshtein(ra, rb)
	return 1.0 - float64(dist)/float64(maxLen)
}

func levenshtein(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			curr[j] = m
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
