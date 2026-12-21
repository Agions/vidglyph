import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { NativeBridge } from '@/services'
import { useBatchStore } from './batchStore'

describe('batchStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('adds unique video paths, removes items, and blocks edits while running', () => {
    const store = useBatchStore()

    expect(store.addItem('/videos/a.mp4')).toBe(true)
    expect(store.addItem('/videos/a.mp4')).toBe(false)
    expect(store.addItem('/videos/b.mkv')).toBe(true)
    expect(store.queue).toHaveLength(2)
    expect(store.queue[0].name).toBe('a.mp4')

    store.isRunning = true
    expect(store.removeItem(store.queue[0].id)).toBe(false)
    expect(store.clearQueue()).toBe(false)

    store.isRunning = false
    expect(store.removeItem(store.queue[0].id)).toBe(true)
    expect(store.queue).toHaveLength(1)

    expect(store.clearQueue()).toBe(true)
    expect(store.queue).toHaveLength(0)
  })

  it('restores persisted batch tasks and resets interrupted processing items to pending', async () => {
    vi.spyOn(NativeBridge, 'isDesktopEnv').mockReturnValue(true)
    vi.spyOn(NativeBridge, 'dbListBatchTasks').mockResolvedValue([
      {
        id: 't1',
        videoPath: 'C:\\videos\\clip.mp4',
        status: 'processing',
        progress: 40,
        configJson: JSON.stringify({ subtitlesCount: 5 }),
        createdAt: 1000,
      },
      {
        id: 't2',
        videoPath: '/videos/done.mp4',
        status: 'completed',
        progress: 100,
        configJson: JSON.stringify({ subtitlesCount: 12 }),
        createdAt: 2000,
      },
    ])

    const store = useBatchStore()
    await store.loadPersistedQueue()

    expect(store.queue).toHaveLength(2)
    expect(store.queue[0]).toMatchObject({ id: 't1', name: 'clip.mp4', status: 'pending', progress: 0 })
    expect(store.queue[1]).toMatchObject({ id: 't2', name: 'done.mp4', status: 'completed', progress: 100, subtitlesCount: 12 })
  })
})
