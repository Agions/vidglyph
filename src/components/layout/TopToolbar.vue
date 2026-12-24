<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useExtractionSettingsStore, useSubtitleStore, useProjectStore } from '../../stores'
import { NativeBridge } from '../../services'
import type { NativeOcrStatus } from '../../services/nativeBridge'
import { useWorkspaceVideoImport } from '../../composables/useWorkspaceVideoImport'
import { useNotification } from '../../composables/useNotification'
import { SUPPORTED_LANGUAGES } from '../../core'

const props = defineProps<{ isDetectingRoi?: boolean }>()

const emit = defineEmits<{
  (event: 'startExtraction'): void
  (event: 'cancelExtraction'): void
  (event: 'openSettings'): void
  (event: 'openProjects'): void
  (event: 'openBatch'): void
  (event: 'autoRoi'): void
}>()

const subtitleStore = useSubtitleStore()
const projectStore = useProjectStore()
const extractionSettings = useExtractionSettingsStore()
const notifications = useNotification()
const supportedLanguages = SUPPORTED_LANGUAGES

const fileInputRef = ref<HTMLInputElement | null>(null)
const isDesktop = computed(() => NativeBridge.isDesktopEnv())
const { importVideoFile, importVideoPath } = useWorkspaceVideoImport()
const isDetectingROI = computed(() => props.isDetectingRoi === true)

const nativeStatus = ref<NativeOcrStatus>({ ready: false, detExists: false, recExists: false, modelDir: '' })
const isDownloadingModels = ref(false)
const downloadStatusText = ref('准备中...')

// 4 步工作流动态阶段推导
const hasVideo = computed(() => Boolean(subtitleStore.videoUrl || subtitleStore.videoPoster))
const hasSubtitles = computed(() => subtitleStore.subtitleCount > 0)
const workflowSteps = computed(() => [
  { id: 1, label: '导入', done: hasVideo.value, active: !hasVideo.value },
  { id: 2, label: '框选', done: hasVideo.value && subtitleStore.isRoiActive && hasSubtitles.value, active: hasVideo.value && !subtitleStore.isExtracting && !hasSubtitles.value },
  { id: 3, label: '提取', done: hasSubtitles.value && !subtitleStore.isExtracting, active: subtitleStore.isExtracting },
  { id: 4, label: '校对', done: false, active: hasSubtitles.value && !subtitleStore.isExtracting },
])

async function checkNativeStatus() {
  if (isDesktop.value) {
    try {
      const status = await NativeBridge.checkNativeOcrReady()
      if (status) nativeStatus.value = status
    } catch {
      // ignore
    }
  }
}

onMounted(() => {
  void checkNativeStatus()
})

async function onDownloadNativeModels() {
  if (isDownloadingModels.value) return
  isDownloadingModels.value = true
  downloadStatusText.value = '正在准备...'

  try {
    const updated = await NativeBridge.downloadNativeOcrModels((prog) => {
      if (prog.status === 'downloading') downloadStatusText.value = `下载 ${prog.modelName}...`
      else if (prog.status === 'completed') downloadStatusText.value = `校验 ${prog.modelName}...`
      else if (prog.status === 'error') downloadStatusText.value = '正在重试...'
    })
    nativeStatus.value = updated
    if (updated.ready) {
      notifications.success('本地识别模型已就绪，现在可以离线高速提取字幕')
    }
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    notifications.error('模型下载失败', { detail: msg })
  } finally {
    isDownloadingModels.value = false
  }
}

const hasTimeSpanConstraint = computed(() => {
  const { startTime, endTime } = extractionSettings.options
  return startTime > 0 || (endTime !== null && endTime > 0)
})

const timeSpanLabel = computed(() => {
  const { startTime, endTime } = extractionSettings.options
  return `${startTime}s ~ ${endTime !== null ? `${endTime}s` : '片尾'}`
})

function onLanguageChange(event: Event) {
  const target = event.target as { value?: string } | null
  if (target?.value !== undefined) {
    extractionSettings.update({ language: target.value })
  }
}

