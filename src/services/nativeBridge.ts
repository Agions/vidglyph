/**
 * @file nativeBridge.ts
 * @description 桌面端原生 IPC 桥接统一门面（底层由 Wails v3 Go Services 驱动）。
 */

import { WailsBridge } from './wailsBridge'

export interface DetectedROI {
  x: number
  y: number
  width: number
  height: number
  confidence: number
}

export interface NativeVideoMetadata {
  path: string
  width: number
  height: number
  duration: number
  fps: number
  total_frames: number
  codec: string
}

export interface NativeOCRResult {
  text: string
  confidence: number
  bbox: { x: number; y: number; width: number; height: number }
}

export interface SceneChange {
  frame_index: number
  timestamp: number
  similarity: number
}

export interface SceneDetectionConfig {
  threshold: number
  min_scene_length: number
  frame_interval: number
}

export const DEFAULT_SCENE_CONFIG: SceneDetectionConfig = {
  threshold: 27,
  min_scene_length: 15,
  frame_interval: 3,
}

export interface NativePipelineRequest {
  taskId?: string
  videoPath: string
  roi: { x: number; y: number; width: number; height: number }
  startTime?: number
  endTime?: number
  sampleInterval?: number
  minConfidence?: number
  language?: string
  enableSceneSkip?: boolean
}

export interface PipelineProgressPayload {
  taskId: string
  currentTime: number
  totalTime: number
  percent: number
  framesProcessed: number
  framesSkipped: number
  subtitlesCount: number
}

export interface PipelineSubtitlePayload {
  taskId: string
  subtitle: {
    index: number
    id: string
    start_time: number
    end_time: number
    text: string
    confidence: number
    language?: string
  }
}

export interface PipelineFinishedPayload {
  taskId: string
  status: 'completed' | 'cancelled' | 'error'
  totalFrames: number
  framesProcessed: number
  framesSkipped: number
  subtitlesCount: number
  elapsedMs: number
  errorMessage?: string
}

export interface NativeOcrStatus {
  ready: boolean
  detExists: boolean
  recExists: boolean
  modelDir: string
}

export interface SystemDependencies {
  ffmpeg: boolean
  ffprobe: boolean
  tesseract: boolean
  ffmpegVer?: string
}

export interface ProjectRecord {
  id: string
  name: string
  videoPath: string
  videoHash?: string | null
  durationMs: number
  width: number
  height: number
  fps: number
  roiJson: string
  createdAt: number
  updatedAt: number
}

export interface SubtitleRecord {
  id: string
  projectId: string
  startTimeMs: number
  endTimeMs: number
  textRaw: string
  textCorrected?: string | null
  confidence: number
  bboxJson?: string | null
  isReviewed: boolean
  createdAt: number
}

export interface BatchTaskRecord {
  id: string
  projectId?: string | null
  videoPath: string
  status: string
  progress: number
  configJson: string
  errorMsg?: string | null
  createdAt: number
  finishedAt?: number | null
}

export interface ProjectDetail {
  project: ProjectRecord
  subtitles: SubtitleRecord[]
}

export class NativeBridge {
  /** 检测当前应用是否运行在 Wails v3 原生桌面容器中 */
  public static isDesktopEnv(): boolean {
    return WailsBridge.isWailsEnv()
  }

  /** 将本地视频绝对路径转换为 Go Range 流式媒体地址 */
  public static convertPathToAssetUrl(filePath: string): string {
    return `/local-media?path=${encodeURIComponent(filePath)}`
  }

  /** 调用原生文件选择对话框选择视频文件；取消时返回 null */
  public static async openVideoFileDialog(): Promise<string | null> {
    if (!this.isDesktopEnv()) return null
    return await WailsBridge.openVideoFileDialog()
  }

  /** 获取视频元数据（时长、分辨率、FPS、编码） */
  public static async getVideoMetadata(filePath: string): Promise<NativeVideoMetadata | null> {
    if (!this.isDesktopEnv()) return null
    return await WailsBridge.getVideoMetadata(filePath)
  }

