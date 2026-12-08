---
layout: home

hero:
  name: VidGlyph · 字映
  text: Go 原生视频硬字幕光学解析工坊
  tagline: 基于 Wails v3 + Go + Vue 3 构建，硬件解码零临时文件管道直出，提供 Obsidian Optical Studio 多轨精编体验。
  image:
    src: /logo.svg
    alt: VidGlyph App Icon
  actions:
    - theme: brand
      text: 快速开始
      link: /guide/getting-started
    - theme: alt
      text: 系统架构
      link: /architecture
    - theme: alt
      text: Go Services API
      link: /api/commands

features:
  - icon: ⚡
    title: Go 零临时文件流式管线
    details: 自动调用 VideoToolbox / NVDEC / VAAPI 硬件解码，通过内存匿名管道输出裁剪 PNG 流，配合亮度帧差跳帧与 Levenshtein 聚类。
  - icon: 🎬
    title: Obsidian Optical Studio
    details: 黑曜石多层次悬浮工作台、电影级取景器监视器、A1 音频波形与 S1 字幕双轨时间轴，带来接近原生的桌面流畅度。
  - icon: 🎯
    title: 8 点手柄 & 智能 Auto-ROI
    details: 归一化百分比坐标拖拽选区，内置 Go 底部水平梯度边缘密度启发算法，一键锁定硬字幕所在区域。
  - icon: 🏭
    title: 批量生产线与本地工程库
    details: 支持多视频队列 KPI 实时追踪与无人值守提取；本地工程快照管理与 .vidglyph 独立工程包跨设备流转。
  - icon: 🔒
    title: 系统原生密钥环与 Range 流服务
    details: 通过 go-keyring 接入 macOS Keychain / Windows 凭据管理器；内置 /local-media HTTP Range 中间件无损流畅播放本地视频。
  - icon: 📦
    title: 10+ 专业字幕格式导出
    details: 一键导出 SRT、VTT、ASS、SSA、SBV、LRC、JSON、JSONL、CSV、TXT，无缝衔接剪映、Premiere 与 Final Cut Pro。
---

## 工作室界面预览

![VidGlyph Obsidian Optical Studio 主界面](/screenshots/vidglyph-studio.png)

## 技术基线一览

| 维度 | 说明 |
| :--- | :--- |
| **客户端架构** | Wails v3 + Go 1.25+ + Vue 3.5 + TypeScript 5 + Pinia |
| **桌面产物体积** | 单一原生二进制（~16MB），零 Electron 运行时开销 |
| **核心能力** | 6 大 Go Services（27 绑定方法）+ `/local-media` HTTP Range 中间件 |
| **自动化验证** | 406 项前端 Vitest 用例 + 7 项 Go 后端与中间件单元测试全量通过 |
