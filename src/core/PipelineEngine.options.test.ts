import { beforeEach, describe, expect, it, vi } from 'vitest'
import { PipelineEngine } from './PipelineEngine'
import type { ExtractionStatePort, OCREngineResolver } from './ExtractionUseCase'
import type { IOCREngineProvider, OCRConfig, OCRItem } from '@/services/ocr/IOCREngine'
import type { ExtractionOptions } from './ExtractionConfig'

class CanvasMock {
  width = 0
  height = 0
  drawImage = vi.fn()
  getContext() {
    return this
  }
}

function createVideo(duration = 100) {
  return {
    duration,
    paused: true,
    currentTime: 33,
    videoWidth: 1920,
    videoHeight: 1080,
    pause: vi.fn(),
    play: vi.fn(async () => undefined),
    addEventListener: vi.fn((_e: string, l: EventListener) => l(new Event('seeked'))),
    removeEventListener: vi.fn(),
  } as unknown as HTMLVideoElement
}

function createState(config: OCRConfig, extractionOptions?: Partial<ExtractionOptions>) {
  const added: OCRItem[][] = []
  const progress: number[] = []
  const state: ExtractionStatePort = {
    getConfig: () => config,
    ...(extractionOptions ? { getExtractionOptions: () => extractionOptions } : {}),
    setExtracting: () => undefined,
    setProgress: (value) => progress.push(value),
    addSubtitles: (items) => added.push(items),
  }
  return { state, added, progress }
}

function createResolver(recognizeFrame: IOCREngineProvider['recognizeFrame']) {
  const engine: IOCREngineProvider = {
    engineName: 'Test OCR',
    mode: 'local',
    initialize: vi.fn(async () => undefined),
    recognizeFrame,
    destroy: vi.fn(async () => undefined),
  }
  return { resolver: { getEngine: vi.fn(async () => engine) } as OCREngineResolver }
}

const ROI = { x: 0, y: 0.7, width: 1, height: 0.3 }
const LOCAL = { mode: 'local' as const, language: 'chi_sim+eng' }

