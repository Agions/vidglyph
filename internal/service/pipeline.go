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
	"log/slog"
	"math"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var pngSignature = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

// PipelineService orchestrates concurrent FFmpeg pipe decoding, frame-diff skipping, and OCR.
type PipelineService struct {
	app       *application.App
	video     *VideoService
	system    *SystemService
	ocrEngine OCREngine
	mu        sync.Mutex
	tasks     map[string]context.CancelFunc
	nextID    int64
}

// NewPipelineService creates a PipelineService instance.
func NewPipelineService() *PipelineService {
	return &PipelineService{
		video:     NewVideoService(),
		system:    NewSystemService(),
		ocrEngine: &TesseractCLIEngine{},
		tasks:     make(map[string]context.CancelFunc),
	}
}

// SetApp attaches the Wails application instance for event emission.
func (p *PipelineService) SetApp(app *application.App) {
	p.app = app
}

// StartNativePipeline launches a cancellable background extraction pipeline.
func (p *PipelineService) StartNativePipeline(req NativePipelineRequest) (string, error) {
	if strings.TrimSpace(req.VideoPath) == "" {
		return "", fmt.Errorf("视频路径不能为空")
	}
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

// HasActiveTasks reports whether any extraction pipeline task is currently running.
func (p *PipelineService) HasActiveTasks() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.tasks) > 0
}

// CancelAll cancels every currently running extraction task.
func (p *PipelineService) CancelAll() {
	p.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(p.tasks))
	for id, cancel := range p.tasks {
		cancels = append(cancels, cancel)
		delete(p.tasks, id)
	}
	p.mu.Unlock()
	for _, cancel := range cancels {
		if cancel != nil {
			cancel()
		}
	}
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

	hasTesseract := p.system.CheckSystemDependencies().Tesseract
	if !hasTesseract {
		p.emit("vidglyph://pipeline-finished", map[string]any{
			"taskId":       taskID,
			"status":       "error",
			"errorMessage": "未检测到 tesseract CLI，请先安装 Tesseract OCR",
			"elapsedMs":    time.Since(startWall).Milliseconds(),
		})
		return
	}
	tessLang := mapTesseractLang(req.Language)
	_ = tessLang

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

	ffmpegPath, _ := resolveBinary("ffmpeg")
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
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

	slog.Info("pipeline_started", "task_id", taskID, "video_path", req.VideoPath, "interval", sampleInterval)
	reader := bufio.NewReaderSize(stdout, 512*1024)
	stats := p.processPNGStream(ctx, reader, taskID, req, startTime, totalTime, sampleInterval)
	waitErr := cmd.Wait()

	status := "completed"
	errMsg := ""
	if ctx.Err() != nil {
		status = "cancelled"
	} else if waitErr != nil {
		status = "error"
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			errMsg = fmt.Sprintf("FFmpeg 解码异常: %v (%s)", waitErr, detail)
		} else {
			errMsg = fmt.Sprintf("FFmpeg 解码异常: %v", waitErr)
		}
	}

	payload := map[string]any{
		"taskId":          taskID,
		"status":          status,
		"totalFrames":     stats.totalFrames,
		"framesProcessed": stats.framesProcessed,
		"framesSkipped":   stats.framesSkipped,
		"subtitlesCount":  stats.subtitlesCount,
		"elapsedMs":       time.Since(startWall).Milliseconds(),
	}
	if errMsg != "" {
		payload["errorMessage"] = errMsg
		slog.Error("pipeline_finished", "task_id", taskID, "status", status, "error", errMsg, "elapsed_ms", time.Since(startWall).Milliseconds())
	} else {
		slog.Info("pipeline_finished", "task_id", taskID, "status", status, "subtitles", stats.subtitlesCount, "elapsed_ms", time.Since(startWall).Milliseconds())
	}
	p.emit("vidglyph://pipeline-finished", payload)
}

type pipelineStats struct {
	totalFrames     int
	framesProcessed int
	framesSkipped   int
	subtitlesCount  int
}

type ocrJob struct {
	seq         int
	currentTime float64
	pngBytes    []byte
	skipped     bool
}

type ocrFrameResult struct {
	seq         int
	currentTime float64
	skipped     bool
	text        string
}