function onSampleIntervalChange(event: Event) {
  const target = event.target as { value?: string } | null
  if (target?.value !== undefined) {
    extractionSettings.update({ sampleInterval: Number(target.value) })
  }
}

function onExtractionClick() {
  if (subtitleStore.isExtracting) emit('cancelExtraction')
  else emit('startExtraction')
}

async function onImportClick() {
  if (isDesktop.value) {
    const path = await NativeBridge.openVideoFileDialog()
    if (path) importVideoPath(path)
    return
  }
  fileInputRef.value?.click()
}

function onAutoDetectROI() {
  if (!subtitleStore.videoUrl) return
  emit('autoRoi')
}

function onFileSelected(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) importVideoFile(file)
  target.value = ''
}

defineExpose({ triggerImport: onImportClick })
</script>

<template>
  <header class="nle-topbar">
    <!-- Left: Active Project/Media Capsule + Native Engine Status -->
    <div class="nle-topbar-left">
      <button
        type="button"
        class="nle-project-pill"
        title="当前工程，点击管理工程 (⌘3)"
        @click="emit('openProjects')"
      >
        <span class="nle-pill-dot" :class="{ 'is-ready': hasVideo }"></span>
        <span class="nle-pill-name">{{ subtitleStore.videoFileName || projectStore.currentProjectName || '未命名工程' }}</span>
        <svg class="w-3 h-3 text-slate-500 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      <!-- 4-Step Guided Studio Stepper -->
      <ol class="nle-stepper" aria-label="四步提取工作流">
        <li
          v-for="step in workflowSteps"
          :key="step.id"
          class="nle-step"
          :class="{ 'is-done': step.done, 'is-active': step.active }"
        >
          <span class="nle-step-idx">{{ step.done ? '✓' : step.id }}</span>
          <span class="nle-step-label">{{ step.label }}</span>
        </li>
      </ol>
    </div>

    <!-- Center: Media Import & ROI Controls -->
    <div class="nle-topbar-center">
      <input
        ref="fileInputRef"
        type="file"
        accept="video/*"
        class="hidden"
        @change="onFileSelected"
      />

      <button
        type="button"
        class="nle-btn nle-btn-ghost"
        title="导入本地视频文件 (快捷键: ⌘O / Ctrl+O)"
        @click="onImportClick"
      >
        <svg class="w-3.5 h-3.5 text-cyan-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
        </svg>
        <span>导入视频</span>
      </button>

      <button
        v-if="subtitleStore.videoUrl"
        type="button"
        :disabled="isDetectingROI"
        class="nle-btn nle-btn-ghost"
        title="智能检测画面中的字幕位置并自动框选"
        @click="onAutoDetectROI"
      >
        <svg v-if="!isDetectingROI" class="w-3.5 h-3.5 text-cyan-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z" />
        </svg>
        <svg v-else class="w-3.5 h-3.5 animate-spin text-cyan-400" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
        </svg>
        <span>{{ isDetectingROI ? '识别中...' : '自动框选' }}</span>
      </button>

      <button
        type="button"
        class="nle-btn"
        :class="subtitleStore.isRoiActive ? 'nle-btn-roi-active' : 'nle-btn-ghost'"
        title="显示或隐藏画面上的字幕识别区域框"
        @click="subtitleStore.isRoiActive = !subtitleStore.isRoiActive"
      >
        <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5v4h2V7h2V5H3zm0 10v4h4v-2H5v-2H3zm14 4h4v-4h-2v2h-2v2zm2-14h-4v2h2v2h2V5z" />
        </svg>
        <span>字幕区域</span>
      </button>
    </div>

    <!-- Right: Engine Status, Extraction Config, Mode Toggle, Primary CTA -->
    <div class="nle-topbar-right">
      <!-- Native ONNX Status (Desktop only) -->
      <div v-if="isDesktop" class="hidden xl:flex items-center">
        <div
          v-if="nativeStatus.ready"
          class="nle-onnx-badge is-ready"
          title="本地识别模型已就绪"
        >
          <span class="nle-onnx-dot"></span>
          <span>模型就绪</span>
        </div>
        <button
          v-else-if="!isDownloadingModels"
          type="button"
          class="nle-onnx-badge is-download"
          title="点击下载本地 PP-OCRv4 识别模型（约 15MB）"
          @click="onDownloadNativeModels"
        >
          <span>下载模型</span>
        </button>
        <div v-else class="nle-onnx-badge is-loading">
          <span>{{ downloadStatusText }}</span>
        </div>
      </div>

      <!-- Compact Config Strip -->
      <div class="nle-config-strip">
        <select
          :value="extractionSettings.options.language"
          class="nle-select"
          title="OCR 识别模型主语言"
          @change="onLanguageChange"
        >
          <option
            v-for="lang in supportedLanguages"
            :key="lang.value"
            :value="lang.value"
          >
            {{ lang.label }}
          </option>
        </select>

        <span class="nle-divider"></span>

        <select
          :value="extractionSettings.options.sampleInterval"
          class="nle-select font-mono"
          title="抽帧采样间隔频率"
          @change="onSampleIntervalChange"
        >
          <option :value="0.5">0.5s</option>
          <option :value="1.0">1.0s</option>
          <option :value="2.0">2.0s</option>
          <option :value="3.0">3.0s</option>
        </select>

        <button
          v-if="hasTimeSpanConstraint"
          type="button"
          class="nle-timespan-tag"
          title="已设置局部时间范围，点击修改"
          @click="emit('openSettings')"
        >
          {{ timeSpanLabel }}
        </button>
      </div>

      <!-- Mode Segmented Toggle -->
      <div class="nle-segmented" role="group" aria-label="识别方式">
        <button
          type="button"
          class="nle-seg-btn"
          :class="{ 'is-active': subtitleStore.ocrMode === 'local' }"
          title="使用本地离线引擎识别字幕，视频不会离开你的设备"
          @click="subtitleStore.ocrMode = 'local'"
        >
          本地识别
        </button>
        <button
          type="button"
          class="nle-seg-btn"
          :class="{ 'is-active is-cloud': subtitleStore.ocrMode === 'cloud' }"
          title="使用云端视觉模型识别复杂字体与背景（需配置 API Key）"
          @click="subtitleStore.ocrMode = 'cloud'"
        >
          云端识别
        </button>
      </div>

      <!-- Primary Extract CTA -->
      <button
        type="button"
        :disabled="!subtitleStore.videoUrl"
        class="nle-cta"
        :class="{ 'is-extracting': subtitleStore.isExtracting }"
        title="开始/停止视频硬字幕提取 (快捷键: ⌘E / Ctrl+E)"
        @click="onExtractionClick"
      >
        <svg v-if="!subtitleStore.isExtracting" class="w-3.5 h-3.5 fill-current" viewBox="0 0 24 24">
          <path d="M8 5v14l11-7z" />
        </svg>
        <svg v-else class="w-3.5 h-3.5 animate-spin" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
        </svg>
        <span>{{ subtitleStore.isExtracting ? `停止 [${subtitleStore.progressPercent}%]` : '开始提取' }}</span>
      </button>
    </div>
  </header>
