# 更新日志

本文件记录 **VidGlyph · 字映** 的重要版本架构演进与界面升级。

---

## v0.2.0 — Go + Wails v3 原生客户端与 Obsidian Optical Studio 重构 (2026-12)

### 架构迁移（Tauri / Rust → Wails v3 / Go）
- **全面重构桌面后端为 Go + Wails v3**：移除 `src-tauri/`、`rust-toolchain.toml` 及所有 `@tauri-apps/*` 依赖，编译为单一原生 Go 二进制（~16MB）。
- **落地 6 大 Go 原生服务**：实现 `SystemService`、`VideoService`、`PipelineService`、`StorageService`、`KeyringService`、`FileService`，通过 `wails3 generate bindings` 自动生成 27 个强类型 TypeScript 绑定方法。
- **FFmpeg 零临时文件流式管线**：支持 GPU 硬件解码探测、PNG 内存管道流式拆分、亮度帧差跳帧、Tesseract 管道 OCR 与 Levenshtein 文本合并，支持 `context.Context` 即时取消。
- **本地媒体 HTTP Range 中间件**：新增 `/local-media` 流式服务，原生支持 `206 Partial Content`，解决 WebView 本地视频拖动 Seek 与音轨解码问题。
- **工程构建体系**：补全 `build/config.yml`、`Taskfile.yml` 与 macOS 端口就绪探测，支持 `pnpm dev:go` 一键热重载开发。

### 界面与品牌全面重新设计
- **Obsidian Optical Studio 视觉体系**：深化黑曜石多层次悬浮工作台、毛玻璃顶部工具栏、68px 左侧导航轨、电影级取景器空态卡片与多轨音频波形时间轴。
- **重绘流水线与工程库页面**：批量生产线新增 4 格实时 KPI 指标卡片与任务状态进度条；本地工程库升级为双列卡片网格与即时筛选搜索栏。
- **全新 macOS HIG App Icon**：重构纯符号化光学棱镜 `V` + 字幕胶囊条矢量图标，同步更新 `logo.svg`、`appicon.png`、`icons.icns`、`icon.ico` 与文档站视觉主题。

---

## v0.1.0 — 初始原型版本
- 完成基于 Vue 3 + TypeScript + Pinia 的视频字幕提取工作台原型。
- 实现 8 点手柄 ROI 框选、多格式字幕导出器（SRT / VTT / ASS / SSA / SBV / LRC / JSON / CSV / TXT）与 AI 差分校对视窗。
