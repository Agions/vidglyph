/**
 * @file batchStore.ts
 * @description 批量提取流水线队列与运行状态 Store（弹窗关闭后保留任务进度与队列）。
 */

import { defineStore } from 'pinia'
import { ref } from 'vue'
import { NativeBridge } from '@/services'

export interface BatchItem {
  id: string
  path: string
  name: string
  status: 'pending' | 'processing' | 'completed' | 'failed'
  progress: number
  subtitlesCount: number
  error?: string
}

export const useBatchStore = defineStore('batch', () => {
  const queue = ref<BatchItem[]>([])
  const isRunning = ref(false)
  const isCancelRequested = ref(false)
  const selectedLanguage = ref('ch')
  const sampleInterval = ref(1.0)
  let currentRunningTaskId: string | null = null

  function persistItem(item: BatchItem) {
    if (!NativeBridge.isDesktopEnv()) return
    void NativeBridge.dbSaveBatchTask({
      id: item.id,
      videoPath: item.path,
      status: item.status,
      progress: item.progress,
      configJson: JSON.stringify({
        language: selectedLanguage.value,
        sampleInterval: sampleInterval.value,
        subtitlesCount: item.subtitlesCount,
      }),
      errorMsg: item.error ?? null,
      createdAt: Date.now(),
      finishedAt: item.status === 'completed' || item.status === 'failed' ? Date.now() : null,
    }).catch(() => {})
  }

  async function loadPersistedQueue() {
    if (!NativeBridge.isDesktopEnv() || queue.value.length > 0) return
    try {
      const records = await NativeBridge.dbListBatchTasks()
      queue.value = records.map((rec) => {
        let subtitlesCount = 0
        try {
          const cfg = JSON.parse(rec.configJson || '{}') as { subtitlesCount?: number }
          subtitlesCount = cfg.subtitlesCount ?? 0
        } catch {
          // ignore
        }
        const status: BatchItem['status'] =
          rec.status === 'completed' || rec.status === 'failed' ? rec.status : 'pending'
        return {
          id: rec.id,
          path: rec.videoPath,
          name: rec.videoPath.split(/[/\\]/).pop() || rec.videoPath,
          status,
          progress: status === 'completed' ? 100 : 0,
          subtitlesCount,
          error: rec.errorMsg ?? undefined,
        }
      })
    } catch {
      // ignore
    }
  }

  function addItem(path: string): boolean {
    if (queue.value.some((item) => item.path === path)) {
      return false
    }
    const name = path.split(/[/\\]/).pop() || path
    const item: BatchItem = {
      id: `batch_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`,
      path,
      name,
      status: 'pending',
      progress: 0,
      subtitlesCount: 0,
    }
    queue.value.push(item)
    persistItem(item)
    return true
  }

  function removeItem(id: string): boolean {
    if (isRunning.value) return false
    queue.value = queue.value.filter((item) => item.id !== id)
    return true
  }

  function clearQueue(): boolean {
    if (isRunning.value) return false
    queue.value = []
    return true
  }

  async function startBatch(onNotify?: {
    warn: (msg: string) => void
    success: (msg: string) => void
    info: (msg: string) => void
  }) {
    if (queue.value.length === 0) {
      onNotify?.warn('请先添加待处理的视频')
      return
    }
    if (isRunning.value) return

    isRunning.value = true
    isCancelRequested.value = false

    for (const item of queue.value) {
      if (isCancelRequested.value) break
      if (item.status === 'completed') continue

      item.status = 'processing'
      item.progress = 0
      item.error = undefined

      try {
        if (NativeBridge.isDesktopEnv()) {
          const defaultRoi = { x: 0.1, y: 0.72, width: 0.8, height: 0.2 }
          await new Promise<void>((resolve, reject) => {
            NativeBridge.startNativePipeline(
              {
                videoPath: item.path,
                roi: defaultRoi,
                sampleInterval: sampleInterval.value,
                language: selectedLanguage.value,
              },
              {
                onProgress: (prog) => {
                  item.progress = Math.round(prog.percent)
                },
                onSubtitle: () => {
                  item.subtitlesCount += 1
                },
                onFinished: (fin) => {
                  currentRunningTaskId = null
                  if (fin.status === 'completed') {
                    item.status = 'completed'
                    item.progress = 100
                    resolve()
                  } else if (fin.status === 'cancelled') {
                    item.status = 'pending'
                    resolve()
                  } else {
                    item.status = 'failed'
                    item.error = fin.errorMessage || '提取出错'
                    reject(new Error(item.error))
                  }
                },
              },
            )
              .then(({ taskId }) => {
                currentRunningTaskId = taskId
              })
              .catch(reject)
          })
        } else {
          for (let p = 20; p <= 100; p += 20) {
            if (isCancelRequested.value) break
            await new Promise((r) => setTimeout(r, 300))
            item.progress = p
          }
          if (!isCancelRequested.value) {
            item.status = 'completed'
            item.subtitlesCount = Math.floor(Math.random() * 40) + 15
          } else {
            item.status = 'pending'
          }
        }
      } catch (err: unknown) {
        item.status = 'failed'
        item.error = err instanceof Error ? err.message : String(err)
      } finally {
        persistItem(item)
      }
    }

    isRunning.value = false
    if (isCancelRequested.value) {
      onNotify?.info('批量提取流水线已停止')
    } else {
      onNotify?.success('批量提取流水线全部任务执行完毕')
    }
  }

  function cancelBatch() {
    isCancelRequested.value = true
    if (currentRunningTaskId && NativeBridge.isDesktopEnv()) {
      void NativeBridge.cancelNativePipeline(currentRunningTaskId)
    }
  }

  return {
    queue,
    isRunning,
    isCancelRequested,
    selectedLanguage,
    sampleInterval,
    addItem,
    removeItem,
    clearQueue,
    startBatch,
    cancelBatch,
    loadPersistedQueue,
  }
})