</template>

<style lang="scss" scoped>
.nle-topbar {
  height: 54px;
  flex-shrink: 0;
  padding: 0 14px;
  background: rgba(15, 18, 26, 0.88);
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
  backdrop-filter: blur(16px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  user-select: none;
  z-index: 40;
  --wails-draggable: drag;
}

.nle-topbar-left,
.nle-topbar-center,
.nle-topbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
  --wails-draggable: no-drag;
}

.nle-project-pill {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 6px;
  background: $bg-elevated;
  border: 1px solid $border;
  color: $text-primary;
  font-size: 11px;
  font-family: $font-mono;
  cursor: pointer;
  transition: border-color $duration-fast ease;

  &:hover {
    border-color: $primary;
  }
}

.nle-pill-dot {
  width: 6px;
  height: 6px;
  border-radius: 9999px;
  background: $text-muted;

  &.is-ready {
    background: $secondary;
  }
}

.nle-pill-name {
  max-width: 150px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.nle-stepper {
  display: none;
  align-items: center;
  gap: 4px;
  padding: 3px 8px;
  border-radius: 6px;
  background: $bg-base;
  border: 1px solid $border;
  list-style: none;

  @media (min-width: 1200px) {
    display: flex;
  }
}

.nle-step {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11px;
  color: $text-muted;

  &.is-done {
    color: $secondary;
  }

  &.is-active {
    color: $text-primary;
    background: $bg-elevated;
    border: 1px solid $border-light;
  }
}

.nle-step-idx {
  font-family: $font-mono;
  font-size: 10px;
  font-weight: 700;
}

.nle-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 10px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background $duration-fast ease, border-color $duration-fast ease, color $duration-fast ease;

  &:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  &:active:not(:disabled) {
    transform: scale(0.97);
  }
}

