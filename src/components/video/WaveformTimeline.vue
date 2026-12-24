<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { NativeBridge } from '@/services/nativeBridge'
import { useSubtitleStore } from '@/stores'
import { formatTimecode } from '@/utils/subtitle-format'
import { getConfidenceLevel } from '@/utils/confidence'

type DragMode = 'scrub' | 'move' | 'resize-start' | 'resize-end'

interface DragState {
  mode: DragMode
  subtitleId: string | null
  initialClientX: number
  initialStartMs: number
  initialEndMs: number
  historyRecorded: boolean
}

const subtitleStore = useSubtitleStore()
const viewportRef = ref<HTMLDivElement | null>(null)
const canvasRef = ref<HTMLDivElement | null>(null)
const hoveredSubtitle = ref<string | null>(null)
const zoom = ref(1)
const snapLinePercent = ref<number | null>(null)
const dragTooltip = ref<{ text: string; percent: number } | null>(null)
const dragState = ref<DragState | null>(null)

const duration = computed(() => Math.max(1, subtitleStore.videoDuration || 100))
const durationMs = computed(() => duration.value * 1000)
const currentTime = computed(() => subtitleStore.currentTime || 0)

const playheadPercent = computed(() => {
  return Math.min(100, Math.max(0, (currentTime.value / duration.value) * 100))
})

const rulerTicks = computed(() => {
  const steps = Math.max(4, Math.min(20, Math.round(4 * zoom.value)))
  const ticks: Array<{ percent: number; label: string }> = []
  for (let i = 0; i <= steps; i++) {
    const f = i / steps
    ticks.push({
      percent: f * 100,
      label: formatTimecode(f * durationMs.value).split('.')[0],
    })
  }
  return ticks
})

const audioPeaks = ref<number[]>([])

watch(
  () => subtitleStore.videoPath,
  async (path) => {
    if (!path || !NativeBridge.isDesktopEnv()) {
      audioPeaks.value = []
      return
    }
    try {
      audioPeaks.value = await NativeBridge.extractAudioWaveform(path, 160)
    } catch {
      audioPeaks.value = []
    }
  },
  { immediate: true },
)

const waveformBars = computed(() => {
  const count = 160
  const peaks = audioPeaks.value
  const bars: { height: number; percent: number }[] = []
  for (let i = 0; i < count; i++) {
    const height =
      peaks.length > 0
        ? Math.max(12, Math.min(96, Math.round((peaks[i] ?? 0) * 96)))
        : 16
    const percent = (i / count) * 100
    bars.push({ height, percent })
  }
  return bars
})

function getBlockStyle(startTimeMs: number, endTimeMs: number) {
  const startSec = startTimeMs / 1000
  const endSec = endTimeMs / 1000
  const left = (startSec / duration.value) * 100
  const width = Math.max(0.6, ((endSec - startSec) / duration.value) * 100)

  return {
    left: `${Math.min(99.5, Math.max(0, left))}%`,
    width: `${Math.min(100 - Math.max(0, left), width)}%`,
  }
}

function getBlockClass(id: string, startTimeMs: number, endTimeMs: number, confidence: number) {
  const isCurrent = currentTime.value * 1000 >= startTimeMs && currentTime.value * 1000 <= endTimeMs
  const isSelected = subtitleStore.selectedSubtitleId === id
  const level = getConfidenceLevel(confidence)

  return [
    'nle-cue-block',
    isCurrent ? 'is-current' : level === 'low' ? 'is-low' : 'is-normal',
    isSelected ? 'is-selected' : '',
    dragState.value?.subtitleId === id ? 'is-dragging' : '',
  ]
}

function clientXToTimeSec(clientX: number): number {
  const el = canvasRef.value
  if (!el || duration.value <= 0) return 0
  const rect = el.getBoundingClientRect()
  const ratio = Math.max(0, Math.min(1, (clientX - rect.left) / Math.max(1, rect.width)))
  return ratio * duration.value
}

function findSnapMs(candidateMs: number, ignoreId: string | null): { ms: number; snapped: boolean } {
  const el = canvasRef.value
  const pxPerMs = el ? el.getBoundingClientRect().width / Math.max(1, durationMs.value) : 0
  const thresholdMs = pxPerMs > 0 ? 7 / pxPerMs : 120

  const targets: number[] = [currentTime.value * 1000]
  for (const sub of subtitleStore.subtitles) {
    if (sub.id === ignoreId) continue
    targets.push(sub.startTime, sub.endTime)
  }

  let best = candidateMs
  let bestDist = thresholdMs + 1
  for (const t of targets) {
    const d = Math.abs(t - candidateMs)
    if (d <= thresholdMs && d < bestDist) {
      bestDist = d
      best = t
    }
  }
  return { ms: best, snapped: bestDist <= thresholdMs }
}