  /** 提取音频峰值波形（0..1 归一化数组） */
  public static async extractAudioWaveform(filePath: string, buckets = 140): Promise<number[]> {
    if (!this.isDesktopEnv() || !filePath) return []
    return await WailsBridge.extractAudioWaveform(filePath, buckets)
  }

  /** 场景切换检测 */
  public static async detectScenes(
    filePath: string,
    config: Partial<SceneDetectionConfig> = {},
  ): Promise<SceneChange[]> {
    if (!this.isDesktopEnv()) return []
    return await WailsBridge.detectScenes(filePath, { ...DEFAULT_SCENE_CONFIG, ...config })
  }

  /** 原生智能硬字幕 ROI 检测（Go 返回 percent 0~100，此处归一化为 0~1） */
  public static async autoDetectROI(
    filePath: string,
    timestamp: number,
    videoWidth: number,
    videoHeight: number,
  ): Promise<DetectedROI> {
    if (!this.isDesktopEnv()) throw new Error('自动定位选区仅在桌面版中可用')
    if (!videoWidth || !videoHeight) {
      throw new Error('视频尺寸未知，请等待视频加载完成后再自动定位')
    }

    const raw = await WailsBridge.autoDetectROI(filePath, timestamp, videoWidth, videoHeight)
    if (!raw) throw new Error('自动定位选区未返回有效区域')

    const normalize = (value: number) => Number(Math.min(1, Math.max(0, value / 100)).toFixed(4))
    return {
      x: normalize(raw.x),
      y: normalize(raw.y),
      width: normalize(raw.width),
      height: normalize(raw.height),
      confidence: raw.confidence,
    }
  }

  /** 原生 OCR 识别预留入口 */
  public static async ocrRecognizeNative(
    _imagePath: string,
    _lang = 'ch',
    _engine = 'native',
  ): Promise<NativeOCRResult[] | null> {
    return null
  }

  /** 通过原生保存对话框写入字幕文件 */
  public static async saveSubtitlesDialog(
    content: string,
    defaultName: string,
    _format: string = 'srt',
  ): Promise<string | null> {
    if (!this.isDesktopEnv()) throw new Error('当前环境不支持原生保存，请使用浏览器下载')
    return await WailsBridge.saveSubtitlesDialog(content, defaultName)
  }

  /** 检查本地原生 ONNX 模型是否已就绪 */
  public static async checkNativeOcrReady(): Promise<NativeOcrStatus | null> {
    if (!this.isDesktopEnv()) return null
    return await WailsBridge.checkNativeOcrReady()
  }

  /** 检查系统原生依赖（FFmpeg / FFprobe / Tesseract） */
  public static async checkSystemDependencies(): Promise<SystemDependencies | null> {
    if (!this.isDesktopEnv()) return null
    return await WailsBridge.checkSystemDependencies()
  }

  /** 取消正在运行的原生提取任务 */
  public static async cancelNativePipeline(taskId: string): Promise<void> {
    if (!this.isDesktopEnv()) return
    await WailsBridge.cancelNativePipeline(taskId)
  }

  /** 检查/下载本地 OCR 模型（当前返回当前模型状态） */
  public static async downloadNativeOcrModels(
    _onProgress?: (payload: { modelName: string; status: string; percent: number; error?: string }) => void,
  ): Promise<NativeOcrStatus> {
    if (!this.isDesktopEnv()) {
      return { ready: false, detExists: false, recExists: false, modelDir: '' }
    }
    return await WailsBridge.checkNativeOcrReady()
  }

