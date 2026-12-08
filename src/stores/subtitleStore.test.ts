import { describe, it, expect, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useSubtitleStore } from './subtitleStore'

describe('subtitleStore undo/redo', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('supports undo and redo for text updates, removals, and clear', () => {
    const store = useSubtitleStore()
    store.addSubtitles([
      { id: '1', startTime: 0, endTime: 1000, text: '第一句', confidence: 0.95 },
      { id: '2', startTime: 1500, endTime: 2500, text: '第二句', confidence: 0.90 },
    ])

    expect(store.canUndo).toBe(false)
    expect(store.canRedo).toBe(false)

    store.updateSubtitleText('1', '修改后第一句')
    expect(store.subtitles[0].text).toBe('修改后第一句')
    expect(store.canUndo).toBe(true)

    store.removeSubtitle('2')
    expect(store.subtitles).toHaveLength(1)

    expect(store.undo()).toBe(true)
    expect(store.subtitles).toHaveLength(2)
    expect(store.subtitles[0].text).toBe('修改后第一句')
    expect(store.canRedo).toBe(true)

    expect(store.undo()).toBe(true)
    expect(store.subtitles[0].text).toBe('第一句')

    expect(store.redo()).toBe(true)
    expect(store.subtitles[0].text).toBe('修改后第一句')

    store.clearSubtitles()
    expect(store.subtitles).toHaveLength(0)
    expect(store.canRedo).toBe(false)

    expect(store.undo()).toBe(true)
    expect(store.subtitles).toHaveLength(2)
  })
})