.nle-btn-ghost {
  background: $bg-elevated;
  border: 1px solid $border;
  color: $text-secondary;

  &:hover:not(:disabled) {
    background: $bg-overlay;
    border-color: $border-light;
    color: $text-primary;
  }
}

.nle-btn-roi-active {
  background: linear-gradient(180deg, rgba(56, 189, 248, 0.18) 0%, rgba(56, 189, 248, 0.1) 100%);
  border: 1px solid rgba(56, 189, 248, 0.45);
  color: #7dd3fc;
  box-shadow: 0 0 14px rgba(56, 189, 248, 0.14);
}

.nle-onnx-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px;
  border-radius: 6px;
  font-size: 10px;
  font-family: $font-mono;
  border: 1px solid $border;

  &.is-ready {
    background: rgba(16, 185, 129, 0.1);
    border-color: rgba(16, 185, 129, 0.35);
    color: #34d399;
  }

  &.is-download {
    background: rgba(6, 182, 212, 0.12);
    border-color: rgba(6, 182, 212, 0.4);
    color: #22d3ee;
    cursor: pointer;
  }

  &.is-loading {
    background: $bg-elevated;
    color: #22d3ee;
  }
}

.nle-onnx-dot {
  width: 6px;
  height: 6px;
  border-radius: 9999px;
  background: $secondary;
}

.nle-config-strip {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: 6px;
  background: $bg-base;
  border: 1px solid $border;
}

.nle-select {
  background: transparent;
  border: none;
  color: $text-secondary;
  font-size: 11px;
  cursor: pointer;
  outline: none;

  option {
    background: $bg-surface;
    color: $text-primary;
  }
}

.nle-divider {
  width: 1px;
  height: 12px;
  background: $border;
}

.nle-timespan-tag {
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.35);
  color: #34d399;
  font-size: 10px;
  font-family: $font-mono;
  cursor: pointer;
}

.nle-segmented {
  display: flex;
  align-items: center;
  padding: 2px;
  border-radius: 6px;
  background: $bg-base;
  border: 1px solid $border;
}

.nle-seg-btn {
  padding: 3px 8px;
  border-radius: 4px;
  border: none;
  background: transparent;
  color: $text-muted;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  transition: background $duration-fast ease, color $duration-fast ease;

  &.is-active {
    background: $bg-elevated;
    color: #22d3ee;
  }

  &.is-active.is-cloud {
    color: #a5b4fc;
  }
}

.nle-cta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border-radius: 6px;
  border: 1px solid rgba(6, 182, 212, 0.6);
  background: #0891b2;
  color: #ffffff;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background $duration-fast ease, opacity $duration-fast ease;

  &:hover:not(:disabled) {
    background: #06b6d4;
  }

  &:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  &:active:not(:disabled) {
    transform: scale(0.97);
  }

  &.is-extracting {
    background: #e11d48;
    border-color: rgba(244, 63, 94, 0.6);

    &:hover {
      background: #f43f5e;
    }
  }
}
</style>
