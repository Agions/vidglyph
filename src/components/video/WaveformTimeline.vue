<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NativeBridge } from '@/services/nativeBridge'
import { useSubtitleStore } from '@/stores'
import { formatTimecode } from '@/utils/subtitle-format'
import { getConfidenceLevel } from '@/utils/confidence'

const subtitleStore = useSubtitleStore()
const timelineRef = ref<HTMLDivElement | null>(null)
const hoveredSubtitle = ref<string | null>(null)

const duration = computed(() => Math.max(1, subtitleStore.videoDuration || 100))
const currentTime = computed(() => subtitleStore.currentTime || 0)

const playheadPercent = computed(() => {
  return Math.min(100, Math.max(0, (currentTime.value / duration.value) * 100))
})

const rulerTicks = computed(() => {
  const fractions = [0, 0.25, 0.5, 0.75, 1]
  return fractions.map((f) => ({
    percent: f * 100,
    label: formatTimecode(f * duration.value * 1000).split('.')[0],
  }))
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
      audioPeaks.value = await NativeBridge.extractAudioWaveform(path, 140)
    } catch {
      audioPeaks.value = []
    }
  },
  { immediate: true },
)

const waveformBars = computed(() => {
  const count = 140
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
  const width = Math.max(0.8, ((endSec - startSec) / duration.value) * 100)

  return {
    left: `${Math.min(99.5, Math.max(0, left))}%`,
    width: `${Math.min(100 - left, width)}%`,
  }
}

function getBlockClass(startTimeMs: number, endTimeMs: number, confidence: number) {
  const isCurrent = currentTime.value * 1000 >= startTimeMs && currentTime.value * 1000 <= endTimeMs
  const level = getConfidenceLevel(confidence)

  if (isCurrent) {
    return 'nle-cue-block is-current'
  }
  if (level === 'low') {
    return 'nle-cue-block is-low'
  }
  return 'nle-cue-block is-normal'
}

function onTimelineClick(event: MouseEvent) {
  if (!timelineRef.value || duration.value <= 0) return
  const rect = timelineRef.value.getBoundingClientRect()
  const clickX = Math.max(0, Math.min(rect.width, event.clientX - rect.left))
  const targetTime = (clickX / rect.width) * duration.value
  subtitleStore.currentTime = Number(targetTime.toFixed(2))
}

function onSelectSubtitle(startTimeMs: number) {
  subtitleStore.currentTime = Number((startTimeMs / 1000).toFixed(2))
}

function onTimelineWheel(event: WheelEvent) {
  if (duration.value <= 0) return
  event.preventDefault()
  const delta = event.deltaY > 0 ? 0.5 : -0.5
  const nextTime = Math.min(duration.value, Math.max(0, subtitleStore.currentTime + delta))
  subtitleStore.currentTime = Number(nextTime.toFixed(2))
}
</script>

<template>
  <div class="nle-timeline-container select-none">
    <!-- Header Info Strip -->
    <div class="nle-timeline-meta">
      <div class="nle-meta-left">
        <span class="nle-meta-dot"></span>
        <span class="nle-meta-title">多轨时间轴</span>
        <span class="nle-meta-sep">|</span>
        <span class="nle-meta-count">{{ subtitleStore.subtitles.length }} 轨字幕</span>
      </div>

      <span v-if="hoveredSubtitle" class="nle-hover-preview">
        {{ hoveredSubtitle }}
      </span>

      <span class="nle-meta-timecode">
        <span class="text-cyan-400 font-semibold">{{ formatTimecode(currentTime * 1000) }}</span>
        <span class="text-slate-600 mx-1">/</span>
        <span>{{ formatTimecode(duration * 1000) }}</span>
      </span>
    </div>

    <!-- Dual-Track NLE Grid -->
    <div class="nle-tracks-shell">
      <!-- Track Labels Column -->
      <div class="nle-track-labels">
        <div class="nle-track-label-spacer"></div>
        <div class="nle-track-label">
          <span class="nle-track-tag is-audio">A1</span>
          <span>Audio</span>
        </div>
        <div class="nle-track-label">
          <span class="nle-track-tag is-sub">S1</span>
          <span>字幕轨</span>
        </div>
      </div>

      <!-- Interactive Tracks Area -->
      <div
        ref="timelineRef"
        class="nle-tracks-canvas"
        @click="onTimelineClick"
        @wheel.prevent="onTimelineWheel"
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
            :class="getBlockClass(sub.startTime, sub.endTime, sub.confidence)"
            :title="`[${formatTimecode(sub.startTime)}] (${Math.round(sub.confidence * 100)}%) ${sub.text}`"
            @mouseenter="hoveredSubtitle = sub.text"
            @mouseleave="hoveredSubtitle = null"
            @click.stop="onSelectSubtitle(sub.startTime)"
          >
            <span class="truncate pointer-events-none">{{ sub.text }}</span>
          </div>
        </div>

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
  font-size: 11px;
  font-family: $font-mono;
  color: $text-muted;
}

.nle-meta-left {
  display: flex;
  align-items: center;
  gap: 6px;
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

.nle-tracks-canvas {
  position: relative;
  flex: 1;
  min-width: 0;
  background: #0a0c12;
  cursor: pointer;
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
  transition: background $duration-fast ease;

  &.is-played {
    background: linear-gradient(180deg, #38bdf8, #818cf8);
  }
}

.nle-cue-block {
  position: absolute;
  top: 4px;
  bottom: 4px;
  border-radius: 4px;
  padding: 0 6px;
  display: flex;
  align-items: center;
  font-size: 10px;
  color: $text-primary;
  cursor: pointer;
  transition: border-color $duration-fast ease, background $duration-fast ease;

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