  /** 启动 Go 原生流式提取管道 */
  public static async startNativePipeline(
    request: NativePipelineRequest,
    callbacks: {
      onProgress?: (progress: PipelineProgressPayload) => void
      onSubtitle?: (subtitle: PipelineSubtitlePayload) => void
      onFinished?: (finished: PipelineFinishedPayload) => void
    } = {},
  ): Promise<{ taskId: string; unlisten: () => void }> {
    if (!this.isDesktopEnv()) {
      throw new Error('原生提取管道仅在桌面客户端容器中可用')
    }
    const taskId =
      request.taskId?.trim() ||
      `task-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    return await WailsBridge.startNativePipeline(
      {
        taskId,
        videoPath: request.videoPath,
        roi: request.roi,
        startTime: request.startTime ?? 0,
        endTime: request.endTime ?? 0,
        sampleInterval: request.sampleInterval ?? 1,
        minConfidence: request.minConfidence ?? 0.6,
        language: request.language ?? 'ch',
        enableSceneSkip: request.enableSceneSkip ?? true,
      },
      callbacks as {
        onProgress?: (payload: Record<string, unknown>) => void
        onSubtitle?: (payload: Record<string, unknown>) => void
        onFinished?: (payload: Record<string, unknown>) => void
      },
    )
  }

  /** 保存敏感 API 凭据到操作系统原生密钥环 */
  public static async saveSecureCredential(service: string, account: string, secret: string): Promise<void> {
    if (!this.isDesktopEnv()) return
    await WailsBridge.saveSecureCredential(`${service}:${account}`, secret)
  }

  /** 从操作系统原生密钥环读取凭据 */
  public static async getSecureCredential(service: string, account: string): Promise<string | null> {
    if (!this.isDesktopEnv()) return null
    return await WailsBridge.getSecureCredential(`${service}:${account}`)
  }

  /** 从操作系统原生密钥环抹除凭据 */
  public static async deleteSecureCredential(service: string, account: string): Promise<void> {
    if (!this.isDesktopEnv()) return
    await WailsBridge.deleteSecureCredential(`${service}:${account}`)
  }

  /** 保存或更新完整项目及其字幕集合 */
  public static async dbSaveProject(project: ProjectRecord, subtitles: SubtitleRecord[]): Promise<string> {
    if (!this.isDesktopEnv()) throw new Error('本地持久化仅在桌面客户端支持')
    return await WailsBridge.dbSaveProject(project, subtitles)
  }

  /** 读取项目详情及其全部字幕条目 */
  public static async dbLoadProject(projectId: string): Promise<ProjectDetail | null> {
    if (!this.isDesktopEnv()) return null
    return await WailsBridge.dbLoadProject(projectId)
  }

  /** 获取所有已保存的项目列表概要 */
  public static async dbListProjects(): Promise<ProjectRecord[]> {
    if (!this.isDesktopEnv()) return []
    return await WailsBridge.dbListProjects()
  }

  /** 删除项目及其所有关联字幕 */
  public static async dbDeleteProject(projectId: string): Promise<void> {
    if (!this.isDesktopEnv()) return
    await WailsBridge.dbDeleteProject(projectId)
  }

  /** 保存或更新批处理任务记录 */
  public static async dbSaveBatchTask(task: BatchTaskRecord): Promise<void> {
    if (!this.isDesktopEnv()) return
    await WailsBridge.dbSaveBatchTask(task)
  }

  /** 查询所有批处理任务列表 */
  public static async dbListBatchTasks(): Promise<BatchTaskRecord[]> {
    if (!this.isDesktopEnv()) return []
    return await WailsBridge.dbListBatchTasks()
  }

  /** 导出独立 .vidglyph 工程包 */
  public static async exportProjectBundle(projectId: string, outputPath: string): Promise<string> {
    if (!this.isDesktopEnv()) throw new Error('工程导出仅在桌面客户端支持')
    return await WailsBridge.exportProjectBundle(projectId, outputPath)
  }

  /** 导入 .vidglyph 工程包 */
  public static async importProjectBundle(bundlePath: string): Promise<ProjectDetail> {
    if (!this.isDesktopEnv()) throw new Error('工程导入仅在桌面客户端支持')
    const res = await WailsBridge.importProjectBundle(bundlePath)
    if (!res) throw new Error('导入工程包失败')
    return res
  }
}