describe('PipelineEngine 参数化提取', () => {
  beforeEach(() => {
    vi.stubGlobal('HTMLCanvasElement', CanvasMock)
    vi.stubGlobal('document', { createElement: vi.fn(() => new CanvasMock()) })
  })

  it('按自定义区间与采样间隔抽帧并记录运行汇总', async () => {
    const { state, progress } = createState(LOCAL)
    const calls: unknown[] = []
    const { resolver } = createResolver(
      vi.fn(async (frame: unknown) => {
        calls.push(frame)
        return []
      }) as unknown as IOCREngineProvider['recognizeFrame'],
    )
    const pipeline = new PipelineEngine(state, resolver)

    const result = await pipeline.startExtraction(createVideo(100), ROI, {
      startTime: 10,
      endTime: 14,
      sampleInterval: 2,
    })

    expect(result).toBe('completed')
    expect(calls).toHaveLength(2)
    expect(progress).toEqual([0, 50, 100])
    expect(pipeline.getLastRunSummary()).toMatchObject({
      range: [10, 14],
      sampleInterval: 2,
      framesSkipped: 2,
    })
  })

  it('未显式传参时从状态端口读取配置', async () => {
    const { state, progress } = createState(LOCAL, { startTime: 0, endTime: 2, sampleInterval: 1 })
    const { resolver } = createResolver(vi.fn(async () => []))
    const pipeline = new PipelineEngine(state, resolver)

    await pipeline.startExtraction(createVideo(60), ROI)

    expect(progress).toEqual([0, 50, 100])
    expect(pipeline.getLastRunSummary()?.range).toEqual([0, 2])
  })

  it('低于置信度阈值的结果被丢弃并计数', async () => {
    const { state, added } = createState(LOCAL)
    const { resolver } = createResolver(
      vi.fn(async () => [
        { id: 'keep', startTime: 0, endTime: 0, text: '保留', confidence: 90 },
        { id: 'drop', startTime: 0, endTime: 0, text: '丢弃', confidence: 30 },
      ]),
    )
    const pipeline = new PipelineEngine(state, resolver)

    await pipeline.startExtraction(createVideo(2), ROI, { minConfidence: 60 })

    // 2 秒视频按 1 秒步长抽 2 帧，每帧仅保留高置信度条目
    expect(added.flat()).toHaveLength(2)
    expect(added.flat().every((item) => item.confidence >= 60)).toBe(true)
    expect(pipeline.getLastRunSummary()).toMatchObject({ framesProcessed: 2, filteredByConfidence: 2 })
  })

  it('单帧识别失败不中断整轮任务', async () => {
    const { state, progress } = createState(LOCAL)
    let call = 0
    const { resolver } = createResolver(
      vi.fn(async () => {
        call += 1
        if (call === 1) throw new Error('单帧失败')
        return [{ id: 'ok', startTime: 0, endTime: 0, text: '第二帧', confidence: 88 }]
      }),
    )
    const pipeline = new PipelineEngine(state, resolver)

    const result = await pipeline.startExtraction(createVideo(2), ROI)

    expect(result).toBe('completed')
    expect(progress).toEqual([0, 50, 100])
    expect(pipeline.getLastRunSummary()).toMatchObject({ framesProcessed: 1, framesSkipped: 1 })
  })

  it('非法配置在改动状态前直接抛错', async () => {
    const { state, progress } = createState(LOCAL)
    const { resolver } = createResolver(vi.fn(async () => []))
    const pipeline = new PipelineEngine(state, resolver)

    await expect(
      pipeline.startExtraction(createVideo(100), ROI, { sampleInterval: 0 }),
    ).rejects.toThrow('大于 0')
    expect(progress).toEqual([])
  })

  it('相同 ROI 像素帧命中 LRUCache，避免重复调用 OCR', async () => {
    const { state, added } = createState(LOCAL)
    const recognizeSpy = vi.fn(async () => [
      { id: 'dup', startTime: 0, endTime: 0, text: '重复帧字幕', confidence: 92 },
    ])
    const { resolver } = createResolver(recognizeSpy)

    // 构造支持 getImageData 的 mock 画布，返回高对比度条纹像素矩阵（避免被空帧检测跳过）
    const pixelBuf = new Uint8ClampedArray(40 * 40 * 4)
    for (let y = 0; y < 40; y++) {
      for (let x = 0; x < 40; x++) {
        const idx = (y * 40 + x) * 4
        const val = (Math.floor(x / 2) + Math.floor(y / 2)) % 2 === 0 ? 20 : 240
        pixelBuf[idx] = val
        pixelBuf[idx + 1] = val
        pixelBuf[idx + 2] = val
        pixelBuf[idx + 3] = 255
      }
    }
    const origCreateElement = document.createElement.bind(document)
    const createSpy = vi.spyOn(document, 'createElement').mockImplementation((tag: string) => {
      if (tag === 'canvas') {
        return {
          width: 40,
          height: 40,
          getContext: () => ({
            drawImage: vi.fn(),
            getImageData: () => ({ data: pixelBuf, width: 40, height: 40 }),
          }),
        } as unknown as HTMLCanvasElement
      }
      return origCreateElement(tag)
    })

    try {
      const pipeline = new PipelineEngine(state, resolver)
      const result = await pipeline.startExtraction(createVideo(3), ROI, { sampleInterval: 1 })

      expect(result).toBe('completed')
      // 3 秒视频按 1 秒步长抽 3 帧，相同 ROI 像素仅第 1 帧调用 OCR，其余 2 帧命中缓存
      expect(recognizeSpy).toHaveBeenCalledTimes(1)
      expect(added.flat()).toHaveLength(3)
    } finally {
      createSpy.mockRestore()
    }
  })
})
