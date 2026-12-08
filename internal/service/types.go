package service

// NativeVideoMetadata mirrors NativeVideoMetadata in nativeBridge.ts.
type NativeVideoMetadata struct {
	Path        string  `json:"path"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Duration    float64 `json:"duration"`
	FPS         float64 `json:"fps"`
	TotalFrames int64   `json:"total_frames"`
	Codec       string  `json:"codec"`
}

// DetectedROI mirrors RawDetectedROI (percent 0..100).
type DetectedROI struct {
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
	Confidence float64 `json:"confidence"`
}

// SceneDetectionConfig mirrors SceneDetectionConfig.
type SceneDetectionConfig struct {
	Threshold      float64 `json:"threshold"`
	MinSceneLength int     `json:"min_scene_length"`
	FrameInterval  int     `json:"frame_interval"`
}

// SceneChange mirrors SceneChange.
type SceneChange struct {
	FrameIndex int64   `json:"frame_index"`
	Timestamp  float64 `json:"timestamp"`
	Similarity float64 `json:"similarity"`
}

// SystemDependencies reports availability of native CLI/runtime tools.
type SystemDependencies struct {
	FFmpeg    bool   `json:"ffmpeg"`
	FFprobe   bool   `json:"ffprobe"`
	Tesseract bool   `json:"tesseract"`
	FFmpegVer string `json:"ffmpegVersion"`
}

// GpuCapability reports hardware acceleration availability.
type GpuCapability struct {
	Available bool     `json:"available"`
	Backends  []string `json:"backends"`
	Preferred string   `json:"preferred"`
}

// NativeOcrStatus mirrors NativeOcrStatus.
type NativeOcrStatus struct {
	Ready     bool   `json:"ready"`
	DetExists bool   `json:"detExists"`
	RecExists bool   `json:"recExists"`
	ModelDir  string `json:"modelDir"`
}

// ROIBox represents normalized ROI coordinates (0..1).
type ROIBox struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// NativePipelineRequest mirrors NativePipelineRequest.
type NativePipelineRequest struct {
	TaskID          string  `json:"taskId"`
	VideoPath       string  `json:"videoPath"`
	ROI             ROIBox  `json:"roi"`
	StartTime       float64 `json:"startTime"`
	EndTime         float64 `json:"endTime"`
	SampleInterval  float64 `json:"sampleInterval"`
	MinConfidence   float64 `json:"minConfidence"`
	Language        string  `json:"language"`
	EnableSceneSkip bool    `json:"enableSceneSkip"`
}

// ProjectRecord mirrors ProjectRecord.
type ProjectRecord struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	VideoPath  string  `json:"videoPath"`
	VideoHash  *string `json:"videoHash,omitempty"`
	DurationMs int64   `json:"durationMs"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	FPS        float64 `json:"fps"`
	ROIJson    string  `json:"roiJson"`
	CreatedAt  int64   `json:"createdAt"`
	UpdatedAt  int64   `json:"updatedAt"`
}

// SubtitleRecord mirrors SubtitleRecord.
type SubtitleRecord struct {
	ID            string  `json:"id"`
	ProjectID     string  `json:"projectId"`
	StartTimeMs   int64   `json:"startTimeMs"`
	EndTimeMs     int64   `json:"endTimeMs"`
	TextRaw       string  `json:"textRaw"`
	TextCorrected *string `json:"textCorrected,omitempty"`
	Confidence    float64 `json:"confidence"`
	BBoxJson      *string `json:"bboxJson,omitempty"`
	IsReviewed    bool    `json:"isReviewed"`
	CreatedAt     int64   `json:"createdAt"`
}

// ProjectDetail mirrors ProjectDetail.
type ProjectDetail struct {
	Project   ProjectRecord    `json:"project"`
	Subtitles []SubtitleRecord `json:"subtitles"`
}

// BatchTaskRecord mirrors BatchTaskRecord.
type BatchTaskRecord struct {
	ID         string  `json:"id"`
	ProjectID  *string `json:"projectId,omitempty"`
	VideoPath  string  `json:"videoPath"`
	Status     string  `json:"status"`
	Progress   float64 `json:"progress"`
	ConfigJson string  `json:"configJson"`
	ErrorMsg   *string `json:"errorMsg,omitempty"`
	CreatedAt  int64   `json:"createdAt"`
	FinishedAt *int64  `json:"finishedAt,omitempty"`
}