function updatePlayheadFromClientX(clientX: number) {
  const nextSec = clientXToTimeSec(clientX)
  subtitleStore.currentTime = Number(nextSec.toFixed(2))
}

function startPointerDrag(state: DragState) {
  dragState.value = state
  window.addEventListener('pointermove', onWindowPointerMove)
  window.addEventListener('pointerup', onWindowPointerUp)
  window.addEventListener('pointercancel', onWindowPointerUp)
}

function stopPointerDrag() {
  window.removeEventListener('pointermove', onWindowPointerMove)
  window.removeEventListener('pointerup', onWindowPointerUp)
  window.removeEventListener('pointercancel', onWindowPointerUp)
  dragState.value = null
  snapLinePercent.value = null
  dragTooltip.value = null
}

function onWindowPointerMove(event: MouseEvent) {
  const state = dragState.value
  if (!state) return

  if (state.mode === 'scrub') {
    updatePlayheadFromClientX(event.clientX)
    dragTooltip.value = {
      text: formatTimecode(subtitleStore.currentTime * 1000),
      percent: playheadPercent.value,
    }
    return
  }

  const el = canvasRef.value
  if (!el || !state.subtitleId) return
  const width = Math.max(1, el.getBoundingClientRect().width)
  const deltaPx = event.clientX - state.initialClientX
  if (!state.historyRecorded && Math.abs(deltaPx) < 3) return

  if (!state.historyRecorded) {
    subtitleStore.recordHistorySnapshot()
    state.historyRecorded = true
  }

  const deltaMs = (deltaPx / width) * durationMs.value
  const spanMs = Math.max(100, state.initialEndMs - state.initialStartMs)

  if (state.mode === 'move') {
    const rawStart = Math.max(0, Math.min(durationMs.value - spanMs, state.initialStartMs + deltaMs))
    const snapStart = findSnapMs(rawStart, state.subtitleId)
    const snapEnd = findSnapMs(rawStart + spanMs, state.subtitleId)
    let nextStart = rawStart
    if (snapStart.snapped) {
      nextStart = snapStart.ms
      snapLinePercent.value = (nextStart / durationMs.value) * 100
    } else if (snapEnd.snapped) {
      nextStart = Math.max(0, snapEnd.ms - spanMs)
      snapLinePercent.value = (snapEnd.ms / durationMs.value) * 100
    } else {
      snapLinePercent.value = null
    }
    const nextEnd = Math.min(durationMs.value, nextStart + spanMs)
    subtitleStore.updateSubtitleTiming(state.subtitleId, nextStart, nextEnd, false)
    dragTooltip.value = {
      text: `${formatTimecode(nextStart)} → ${formatTimecode(nextEnd)}`,
      percent: (nextStart / durationMs.value) * 100,
    }
    return
  }

  if (state.mode === 'resize-start') {
    const maxStart = state.initialEndMs - 150
    const rawStart = Math.max(0, Math.min(maxStart, state.initialStartMs + deltaMs))
    const snap = findSnapMs(rawStart, state.subtitleId)
    const nextStart = snap.snapped ? Math.min(maxStart, snap.ms) : rawStart
    snapLinePercent.value = snap.snapped ? (nextStart / durationMs.value) * 100 : null
    subtitleStore.updateSubtitleTiming(state.subtitleId, nextStart, state.initialEndMs, false)
    dragTooltip.value = {
      text: formatTimecode(nextStart),
      percent: (nextStart / durationMs.value) * 100,
    }
    return
  }

  if (state.mode === 'resize-end') {
    const minEnd = state.initialStartMs + 150
    const rawEnd = Math.min(durationMs.value, Math.max(minEnd, state.initialEndMs + deltaMs))
    const snap = findSnapMs(rawEnd, state.subtitleId)
    const nextEnd = snap.snapped ? Math.max(minEnd, snap.ms) : rawEnd
    snapLinePercent.value = snap.snapped ? (nextEnd / durationMs.value) * 100 : null
    subtitleStore.updateSubtitleTiming(state.subtitleId, state.initialStartMs, nextEnd, false)
    dragTooltip.value = {
      text: formatTimecode(nextEnd),
      percent: (nextEnd / durationMs.value) * 100,
    }
  }
}

function onWindowPointerUp() {
  stopPointerDrag()
}

