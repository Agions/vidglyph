# Go Services 与 IPC 绑定 API

VidGlyph 通过 Wails v3 将 6 大 Go Service 暴露为强类型 TypeScript 绑定（位于 `src/bindings/vidglyph/internal/service/`），由 `WailsBridge` 统一封装调用。

---

## 1. SystemService (`internal/service/system.go`)

| 方法 | 返回类型 | 说明 |
| :--- | :--- | :--- |
| `CheckSystemDependencies()` | `SystemDependencies` | 检测 `ffmpeg`、`ffprobe`、`tesseract` 是否可用及版本信息 |
| `CheckGpuCapability()` | `GpuCapability` | 探测 FFmpeg 支持的硬件加速后端并推荐首选加速方案（如 `videotoolbox`） |
| `CheckNativeOcrReady()` | `NativeOcrStatus` | 检查 `~/.vidglyph/models/` 下 PP-OCRv4 模型文件就绪状态 |
| `GetTesseractLanguages()` | `string[]` | 列出本机已安装的 Tesseract OCR 语言包 |

---

## 2. VideoService (`internal/service/video.go`)

| 方法 | 参数 | 说明 |
| :--- | :--- | :--- |
| `GetVideoMetadata(filePath)` | `filePath: string` | 调用 `ffprobe` 解析分辨率、时长、帧率、总帧数与视频编码 |
| `ExtractFrameAtTime(filePath, timestamp)` | `filePath: string, timestamp: number` | 通过 FFmpeg 内存管道抽取指定时间戳单帧并返回 Base64 PNG |
| `DetectScenes(filePath, config)` | `filePath: string, config: SceneDetectionConfig` | 利用 FFmpeg `select='gt(scene,...)',showinfo` 滤镜检测镜头切换点 |
| `AutoDetectROI(filePath, timestamp, width, height)` | 路径、时间点与视频尺寸 | 抽取单帧并基于底部区域水平梯度边缘密度自动计算字幕带 ROI（0~100 百分比） |

---

## 3. PipelineService (`internal/service/pipeline.go`)

| 方法 | 参数 | 说明 |
| :--- | :--- | :--- |
| `StartNativePipeline(req)` | `NativePipelineRequest` | 启动带 `context.Context` 控制的异步流式提取任务，返回 `taskId` |
| `CancelNativePipeline(taskId)` | `taskId: string` | 级联取消正在执行的 FFmpeg 与 OCR 任务 |

### 实时推送事件（Wails Events）

| 事件名称 | 触发频率 / 时机 | 载荷关键字段 |
| :--- | :--- | :--- |
| `vidglyph://pipeline-progress` | 每 `100ms` 节流推送 | `taskId`, `currentTime`, `totalTime`, `percent`, `framesProcessed`, `framesSkipped`, `subtitlesCount` |
| `vidglyph://pipeline-subtitle` | 合并生成新字幕条目时 | `taskId`, `subtitle { index, id, start_time, end_time, text, confidence, language }` |
| `vidglyph://pipeline-finished` | 任务完成 / 取消 / 异常 | `taskId`, `status`, `totalFrames`, `framesProcessed`, `framesSkipped`, `subtitlesCount`, `elapsedMs` |

---

## 4. StorageService (`internal/service/storage.go`)

| 方法 | 说明 |
| :--- | :--- |
| `SaveProject(project, subtitles)` | 原子保存工程元数据与字幕记录至 `~/.vidglyph/data/projects/` |
| `LoadProject(projectID)` | 按 ID 读取工程详情与字幕列表 |
| `ListProjects()` | 按更新时间倒序返回全部已保存工程 |
| `DeleteProject(projectID)` | 删除指定工程记录 |
| `SaveBatchTask(task)` / `ListBatchTasks()` | 保存与查询批量生产线任务记录 |
| `ExportProjectBundle(projectID, destPath)` | 导出便携式 `.vidglyph` 工程包 |
| `ImportProjectBundle(bundlePath)` | 导入 `.vidglyph` 工程包并写入本地工程库 |

---

## 5. KeyringService & FileService

- **KeyringService**（`internal/service/keyring.go`）：`SaveSecureCredential`、`GetSecureCredential`、`DeleteSecureCredential`，优先写入操作系统钥匙串（`go-keyring`），受限环境自动降级至内存保护存储。
- **FileService**（`internal/service/file.go`）：`OpenVideoFileDialog`、`SaveSubtitlesFileDialog`、`ReadTextFile`、`WriteTextFile`。

---

## 6. 本地媒体 HTTP 中间件 (`internal/media/handler.go`)

- **端点**：`GET /local-media?path=<URL编码后的绝对路径>`
- **特性**：校验绝对路径与音视频/图片扩展名白名单，支持标准 `Range: bytes=start-end` 请求头与 `206 Partial Content` 分片流式响应。
