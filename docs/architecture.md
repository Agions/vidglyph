# 系统架构设计

VidGlyph 采用 **Wails v3 + Go 原生后端 + Vue 3 / TypeScript 前端** 的轻量化桌面分层架构，编译为单一原生可执行二进制（~16MB），直接调用操作系统原生 WebView（macOS WKWebView / Windows WebView2 / Linux WebKitGTK），避免 Electron 的内存膨胀与高启动延迟。

---

## 1. 整体分层拓扑

```mermaid
flowchart TD
    subgraph UI ["表现与交互层 (Vue 3.5 + TypeScript + Pinia)"]
        Shell["App Shell (LeftNavRail / TopToolbar)"]
        Monitor["VideoPlayer + VideoCanvasOverlay (8 点手柄 ROI)"]
        Timeline["WaveformTimeline (A1 音频波形 + S1 字幕轨)"]
        Inspector["SubtitleTimelineList + CorrectionDiffModal"]
        WorkspaceModals["BatchWorkspaceModal (流水线) / ProjectModal (工程库)"]
    end

    subgraph Domain ["前端领域与桥接层"]
        Core["PipelineEngine / Exporter / Calibrator / AICorrector"]
        Bridge["WailsBridge (@wailsio/runtime + src/bindings)"]
    end

    subgraph GoBackend ["Go 原生服务层 (Wails v3 Services)"]
        MediaMW["internal/media (LocalMediaMiddleware HTTP Range 流)"]
        SystemSvc["SystemService (依赖探测 / GPU 加速 / OCR 状态)"]
        VideoSvc["VideoService (FFprobe 元数据 / 场景检测 / Auto-ROI)"]
        PipelineSvc["PipelineService (FFmpeg 管道 / 帧差跳帧 / OCR 合并)"]
        StorageSvc["StorageService (本地工程持久化 / .vidglyph 工程包)"]
        KeyringSvc["KeyringService (go-keyring 系统钥匙串)"]
        FileSvc["FileService (Wails v3 原生文件对话框与读写)"]
    end

    UI --> Core
    Core --> Bridge
    Bridge <-->|"Wails v3 Call / Events"| GoBackend
    Monitor -.->|"/local-media?path=..."| MediaMW
```

---

## 2. 核心性能链路设计

### 2.1 零临时文件 FFmpeg 内存管道
- `PipelineService` 自动调用 `SystemService.CheckGpuCapability()` 检测平台硬件解码器（macOS `videotoolbox`、Windows `cuda`/`d3d11va`/`qsv`、Linux `vaapi`）。
- 通过 `exec.CommandContext(ctx, "ffmpeg", ...)` 将 ROI 裁剪（`crop=w:h:x:y`）与采样率（`fps=1/interval`）下沉至 FFmpeg 滤镜链，直接向 `stdout` 匿名管道输出 PNG 流（`image2pipe`）。
- Go 侧使用 PNG 块边界流式解析器（`readNextPNG`）逐帧读取内存字节，全程零临时图片文件写盘。

### 2.2 并发 OCR Worker 池、帧差跳帧与文本聚类
- **并发管道 (`processPNGStream` + `OCREngine`)**：Go 侧抽象可插拔的 `OCREngine` 接口（当前默认 `TesseractCLIEngine`，预留 ONNX/PP-OCRv4 扩展点）。生产者读取 FFmpeg 帧流并完成亮度差判定后，通过有界通道分发至 Worker 池并发识别，再由按序归并器按帧序还原时间轴。
- **帧差过滤 (`computeLumaDiff`)**：开启跳帧时将 ROI 降采样为 `32×16` 亮度网格比对平均像素差；静态字幕画面直接跳过 OCR 并顺延当前字幕结束时间。关闭跳帧时跳过 Go 侧 PNG 解码以降低 CPU 开销。
- **相似度合并 (`textSimilarity`)**：采用 Levenshtein 编辑距离算法，对相邻帧的高相似识别文本（阈值 `≥ 0.82`）自动合并，消除画面抖动产生的时间轴碎片。
- **事件节流与级联取消**：进度事件按 `100ms` 节流推送；取消任务时通过 `context.CancelFunc` 立即终止 FFmpeg 与 OCR 子进程；前端始终生成唯一 `taskId` 过滤事件以防多任务串扰。

### 2.3 本地媒体 HTTP Range 流式服务与音频波形
- 桌面端 WebView 禁止 `http://` 页面直接加载 `file://` 本地视频。
- `internal/media.LocalMediaMiddleware` 挂载在 Wails v3 `Assets.Middleware` 上，拦截 `/local-media?path=<absPath>` 请求，解析符号链接并校验绝对路径与媒体后缀白名单后通过 `http.ServeFile` 响应（禁用通配 CORS），原生支持 `206 Partial Content` 字节范围请求。
- `VideoService.ExtractAudioWaveform` 通过 FFmpeg 管道提取单声道 `s16le` PCM 并降采样为归一化峰值数组，驱动 `WaveformTimeline` 显示真实音频波形。

### 2.4 跨平台依赖探测、安全持久化与结构化日志
- **跨平台二进制解析 (`resolveBinary`)**：`SystemService` 依次探测 `~/.vidglyph/bin`、`PATH` 与各系统标准安装目录（Homebrew、Windows `Program Files` 等），并对依赖与 GPU 探测结果做 `sync.Once` 缓存。
- **安全与原子持久化**：`StorageService` 对工程/任务 ID 强制白名单校验（防路径穿越），通过临时文件 + `os.Rename` 原子写盘，并维护 `projects/index.json` 元数据索引；桌面端 API Key 仅存系统钥匙串（`go-keyring`），不再落盘 `localStorage`。
- **结构化日志**：`internal/service/logger.go` 通过 `log/slog` 将 JSON 日志落盘至 `~/.vidglyph/logs/vidglyph.log`（超过 5MB 自动轮转）。

---

## 3. 前端与 Go 强类型契约

- 通过 `wails3 generate bindings -ts -d src/bindings` 自动扫描 Go Service 导出方法与结构体，生成强类型 TypeScript 客户端绑定。
- `src/services/wailsBridge.ts` 统一封装绑定调用与事件订阅（`Events.On`），`src/services/nativeBridge.ts` 作为统一门面向所有 Pinia Store 与 Composable 提供桌面原生调用入口。
