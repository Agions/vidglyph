<div align="center">

<img src="./public/logo.svg" alt="VidGlyph Logo" width="112" height="112" />

# VidGlyph · 字映

**本地优先的视频硬字幕提取与精编工坊**  
*Local-First Video Hardcoded Subtitle Extraction & Editing Studio*

[![Wails v3](https://img.shields.io/badge/Wails-v3-38BDF8?style=flat-square&logo=go&logoColor=white)](https://v3.wails.io)
[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![Vue 3](https://img.shields.io/badge/Vue-3.4+-42B883?style=flat-square&logo=vuedotjs&logoColor=white)](https://vuejs.org)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6?style=flat-square&logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![License](https://img.shields.io/badge/License-MIT-818CF8?style=flat-square)](./LICENSE)
[![Platform](https://img.shields.io/badge/Platform-macOS_%7C_Windows_%7C_Linux-10B981?style=flat-square)](#快速开始)

<p align="center">
  <a href="#界面预览">界面预览</a> •
  <a href="#核心特性">核心特性</a> •
  <a href="#系统架构">系统架构</a> •
  <a href="#支持格式">支持格式</a> •
  <a href="#快速开始">快速开始</a> •
  <a href="#文档导航">文档导航</a>
</p>

</div>

---

## 界面预览

全新 **Obsidian Optical Studio（黑曜石光学剪辑工坊）** 桌面交互界面，编译为单一 Go 原生二进制（~16MB），依托系统原生 WebView（macOS WKWebView / Windows WebView2）与硬件合成呈现流畅多轨体验：

<div align="center">
  <img src="./public/screenshots/vidglyph-studio.png" alt="VidGlyph Obsidian Optical Studio 主界面" width="100%" />
</div>

---

## 核心特性

### 1. Go 原生零临时文件流式解码管线
- **硬件解码自适应**：自动探测并调用平台级 GPU 硬件解码（macOS `VideoToolbox`、Windows `CUDA / D3D11VA / QSV`、Linux `VAAPI`）。
- **内存匿名管道直出**：FFmpeg 直接向 Go 进程内管道输出裁剪后的 PNG 帧流（`image2pipe`），零临时图片碎文件落盘，保护 SSD 寿命。
- **帧差智能跳帧与聚类**：基于降采样亮度帧差（`computeLumaDiff`）跳过静态字幕帧，并结合 Levenshtein 文本相似度（`textSimilarity`）自动合并连续字幕并过滤毛刺。
- **级联即时取消**：通过 Go `context.Context` 与 `exec.CommandContext` 级联中止子进程，停止任务毫秒级释放算力。

### 2. 本地媒体 HTTP Range 流式播放中间件
- 内置 `LocalMediaMiddleware` 拦截 `/local-media?path=<绝对路径>` 请求，严格校验媒体扩展名白名单，通过 `http.ServeFile` 原生支持 `HTTP Range (206 Partial Content)`，解决桌面 WebView 本地视频拖动 Seek 与音轨波形解码瓶颈。

### 3. 8 点手柄 ROI 选区与智能 Auto-ROI
- 视频监控器上自由拖拽缩放归一化（`0~1`）矩形选区；支持一键触发 Go 原生底部水平梯度边缘密度分析（`AutoDetectROI`），自动锁定硬字幕带位置。

### 4. 多轨音频波形时间轴与 AI 校对对比
- **音画双轨交互**：底部 `A1 音频轨` 与 `S1 字幕轨` 同轴联动，支持拖拽播放头实时 Scrubbing、时间轴水平缩放（`1.0×`–`8.0×` / `⌘+滚轮`）、拖拽字幕块整体平移及拉伸左右边缘微调时间戳（附磁吸对齐与撤销快照）。
- **AI 上下文校对**：支持云端视觉/语言大模型结合前后文修正错别字与标点，提供红绿双栏对比审核视窗。

### 5. 原生桌面体验与键盘工作流
- **完整系统集成**：提供 macOS 原生菜单栏（文件 / 编辑 / 视图 / 窗口）、全窗口原生文件拖放导入、窗口尺寸/位置重启记忆，以及后台提取任务运行时的关闭确认保护。
- **高效快捷键体系**：内置 `⌘/` 快捷键速查面板，支持 `⌘O` 导入、`⌘S` 保存、`⌘E` 提取、`⌘⇧E` 快速导出 SRT、`⌘1-4` 切换视图、`⌘,` 设置、`⌘Z`/`⌘⇧Z` 撤销重做、`Space`/`J`/`K`/`L`/`←`/`→` 播放控制。
- **统一反馈与异常恢复**：应用内深色确认弹窗替代原生 `confirm()`；Toast 支持悬停暂停、同文案去重折叠、一键撤销与错误详情复制。

### 6. 批量处理与本地工程管理
- **批量处理队列**：顶部实时 KPI 指标卡片（队列总数 / 提取中 / 已完成 / 累计字幕数），支持多视频排队与独立进度追踪。
- **工程管理与 `.vidglyph` 工程包**：工程快照本地持久化管理、防抖静默自动保存、实时关键词检索，并支持一键导出/导入 `.vidglyph` 独立工程包跨设备继续编辑。

### 7. 系统原生钥匙串安全保护
- 集成 `go-keyring`，敏感 API Key 优先存入操作系统钥匙串（macOS Keychain / Windows 凭据管理器 / Linux Secret Service），受限环境自动降级至内存安全容器。

---

## 系统架构

```mermaid
flowchart TD
    subgraph UI ["前端展示与交互层 (Vue 3 + TypeScript + Pinia)"]
        Nav["LeftNavRail & TopToolbar (导航轨 / 流程引导)"]
        Player["VideoPlayer & CanvasOverlay (监视器 / 8点手柄ROI)"]
        Timeline["WaveformTimeline (A1 音频波形 + S1 字幕轨)"]
        Inspector["SubtitleTimelineList (字幕卡尺 & AI 差分校对)"]
        Panels["BatchWorkspaceModal & ProjectModal (流水线 / 工程库)"]
        Bridge["WailsBridge (@wailsio/runtime 自动生成强类型绑定)"]
    end

    subgraph GoCore ["Go 原生服务层 (Wails v3 + Goroutine 并发调度)"]
        MediaMW["LocalMediaMiddleware (/local-media HTTP Range 流式服务)"]
        SystemSvc["SystemService (FFmpeg/Tesseract 探测 / GPU 硬件加速)"]
        VideoSvc["VideoService (FFprobe 元数据 / 场景切换 / Auto-ROI)"]
        PipelineSvc["PipelineService (FFmpeg 内存管道 / 帧差跳帧 / OCR)"]
        StorageSvc["StorageService (本地工程持久化 / .vidglyph 工程包)"]
        KeyringSvc["KeyringService (go-keyring 操作系统钥匙串)"]
        FileSvc["FileService (Wails v3 原生打开/保存对话框)"]
    end

    subgraph NativeSys ["系统原生运行时"]
        WebView["OS WebView (WKWebView / WebView2)"]
        FFmpeg["FFmpeg / FFprobe + VideoToolbox / NVDEC / VAAPI"]
        OCR["Tesseract 管道 / ONNX PP-OCRv4 / Cloud Vision AI"]
    end

    UI --> Bridge
    Bridge <-->|"Wails v3 IPC / Events"| GoCore
    Player -.->|"/local-media?path=..."| MediaMW
    GoCore --> NativeSys
```

---

## 支持格式

| 格式 | 名称 | 典型适用场景 |
| :--- | :--- | :--- |
| **`.srt`** | SubRip Subtitle | 通用字幕标准，兼容剪映 / Premiere / Final Cut Pro / VLC |
| **`.vtt`** | WebVTT | 现代 HTML5 `<video>` 与 Web 流媒体播放器 |
| **`.ass` / `.ssa`** | SubStation Alpha | 动画压制与高级特效排版字幕 |
| **`.sbv`** | SubViewer | YouTube 官方字幕导入格式 |
| **`.lrc`** | Lyrics | 歌词与时间轴音频同步 |
| **`.json` / `.jsonl`** | JSON / JSON Lines | 机器学习语料与结构化数据管线 |
| **`.csv` / `.txt`** | 表格 / 纯文本 | 学术分析、翻译审校与文稿整理 |

---

## 快速开始

### 环境要求
- **Go** `1.25+` 与 **Wails v3 CLI**（`wails3`）
- **Node.js** `20+` 与 **pnpm** `9+`
- **FFmpeg / FFprobe**（推荐安装，用于硬件解码与零临时文件管道提取）
- **Tesseract**（可选，用于本地 CLI 管道 OCR）

### 安装与运行

```bash
# 1. 克隆仓库并安装前端依赖
git clone https://github.com/Agions/VidGlyph.git
cd VidGlyph
pnpm install

# 2. 启动 Wails v3 热重载开发模式
pnpm dev:go

# 3. 编译生产级单二进制 Go 客户端
pnpm build:go
```

### 测试与质量检查

```bash
# 前端单元测试（Vitest）
pnpm test

# Go 后端与中间件单元测试
pnpm test:go

# 重新生成 Go -> TypeScript 绑定
wails3 generate bindings -ts -d src/bindings

# 构建 VitePress 文档站
pnpm docs:build
```

---

## 目录结构

```text
vidglyph/
├── main.go                     # Wails v3 应用入口、资源嵌入与窗口生命周期
├── go.mod                      # Go 模块依赖定义
├── Taskfile.yml                # Wails v3 跨平台构建任务编排
├── build/                      # Wails v3 配置、macOS/Windows 图标与平台 Taskfile
├── internal/
│   ├── media/                  # /local-media HTTP Range 本地媒体流式中间件
│   ├── service/                # System / Video / Pipeline / Storage / Keyring / File 服务
│   └── capture/                # macOS WKWebView 运行态截图验证工具
├── src/
│   ├── bindings/               # wails3 自动生成的 Go 服务 TypeScript 绑定
│   ├── components/             # Obsidian Optical Studio UI 组件
│   ├── composables/            # 工作区交互逻辑组合式函数
│   ├── core/                   # 领域核心（PipelineEngine / Exporter / AICorrector 等）
│   ├── services/               # WailsBridge 适配层与 OCR 引擎工厂
│   └── stores/                 # Pinia 状态管理
└── docs/                       # VitePress 在线文档站
```

---

## 文档导航

- [快速开始](./docs/guide/getting-started.md) — 环境准备、开发与打包
- [架构设计](./docs/architecture.md) — Go + Wails v3 分层架构与并发管线
- [后端 API 参考](./docs/api/commands.md) — Go Services 与 TypeScript 绑定契约
- [开发者指南](./docs/developer-guide.md) — 目录规范、测试与贡献流程
- [更新日志](./docs/changelog.md) — 版本演进记录

---

<div align="center">
  MIT License © 2026 Agions
</div>