func (p *PipelineService) processPNGStream(
	ctx context.Context,
	reader *bufio.Reader,
	taskID string,
	req NativePipelineRequest,
	startTime float64,
	totalTime float64,
	sampleInterval float64,
) pipelineStats {
	workers := runtime.NumCPU()
	if workers > 4 {
		workers = 4
	}
	if workers < 1 {
		workers = 1
	}

	engine := p.ocrEngine
	if engine == nil {
		engine = &TesseractCLIEngine{}
	}

	jobs := make(chan ocrJob, workers*2)
	results := make(chan ocrFrameResult, workers*2)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if job.skipped || ctx.Err() != nil {
					results <- ocrFrameResult{
						seq:         job.seq,
						currentTime: job.currentTime,
						skipped:     job.skipped,
					}
					continue
				}
				text, ocrErr := engine.Recognize(ctx, job.pngBytes, req.Language)
				if ocrErr != nil && ctx.Err() == nil {
					slog.Warn("pipeline_ocr_frame_error", "task_id", taskID, "seq", job.seq, "error", ocrErr)
				}
				results <- ocrFrameResult{
					seq:         job.seq,
					currentTime: job.currentTime,
					skipped:     false,
					text:        text,
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	// Producer: read PNG frames, compute luma diff, and dispatch to bounded worker pool.
	go func() {
		defer close(jobs)
		var prevLuma []uint8
		seq := 0
		for {
			if ctx.Err() != nil {
				return
			}
			pngBytes, readErr := readNextPNG(reader)
			if readErr == io.EOF || readErr != nil {
				return
			}
			currentTime := startTime + float64(seq)*sampleInterval
			skipped := false
			if req.EnableSceneSkip {
				img, decErr := png.Decode(bytes.NewReader(pngBytes))
				if decErr != nil {
					continue
				}
				curLuma := downsampleLuma(img, 32, 16)
				skipped = len(prevLuma) > 0 && computeLumaDiff(prevLuma, curLuma) < 4.5
				if !skipped {
					prevLuma = curLuma
				}
			}

			select {
			case jobs <- ocrJob{seq: seq, currentTime: currentTime, pngBytes: pngBytes, skipped: skipped}:
				seq++
			case <-ctx.Done():
				return
			}
		}
	}()

	var (
		stats          pipelineStats
		activeText     string
		activeStart    float64
		activeEnd      float64
		lastProgressAt time.Time
		nextSeq        int
	)
	pending := make(map[int]ocrFrameResult)

	flushSubtitle := func() {
		if activeText == "" {
			return
		}
		stats.subtitlesCount++
		p.emit("vidglyph://pipeline-subtitle", map[string]any{
			"taskId": taskID,
			"subtitle": map[string]any{
				"index":      stats.subtitlesCount,
				"id":         fmt.Sprintf("%s-sub-%d", taskID, stats.subtitlesCount),
				"start_time": activeStart,
				"end_time":   math.Max(activeEnd, activeStart+sampleInterval),
				"text":       activeText,
				"confidence": 90,
				"language":   req.Language,
			},
		})
		activeText = ""
	}

	applyResult := func(res ocrFrameResult) {
		stats.totalFrames++
		if res.skipped {
			stats.framesSkipped++
			if activeText != "" {
				activeEnd = res.currentTime + sampleInterval
			}
		} else {
			stats.framesProcessed++
			if res.text != "" {
				if activeText != "" && textSimilarity(activeText, res.text) >= 0.82 {
					activeEnd = res.currentTime + sampleInterval
				} else {
					flushSubtitle()
					activeText = res.text
					activeStart = res.currentTime
					activeEnd = res.currentTime + sampleInterval
				}
			} else {
				flushSubtitle()
			}
		}

		if time.Since(lastProgressAt) >= 100*time.Millisecond {
			lastProgressAt = time.Now()
			pct := math.Min(100, ((res.currentTime-startTime)/totalTime)*100)
			p.emit("vidglyph://pipeline-progress", map[string]any{
				"taskId":          taskID,
				"currentTime":     res.currentTime,
				"totalTime":       totalTime,
				"percent":         pct,
				"framesProcessed": stats.framesProcessed,
				"framesSkipped":   stats.framesSkipped,
				"subtitlesCount":  stats.subtitlesCount,
			})
		}
	}

	for res := range results {
		pending[res.seq] = res
		for {
			ordered, ok := pending[nextSeq]
			if !ok {
				break
			}
			delete(pending, nextSeq)
			applyResult(ordered)
			nextSeq++
		}
	}

	flushSubtitle()
	return stats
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
