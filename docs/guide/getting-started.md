# 快速开始

本指南将帮助你在本地快速启动 **VidGlyph · 字映**（Wails v3 + Go 原生客户端）。

---

## 1. 环境准备

| 依赖项 | 最低版本 | 用途 |
| :--- | :--- | :--- |
| **Go** | `1.25+` | 编译 Go 原生后端与 Wails v3 桌面容器 |
| **Wails v3 CLI** | `v3.0.0-beta.6+` | 开发模式热重载、绑定生成与多端图标打包 |
| **Node.js & pnpm** | Node `20+` / pnpm `9+` | 构建 Vue 3 + TypeScript 前端资源 |
| **FFmpeg & FFprobe** | 任意现代版本 | 硬件加速解码、零临时文件抽帧管道与场景检测 |
| **Tesseract**（可选） | `5.x` | 本地 CLI 管道 OCR 识别（推荐安装 `chi_sim` 与 `eng` 语言包） |

### macOS 一键安装依赖

```bash
brew install go ffmpeg tesseract tesseract-lang pnpm
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

---

## 2. 启动开发模式

```bash
# 克隆仓库
git clone https://github.com/Agions/VidGlyph.git
cd VidGlyph

# 安装前端依赖
pnpm install

# 启动 Wails v3 + Vite 热重载开发模式
pnpm dev:go
```

`pnpm dev:go` 会自动读取 `build/config.yml` 与 `Taskfile.yml`，同步拉起 Vite 前端开发服务（自动绑定 `127.0.0.1` 与动态端口 `WAILS_VITE_PORT`）及 macOS 原生窗口。

---

## 3. 编译生产级客户端

```bash
# 构建前端产物并编译单一 Go 原生二进制
pnpm build:go
```

构建完成后可直接运行生成的原生可执行文件，无需额外运行时依赖。

---

## 4. 运行测试套件

```bash
# 前端 406 项单元测试
pnpm test

# Go 后端服务与本地媒体中间件单元测试
pnpm test:go
```