function onCanvasPointerDown(event: MouseEvent) {
  if (event.button !== 0) return
  updatePlayheadFromClientX(event.clientX)
  startPointerDrag({
    mode: 'scrub',
    subtitleId: null,
    initialClientX: event.clientX,
    initialStartMs: 0,
    initialEndMs: 0,
    historyRecorded: true,
  })
}

function onCuePointerDown(event: MouseEvent, mode: DragMode, id: string, startMs: number, endMs: number) {
  if (event.button !== 0) return
  event.stopPropagation()
  subtitleStore.selectedSubtitleId = id
  subtitleStore.currentTime = Number((startMs / 1000).toFixed(2))
  startPointerDrag({
    mode,
    subtitleId: id,
    initialClientX: event.clientX,
    initialStartMs: startMs,
    initialEndMs: endMs,
    historyRecorded: false,
  })
}

function setZoom(next: number) {
  zoom.value = Math.max(1, Math.min(8, Number(next.toFixed(1))))
}

function onTimelineWheel(event: WheelEvent) {
  if (event.ctrlKey || event.metaKey) {
    event.preventDefault()
    const step = event.deltaY < 0 ? 0.5 : -0.5
    setZoom(zoom.value + step)
    return
  }
  if (zoom.value > 1 && Math.abs(event.deltaX) > Math.abs(event.deltaY)) {
    return
  }
  if (duration.value <= 0) return
  event.preventDefault()
  const delta = event.deltaY > 0 ? 0.5 : -0.5
  const nextTime = Math.min(duration.value, Math.max(0, subtitleStore.currentTime + delta))
  subtitleStore.currentTime = Number(nextTime.toFixed(2))
}

onUnmounted(() => {
  stopPointerDrag()
})
</script>

<template>
  <div class="nle-timeline-container select-none">
    <!-- Header Info Strip -->
    <div class="nle-timeline-meta">
      <div class="nle-meta-left">
        <span class="nle-meta-dot"></span>
        <span class="nle-meta-title">时间轴</span>
        <span class="nle-meta-sep">|</span>
        <span class="nle-meta-count">{{ subtitleStore.subtitles.length }} 条字幕</span>
      </div>

      <span v-if="hoveredSubtitle && !dragTooltip" class="nle-hover-preview">
        {{ hoveredSubtitle }}
      </span>
      <span v-else-if="dragTooltip" class="nle-hover-preview is-drag">
        {{ dragTooltip.text }}
      </span>

      <div class="nle-meta-right">
        <div class="nle-zoom-control" title="时间轴水平缩放（或按住 ⌘/Ctrl + 滚轮）">
          <button type="button" class="nle-zoom-btn" aria-label="缩小时间轴" @click="setZoom(zoom - 0.5)">−</button>
          <input
            type="range"
            min="1"
            max="8"
            step="0.5"
            :value="zoom"
            class="nle-zoom-slider"
            aria-label="时间轴缩放倍率"
            @input="setZoom(Number(($event.target as HTMLInputElement).value))"
          />
          <button type="button" class="nle-zoom-btn" aria-label="放大时间轴" @click="setZoom(zoom + 0.5)">+</button>
          <span class="nle-zoom-label">{{ zoom.toFixed(1) }}×</span>
        </div>

        <span class="nle-meta-timecode">
          <span class="text-cyan-400 font-semibold">{{ formatTimecode(currentTime * 1000) }}</span>
          <span class="text-slate-600 mx-1">/</span>
          <span>{{ formatTimecode(durationMs) }}</span>
        </span>
      </div>
    </div>

    <!-- Dual-Track NLE Grid -->
    <div class="nle-tracks-shell">
      <!-- Track Labels Column -->
      <div class="nle-track-labels">
        <div class="nle-track-label-spacer"></div>
        <div class="nle-track-label">
          <span class="nle-track-tag is-audio">A1</span>
          <span>音频轨</span>
        </div>
        <div class="nle-track-label">
          <span class="nle-track-tag is-sub">S1</span>
          <span>字幕轨</span>
        </div>
      </div>

      <!-- Scrollable Viewport for Zoomed Tracks -->
      <div ref="viewportRef" class="nle-tracks-viewport" @wheel="onTimelineWheel">
        <!-- Interactive Tracks Area -->
        <div
          ref="canvasRef"
          class="nle-tracks-canvas"
          :class="{ 'is-scrubbing': dragState?.mode === 'scrub' }"
          :style="{ width: `${zoom * 100}%` }"
          @pointerdown="onCanvasPointerDown"
        >
          <!-- Time Ruler -->
          <div class="nle-ruler">
            <div
              v-for="tick in rulerTicks"
              :key="tick.percent"
              class="nle-ruler-tick"
              :style="{ left: `${tick.percent}%` }"
            >
              <span class="nle-ruler-label">{{ tick.label }}</span>
            </div>
          </div>

          <!-- A1 Audio Waveform Track -->
          <div class="nle-track-row is-audio">
            <div class="nle-waveform-bars">
              <div
                v-for="(bar, idx) in waveformBars"
                :key="idx"
                class="nle-wave-bar"
                :class="{ 'is-played': bar.percent <= playheadPercent }"
                :style="{ height: `${bar.height}%` }"
              ></div>
            </div>
          </div>

          <!-- S1 Subtitles Cue Track -->
          <div class="nle-track-row is-subtitles">
            <div
              v-for="sub in subtitleStore.subtitles"
              :key="sub.id"
              :style="getBlockStyle(sub.startTime, sub.endTime)"
              :class="getBlockClass(sub.id, sub.startTime, sub.endTime, sub.confidence)"
              :title="`[${formatTimecode(sub.startTime)} → ${formatTimecode(sub.endTime)}] ${sub.text}（拖拽移动，拖拽左右边缘微调）`"
              @mouseenter="hoveredSubtitle = sub.text"
              @mouseleave="hoveredSubtitle = null"
              @pointerdown="onCuePointerDown($event, 'move', sub.id, sub.startTime, sub.endTime)"
            >
              <span
                class="nle-cue-handle is-left"
                title="拖拽调整开始时间"
                @pointerdown="onCuePointerDown($event, 'resize-start', sub.id, sub.startTime, sub.endTime)"
              />
              <span class="truncate pointer-events-none">{{ sub.text }}</span>
              <span
                class="nle-cue-handle is-right"
                title="拖拽调整结束时间"
                @pointerdown="onCuePointerDown($event, 'resize-end', sub.id, sub.startTime, sub.endTime)"
              />
            </div>
          </div>

          <!-- Snap Guide Line -->
          <div
            v-if="snapLinePercent !== null"
            class="nle-snap-line"
            :style="{ left: `${snapLinePercent}%` }"
          />

          <!-- Cyan Vertical Playhead Needle -->
          <div
            class="nle-playhead"
            :style="{ left: `${playheadPercent}%` }"
          >
            <div class="nle-playhead-cap"></div>
            <div class="nle-playhead-line"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.nle-timeline-container {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.nle-timeline-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 11px;
  font-family: $font-mono;
  color: $text-muted;
}

