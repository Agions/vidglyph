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

### 2.2 亮度帧差跳帧与文本聚类
- **帧差过滤 (`computeLumaDiff`)**：将每帧 ROI 降采样为 `32×16` 亮度网格，与上一帧比对平均像素差；静态字幕画面直接跳过 OCR 并顺延当前字幕结束时间。
- **相似度合并 (`textSimilarity`)**：采用 Levenshtein 编辑距离算法，对相邻帧的高相似识别文本（阈值 `≥ 0.82`）自动合并，消除画面抖动产生的时间轴碎片。
- **事件节流与级联取消**：进度事件按 `100ms` 节流推送；取消任务时通过 `context.CancelFunc` 立即终止 FFmpeg 与 OCR 子进程。

### 2.3 本地媒体 HTTP Range 流式服务
- 桌面端 WebView 禁止 `http://` 页面直接加载 `file://` 本地视频。
- `internal/media.LocalMediaMiddleware` 挂载在 Wails v3 `Assets.Middleware` 上，拦截 `/local-media?path=<absPath>` 请求，校验绝对路径与媒体后缀白名单后通过 `http.ServeFile` 响应，原生支持 `206 Partial Content` 字节范围请求，实现丝滑 Seek 与音频波形解码。

---

## 3. 前端与 Go 强类型契约

- 通过 `wails3 generate bindings -ts -d src/bindings` 自动扫描 Go Service 导出方法与结构体，生成强类型 TypeScript 客户端绑定。
- `src/services/wailsBridge.ts` 统一封装绑定调用与事件订阅（`Events.On`），`src/services/nativeBridge.ts` 作为统一门面向所有 Pinia Store 与 Composable 提供桌面原生调用入口。
