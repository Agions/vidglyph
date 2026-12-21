/**
 * @file wailsBridge.ts
 * @description Wails v3 Go 后端 IPC 桥接层，封装生成的 TypeScript 绑定与事件订阅。
 */

import { Call, Events } from '@wailsio/runtime'
import {
  FileService,
  KeyringService,
  PipelineService,
  StorageService,
  SystemService,
  VideoService,
  type BatchTaskRecord,
  type NativePipelineRequest,
  type ProjectDetail,
  type ProjectRecord,
  type SceneChange,
  type SceneDetectionConfig,
  type SubtitleRecord,
} from '@/bindings/vidglyph/internal/service'

export class WailsBridge {
  /** 检测当前是否运行在 Wails v3 原生桌面容器中 */
  public static isWailsEnv(): boolean {
    if (typeof window === 'undefined') return false
    const w = window as unknown as {
      webkit?: { messageHandlers?: { wails?: unknown } }
      chrome?: { webview?: unknown }
    }
    return (
      window.location?.hostname === 'wails.localhost' ||
      window.location?.protocol === 'wails:' ||
      Boolean(w.webkit?.messageHandlers?.wails) ||
      Boolean(w.chrome?.webview)
    )
  }

  public static async openVideoFileDialog(): Promise<string | null> {
    const path = await FileService.OpenVideoFileDialog()
    return path || null
  }

  public static async saveSubtitlesDialog(content: string, defaultName: string): Promise<string | null> {
    const path = await FileService.SaveSubtitlesFileDialog(defaultName, content)
    return path || null
  }

  public static async getVideoMetadata(filePath: string) {
    return await VideoService.GetVideoMetadata(filePath)
  }

  public static async detectScenes(filePath: string, config: SceneDetectionConfig): Promise<SceneChange[]> {
    return await VideoService.DetectScenes(filePath, config)
  }

  public static async autoDetectROI(filePath: string, timestamp: number, width: number, height: number) {
    return await VideoService.AutoDetectROI(filePath, timestamp, width, height)
  }

  public static async extractAudioWaveform(filePath: string, buckets = 140): Promise<number[]> {
    const res = await Call.ByName('vidglyph/internal/service.VideoService.ExtractAudioWaveform', filePath, buckets)
    return Array.isArray(res) ? (res as number[]) : []
  }

  public static async checkNativeOcrReady() {
    return await SystemService.CheckNativeOcrReady()
  }

  public static async checkSystemDependencies() {
    return await SystemService.CheckSystemDependencies()
  }

  public static async checkGpuCapability() {
    return await SystemService.CheckGpuCapability()
  }

  public static async getTesseractLanguages(): Promise<string[]> {
    return await SystemService.GetTesseractLanguages()
  }

  public static async startNativePipeline(
    request: NativePipelineRequest,
    callbacks: {
      onProgress?: (payload: Record<string, unknown>) => void
      onSubtitle?: (payload: Record<string, unknown>) => void
      onFinished?: (payload: Record<string, unknown>) => void
    } = {},
  ): Promise<{ taskId: string; unlisten: () => void }> {
    const unlistens: Array<() => void> = []

    if (callbacks.onProgress) {
      unlistens.push(
        Events.On('vidglyph://pipeline-progress', (ev) => {
          const data = (ev.data ?? {}) as Record<string, unknown>
          if (!request.taskId || data.taskId === request.taskId) {
            callbacks.onProgress?.(data)
          }
        }),
      )
    }

    if (callbacks.onSubtitle) {
      unlistens.push(
        Events.On('vidglyph://pipeline-subtitle', (ev) => {
          const data = (ev.data ?? {}) as Record<string, unknown>
          if (!request.taskId || data.taskId === request.taskId) {
            callbacks.onSubtitle?.(data)
          }
        }),
      )
    }

    if (callbacks.onFinished) {
      unlistens.push(
        Events.On('vidglyph://pipeline-finished', (ev) => {
          const data = (ev.data ?? {}) as Record<string, unknown>
          if (!request.taskId || data.taskId === request.taskId) {
            callbacks.onFinished?.(data)
          }
        }),
      )
    }

    const cleanup = () => {
      for (const u of unlistens) {
        try {
          u()
        } catch {
          // ignore
        }
      }
      unlistens.length = 0
    }

    try {
      const taskId = await PipelineService.StartNativePipeline(request)
      return { taskId, unlisten: cleanup }
    } catch (err) {
      cleanup()
      throw err
    }
  }

  public static async cancelNativePipeline(taskId: string): Promise<void> {
    await PipelineService.CancelNativePipeline(taskId)
  }

  public static async saveSecureCredential(key: string, secret: string): Promise<void> {
    await KeyringService.SaveSecureCredential(key, secret)
  }

  public static async getSecureCredential(key: string): Promise<string | null> {
    const val = await KeyringService.GetSecureCredential(key)
    return val || null
  }

  public static async deleteSecureCredential(key: string): Promise<void> {
    await KeyringService.DeleteSecureCredential(key)
  }

  public static async dbSaveProject(project: ProjectRecord, subtitles: SubtitleRecord[]): Promise<string> {
    await StorageService.SaveProject(project, subtitles)
    return project.id
  }

  public static async dbLoadProject(projectId: string): Promise<ProjectDetail | null> {
    return await StorageService.LoadProject(projectId)
  }

  public static async dbListProjects(): Promise<ProjectRecord[]> {
    return await StorageService.ListProjects()
  }

  public static async dbDeleteProject(projectId: string): Promise<void> {
    await StorageService.DeleteProject(projectId)
  }

  public static async dbSaveBatchTask(task: BatchTaskRecord): Promise<void> {
    await StorageService.SaveBatchTask(task)
  }

  public static async dbListBatchTasks(): Promise<BatchTaskRecord[]> {
    return await StorageService.ListBatchTasks()
  }

  public static async exportProjectBundle(projectId: string, outputPath: string): Promise<string> {
    await StorageService.ExportProjectBundle(projectId, outputPath)
    return outputPath
  }

  public static async importProjectBundle(bundlePath: string): Promise<ProjectDetail | null> {
    return await StorageService.ImportProjectBundle(bundlePath)
  }
}