.nle-meta-left,
.nle-meta-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.nle-meta-dot {
  width: 6px;
  height: 6px;
  border-radius: 9999px;
  background: $primary;
}

.nle-meta-title {
  color: $text-secondary;
  font-weight: 600;
}

.nle-meta-sep {
  color: $border;
}

.nle-hover-preview {
  color: #67e8f9;
  font-family: $font-text;
  max-width: 340px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  background: $bg-elevated;
  border: 1px solid rgba(6, 182, 212, 0.35);
  padding: 1px 8px;
  border-radius: 4px;

  &.is-drag {
    font-family: $font-mono;
    color: #fde68a;
    border-color: rgba(251, 191, 36, 0.45);
  }
}

.nle-zoom-control {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 1px 6px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.07);
}

.nle-zoom-btn {
  width: 16px;
  height: 16px;
  border-radius: 4px;
  color: $text-secondary;
  font-size: 12px;
  line-height: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;

  &:hover {
    background: rgba(255, 255, 255, 0.08);
    color: #ffffff;
  }
}

.nle-zoom-slider {
  width: 58px;
  height: 3px;
  padding: 0;
  border: none;
  background: transparent;
  accent-color: #38bdf8;
  cursor: pointer;
}

.nle-zoom-label {
  min-width: 28px;
  text-align: right;
  font-size: 10px;
  color: #94a3b8;
}

.nle-tracks-shell {
  display: flex;
  border: 1px solid $border;
  border-radius: 8px;
  background: $bg-base;
  overflow: hidden;
}

.nle-track-labels {
  width: 88px;
  flex-shrink: 0;
  background: #0d1017;
  border-right: 1px solid rgba(255, 255, 255, 0.07);
  display: flex;
  flex-direction: column;
}

.nle-track-label-spacer {
  height: 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.nle-track-label {
  height: 38px;
  padding: 0 10px;
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 10.5px;
  font-weight: 600;
  color: $text-secondary;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);

  &:last-child {
    border-bottom: none;
  }
}

