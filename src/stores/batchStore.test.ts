import { describe, it, expect, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useBatchStore } from './batchStore'

describe('batchStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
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
})
