import { ref } from 'vue'

export interface NotificationAction {
  label: string
  onClick: () => void
}

export interface NotificationOptions {
  duration?: number
  detail?: string
  action?: NotificationAction
}

export interface Notification {
  id: number
  type: 'success' | 'error' | 'info' | 'warning'
  message: string
  duration: number
  detail?: string
  action?: NotificationAction
  count: number
  paused?: boolean
}

const notifications = ref<Notification[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
const remainingMs = new Map<number, number>()
const startedAt = new Map<number, number>()
let nextId = 1

const MAX_VISIBLE = 5

function clearTimer(id: number) {
  const timer = timers.get(id)
  if (timer) {
    clearTimeout(timer)
    timers.delete(id)
  }
}

export function useNotification() {
  function remove(id: number) {
    clearTimer(id)
    remainingMs.delete(id)
    startedAt.delete(id)
    const idx = notifications.value.findIndex((n) => n.id === id)
    if (idx !== -1) {
      notifications.value.splice(idx, 1)
    }
  }

  function scheduleRemoval(id: number, delay: number) {
    clearTimer(id)
    if (delay <= 0) return
    remainingMs.set(id, delay)
    startedAt.set(id, Date.now())
    timers.set(
      id,
      setTimeout(() => remove(id), delay),
    )
  }

  function pause(id: number) {
    const item = notifications.value.find((n) => n.id === id)
    if (!item || item.paused || item.duration <= 0) return
    item.paused = true
    const start = startedAt.get(id) ?? Date.now()
    const rem = Math.max(400, (remainingMs.get(id) ?? item.duration) - (Date.now() - start))
    remainingMs.set(id, rem)
    clearTimer(id)
  }

  function resume(id: number) {
    const item = notifications.value.find((n) => n.id === id)
    if (!item || !item.paused || item.duration <= 0) return
    item.paused = false
    scheduleRemoval(id, remainingMs.get(id) ?? item.duration)
  }

  function notify(
    type: Notification['type'],
    message: string,
    durationOrOptions: number | NotificationOptions = type === 'error' ? 6000 : 4000,
  ) {
    const opts: NotificationOptions =
      typeof durationOrOptions === 'number'
        ? { duration: durationOrOptions }
        : durationOrOptions
    const duration = opts.duration ?? (type === 'error' ? 6000 : 4000)

    // Deduplicate identical active notifications by folding into a counter badge.
    const existing = notifications.value.find((n) => n.type === type && n.message === message)
    if (existing) {
      existing.count += 1
      if (opts.detail) existing.detail = opts.detail
      if (opts.action) existing.action = opts.action
      existing.paused = false
      scheduleRemoval(existing.id, duration)
      return existing.id
    }

    const id = nextId++
    notifications.value.push({
      id,
      type,
      message,
      duration,
      detail: opts.detail,
      action: opts.action,
      count: 1,
      paused: false,
    })

    if (notifications.value.length > MAX_VISIBLE) {
      const oldest = notifications.value[0]
      if (oldest) remove(oldest.id)
    }

    scheduleRemoval(id, duration)
    return id
  }

  function success(message: string, options?: number | NotificationOptions) {
    return notify('success', message, options)
  }

  function error(message: string, options?: number | NotificationOptions) {
    return notify('error', message, options)
  }

  function info(message: string, options?: number | NotificationOptions) {
    return notify('info', message, options)
  }

  function warn(message: string, options?: number | NotificationOptions) {
    return notify('warning', message, options)
  }

  return {
    notifications,
    notify,
    remove,
    pause,
    resume,
    success,
    error,
    info,
    warn,
  }
}