.nle-track-tag {
  font-family: $font-mono;
  font-size: 9px;
  font-weight: 700;
  padding: 2px 5px;
  border-radius: 4px;

  &.is-audio {
    background: rgba(56, 189, 248, 0.16);
    color: #38bdf8;
    border: 1px solid rgba(56, 189, 248, 0.28);
  }

  &.is-sub {
    background: rgba(16, 185, 129, 0.16);
    color: #34d399;
    border: 1px solid rgba(16, 185, 129, 0.28);
  }
}

.nle-tracks-viewport {
  flex: 1;
  min-width: 0;
  overflow-x: auto;
  overflow-y: hidden;
  @include custom-scrollbar(6px);
}

.nle-tracks-canvas {
  position: relative;
  min-width: 100%;
  background: #0a0c12;
  cursor: pointer;

  &.is-scrubbing {
    cursor: ew-resize;
  }
}

.nle-ruler {
  position: relative;
  height: 20px;
  background: #0e1119;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
  overflow: hidden;
}

.nle-ruler-tick {
  position: absolute;
  top: 0;
  bottom: 0;
  border-left: 1px solid rgba(255, 255, 255, 0.1);
  padding-left: 5px;
  display: flex;
  align-items: center;
  transform: translateX(-1px);

  &:last-child {
    transform: translateX(-100%);
    padding-left: 0;
    padding-right: 5px;
    border-left: none;
    border-right: 1px solid rgba(255, 255, 255, 0.1);
  }
}

.nle-ruler-label {
  font-family: $font-mono;
  font-size: 9px;
  color: #6b768c;
}

.nle-track-row {
  position: relative;
  height: 38px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);

  &:last-of-type {
    border-bottom: none;
  }
}

.nle-waveform-bars {
  position: absolute;
  inset: 5px 6px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  pointer-events: none;
}

.nle-wave-bar {
  width: 2px;
  border-radius: 2px;
  background: linear-gradient(180deg, rgba(148, 163, 184, 0.42), rgba(100, 116, 139, 0.22));
  transition: background var(--motion-fast) ease;

  &.is-played {
    background: linear-gradient(180deg, #38bdf8, #818cf8);
  }
}

.nle-cue-block {
  position: absolute;
  top: 4px;
  bottom: 4px;
  border-radius: 4px;
  padding: 0 7px;
  display: flex;
  align-items: center;
  font-size: 10px;
  color: $text-primary;
  cursor: grab;
  transition: border-color var(--motion-fast) ease, background var(--motion-fast) ease;

  &.is-dragging {
    cursor: grabbing;
    z-index: 25;
    box-shadow: 0 0 0 1px rgba(251, 191, 36, 0.7), 0 4px 14px rgba(0, 0, 0, 0.5);
  }

  &.is-selected {
    box-shadow: 0 0 0 1px #38bdf8;
  }

  &.is-normal {
    background: rgba(6, 182, 212, 0.22);
    border: 1px solid rgba(6, 182, 212, 0.5);

    &:hover {
      background: rgba(6, 182, 212, 0.35);
    }
  }

  &.is-low {
    background: rgba(245, 158, 11, 0.22);
    border: 1px solid rgba(245, 158, 11, 0.65);
    color: #fde68a;

    &:hover {
      background: rgba(245, 158, 11, 0.35);
    }
  }

  &.is-current {
    background: rgba(16, 185, 129, 0.35);
    border: 1px solid #34d399;
    z-index: 20;
  }
}

.nle-cue-handle {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 6px;
  cursor: ew-resize;
  z-index: 2;

  &.is-left {
    left: 0;
    border-radius: 4px 0 0 4px;
  }

  &.is-right {
    right: 0;
    border-radius: 0 4px 4px 0;
  }

  &:hover {
    background: rgba(255, 255, 255, 0.28);
  }
}

.nle-snap-line {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 1px;
  background: #fbbf24;
  box-shadow: 0 0 6px rgba(251, 191, 36, 0.8);
  pointer-events: none;
  z-index: 28;
}

.nle-playhead {
  position: absolute;
  top: 0;
  bottom: 0;
  z-index: 30;
  pointer-events: none;
  transform: translateX(-50%);
  display: flex;
  flex-direction: column;
  align-items: center;
}

.nle-playhead-cap {
  width: 0;
  height: 0;
  border-left: 5px solid transparent;
  border-right: 5px solid transparent;
  border-top: 6px solid #22d3ee;
}

.nle-playhead-line {
  width: 1.5px;
  flex: 1;
  background: #22d3ee;
}
</style>
