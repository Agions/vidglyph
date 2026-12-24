<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import LeftNavRail, { type NavSection } from './components/layout/LeftNavRail.vue'
import TopToolbar from './components/layout/TopToolbar.vue'
import VideoPlayer from './components/video/VideoPlayer.vue'
import WaveformTimeline from './components/video/WaveformTimeline.vue'
import SubtitleTimelineList from './components/subtitle/SubtitleTimelineList.vue'
import SettingsModal from './components/layout/SettingsModal.vue'
import UpdateModal from './components/layout/UpdateModal.vue'
import ProjectModal from './components/project/ProjectModal.vue'
import BatchWorkspaceModal from './components/batch/BatchWorkspaceModal.vue'
import Toast from './components/common/toast.vue'
import ConfirmDialog from './components/common/ConfirmDialog.vue'
import ShortcutCheatsheetModal from './components/common/ShortcutCheatsheetModal.vue'
import { useProjectStore, useSubtitleStore } from './stores'
import { useWorkspaceController } from './composables/useWorkspaceController'
import { useWorkspaceVideoImport } from './composables/useWorkspaceVideoImport'
import { useAutoRoi } from './composables/useAutoRoi'
import { useNotification } from './composables/useNotification'
import { NativeBridge } from './services'
import { Events } from '@wailsio/runtime'
import { SubtitleExporter } from './utils/SubtitleExporter'

const subtitleStore = useSubtitleStore()
const projectStore = useProjectStore()
const videoPlayerRef = ref<InstanceType<typeof VideoPlayer> | null>(null)
const topToolbarRef = ref<InstanceType<typeof TopToolbar> | null>(null)
const notifications = useNotification()
const activePage = ref<NavSection>('workspace')
const isShortcutsOpen = ref(false)
const { importVideoPath } = useWorkspaceVideoImport()
const unlistenFns: Array<() => void> = []
let autoSaveTimer: ReturnType<typeof setTimeout> | null = null

// 当已关联 SQLite 工程且未处于提取中时，防抖静默自动保存字幕草稿
watch(
  () => [subtitleStore.subtitles, subtitleStore.isExtracting, projectStore.currentProjectId] as const,
  ([, extracting, projectId]) => {
    if (autoSaveTimer) clearTimeout(autoSaveTimer)
    if (!projectId || extracting) return
    autoSaveTimer = setTimeout(() => {
      void projectStore.saveCurrentProject().catch(() => {
        // 静默草稿保存失败不打断用户编辑
      })
    }, 2500)
  },
  { deep: true },
)

const {
  isUpdateOpen,
  currentUpdateInfo,
  startExtraction,
  cancelExtraction,
  handleUpdateFound,
} = useWorkspaceController()
const { isDetecting, detect } = useAutoRoi()

const activeNavSection = computed<NavSection>(() => activePage.value)

function handleNavSelect(section: NavSection) {
  activePage.value = section
}

function handleStartExtraction() {
  void startExtraction(videoPlayerRef.value?.getVideoElement() ?? null, subtitleStore.roi)
}

/** 自动定位字幕选区：原生检测优先，失败时回退本地像素分析 */
async function handleAutoRoi() {
  const outcome = await detect({
    videoElement: videoPlayerRef.value?.getVideoElement() ?? null,
    videoPath: subtitleStore.videoPath,
    timestamp: subtitleStore.currentTime,
  })
  if (!outcome) return

  subtitleStore.setROI(outcome.roi)
  subtitleStore.isRoiActive = true
  const source = outcome.source === 'native' ? '原生检测' : '本地分析'
  notifications.success(
    `已定位字幕区域（${source}），置信度 ${Math.round(outcome.confidence * 100)}%`,
  )
}

async function handleSaveProject() {
  if (!subtitleStore.videoPath && !subtitleStore.videoUrl) {
    activePage.value = 'projects'
    return
  }
  try {
    const id = await projectStore.saveCurrentProject()
    if (id) {
      notifications.success(`已保存工程「${projectStore.currentProjectName}」`)
    }
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    notifications.error('保存工程失败', { detail: msg })
  }
}

async function handleQuickExport() {
  if (subtitleStore.subtitleCount === 0) {
    notifications.info('暂无可导出的字幕，请先执行提取')
    return
  }
  try {
    const baseName = subtitleStore.videoFileName
      ? subtitleStore.videoFileName.replace(/\.[^/.]+$/, '')
      : 'vidglyph_subtitles'
    const content = SubtitleExporter.exportToString(subtitleStore.subtitles, 'srt')
    const saved = await NativeBridge.saveSubtitlesDialog(content, `${baseName}.srt`, 'srt')
    if (saved) {
      notifications.success(`已导出 SRT 字幕至 ${saved}`)
    }
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    notifications.error('导出字幕失败', { detail: msg })
  }
}

function handleNativeMenuAction(action: string) {
  switch (action) {
    case 'import':
      activePage.value = 'workspace'
      topToolbarRef.value?.triggerImport()
      break
    case 'save-project':
      void handleSaveProject()
      break
    case 'toggle-extract':
      activePage.value = 'workspace'
      if (subtitleStore.isExtracting) cancelExtraction()
      else handleStartExtraction()
      break
    case 'export':
      void handleQuickExport()
      break
    case 'settings':
    case 'nav-settings':
      activePage.value = 'settings'
      break
    case 'nav-workspace':
      activePage.value = 'workspace'
      break
    case 'nav-batch':
      activePage.value = 'batch'
      break
    case 'nav-projects':
      activePage.value = 'projects'
      break
    case 'shortcuts':
      isShortcutsOpen.value = !isShortcutsOpen.value
      break
    case 'about':
      notifications.info('VidGlyph · 字映 v0.0.2 — 本地优先的视频硬字幕光学解析与精编工坊')
      break
  }
}

/** 全局剪辑台快捷键 */
function onGlobalKeydown(e: KeyboardEvent) {
  const target = e.target as HTMLElement | null
  const isEditing =
    target?.tagName === 'INPUT' ||
    target?.tagName === 'TEXTAREA' ||
    target?.tagName === 'SELECT' ||
    target?.isContentEditable
  const mod = e.metaKey || e.ctrlKey
  const key = e.key.toLowerCase()

  if (mod && key === 'o') {
    e.preventDefault()
    activePage.value = 'workspace'
    topToolbarRef.value?.triggerImport()
    return
  }

  if (mod && key === 's') {
    e.preventDefault()
    void handleSaveProject()
    return
  }

  if (mod && e.shiftKey && key === 'e') {
    e.preventDefault()
    void handleQuickExport()
    return
  }

  if (mod && key === 'e') {
    e.preventDefault()
    if (subtitleStore.isExtracting) cancelExtraction()
    else handleStartExtraction()
    return
  }

  if (mod && key === ',') {
    e.preventDefault()
    activePage.value = 'settings'
    return
  }

  if (mod && e.key === '/') {
    e.preventDefault()
    isShortcutsOpen.value = !isShortcutsOpen.value
    return
  }

  if (mod && ['1', '2', '3', '4'].includes(e.key)) {
    e.preventDefault()
    const map: Record<string, NavSection> = {
      '1': 'workspace',
      '2': 'batch',
      '3': 'projects',
      '4': 'settings',
    }
    const next = map[e.key]
    if (next) activePage.value = next
    return
  }

  if (e.key === 'Escape' && isShortcutsOpen.value) {
    e.preventDefault()
    isShortcutsOpen.value = false
    return
  }

  if (isEditing) return

  if (mod && key === 'z') {
    e.preventDefault()
    if (e.shiftKey) {
      if (subtitleStore.redo()) notifications.info('已重做上一步字幕编辑')
    } else {
      if (subtitleStore.undo()) notifications.info('已撤销上一步字幕编辑')
    }
    return
  }

  if (activePage.value !== 'workspace' || !(subtitleStore.videoUrl || subtitleStore.videoPoster)) {
    return
  }

  if (e.code === 'Space') {
    e.preventDefault()
    videoPlayerRef.value?.togglePlay()
    return
  }

  const videoEl = videoPlayerRef.value?.getVideoElement() ?? null
  if (key === 'k') {
    e.preventDefault()
    if (videoEl) videoEl.pause()
    return
  }
  if (key === 'j' && videoEl) {
    e.preventDefault()
    videoEl.playbackRate = Math.max(0.5, Number((videoEl.playbackRate - 0.25).toFixed(2)))
    notifications.info(`播放倍速 ${videoEl.playbackRate}x`, 1200)
    return
  }
  if (key === 'l' && videoEl) {
    e.preventDefault()
    videoEl.playbackRate = Math.min(2.5, Number((videoEl.playbackRate + 0.25).toFixed(2)))
    if (videoEl.paused) void videoEl.play()
    notifications.info(`播放倍速 ${videoEl.playbackRate}x`, 1200)
    return
  }
  if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
    e.preventDefault()
    const step = e.shiftKey ? 0.1 : 1.0
    const delta = e.key === 'ArrowRight' ? step : -step
    const duration = subtitleStore.videoDuration || Number.POSITIVE_INFINITY
    const nextTime = Math.min(duration, Math.max(0, subtitleStore.currentTime + delta))
    subtitleStore.currentTime = Number(nextTime.toFixed(2))
  }
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalKeydown)
  if (NativeBridge.isDesktopEnv()) {
    unlistenFns.push(
      Events.On('vidglyph://menu-action', (event: { data?: Array<{ action?: string }> | { action?: string } }) => {
        const raw = Array.isArray(event?.data) ? event.data[0] : event?.data
        if (raw?.action) handleNativeMenuAction(raw.action)
      }),
    )
    unlistenFns.push(
      Events.On('vidglyph://files-dropped', (event: { data?: Array<{ files?: string[] }> | { files?: string[] } }) => {
        const raw = Array.isArray(event?.data) ? event.data[0] : event?.data
        const first = raw?.files?.[0]
        if (first) {
          activePage.value = 'workspace'
          importVideoPath(first)
        }
      }),
    )
  }
})

onUnmounted(() => {
  if (autoSaveTimer) clearTimeout(autoSaveTimer)
  window.removeEventListener('keydown', onGlobalKeydown)
  while (unlistenFns.length > 0) {
    unlistenFns.pop()?.()
  }
})
</script>

<template>
  <div class="vidglyph-studio-shell">
    <!-- 左侧精简导航栏 -->
    <LeftNavRail
      :active-section="activeNavSection"
      @select="handleNavSelect"
      @open-shortcuts="isShortcutsOpen = true"
    />

    <!-- 右侧主工作区列 -->
    <div class="vidglyph-studio-body">
      <template v-if="activePage === 'workspace'">
        <TopToolbar
          ref="topToolbarRef"
          :is-detecting-roi="isDetecting"
          @start-extraction="handleStartExtraction"
          @cancel-extraction="cancelExtraction"
          @open-settings="activePage = 'settings'"
          @open-projects="activePage = 'projects'"
          @open-batch="activePage = 'batch'"
          @auto-roi="handleAutoRoi"
        />
      </template>

      <main
        v-show="activePage === 'workspace'"
        class="workspace-main"
        aria-label="字幕提取工作台"
      >
        <!-- 上部三区核心：中央视频预览 + 右侧字幕检查器 -->
        <div class="workspace-upper">
          <section class="workspace-preview" aria-label="视频预览与区域选择">
            <VideoPlayer ref="videoPlayerRef" />
          </section>
          <aside class="workspace-results" aria-label="字幕识别结果">
            <SubtitleTimelineList @open-settings="activePage = 'settings'" />
          </aside>
        </div>

        <!-- 底部贯穿式多轨波形与字幕块时间轴 -->
        <section class="workspace-timeline-dock" aria-label="多轨音频波形与字幕时间轴">
          <WaveformTimeline />
        </section>
      </main>

      <Transition name="vg-view" mode="out-in">
        <BatchWorkspaceModal
          v-if="activePage === 'batch'"
          key="batch"
          :is-open="true"
          :as-page="true"
          @close="activePage = 'workspace'"
        />
        <ProjectModal
          v-else-if="activePage === 'projects'"
          key="projects"
          :is-open="true"
          :as-page="true"
          @close="activePage = 'workspace'"
        />
        <SettingsModal
          v-else-if="activePage === 'settings'"
          key="settings"
          :is-open="true"
          :as-page="true"
          @close="activePage = 'workspace'"
          @update-found="handleUpdateFound"
        />
      </Transition>
    </div>

    <UpdateModal
      :is-open="isUpdateOpen"
      :update-info="currentUpdateInfo"
      @close="isUpdateOpen = false"
    />
    <ShortcutCheatsheetModal
      :is-open="isShortcutsOpen"
      @close="isShortcutsOpen = false"
    />
    <ConfirmDialog />
    <Toast />
  </div>
</template>

<style lang="scss">
@import 'assets/styles/global.scss';

.vidglyph-studio-shell {
  width: 100vw;
  height: 100vh;
  display: flex;
  flex-direction: row;
  background: radial-gradient(circle at 18% 0%, rgba(56, 189, 248, 0.06) 0%, transparent 45%),
              radial-gradient(circle at 88% 100%, rgba(129, 140, 248, 0.05) 0%, transparent 45%),
              $bg-base;
  color: $text-primary;
  overflow: hidden;
}

.vidglyph-studio-body {
  flex: 1;
  min-width: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.workspace-main {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 10px 12px 12px;
  background: transparent;
  overflow: hidden;
}

.workspace-upper {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(360px, 420px);
  gap: 10px;
  overflow: hidden;
}

.workspace-preview,
.workspace-results {
  min-width: 0;
  min-height: 0;
  border-radius: 12px;
  box-shadow: 0 8px 28px rgba(0, 0, 0, 0.35), inset 0 1px 0 rgba(255, 255, 255, 0.04);
}

.workspace-timeline-dock {
  flex-shrink: 0;
  background: linear-gradient(180deg, rgba(20, 24, 34, 0.96) 0%, rgba(14, 16, 23, 0.98) 100%);
  border: 1px solid rgba(255, 255, 255, 0.07);
  border-radius: 12px;
  padding: 10px 14px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.32), inset 0 1px 0 rgba(255, 255, 255, 0.05);
}

@media (max-width: 960px) {
  .workspace-main {
    overflow: auto;
  }
  .workspace-upper {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: minmax(300px, 1fr) minmax(260px, 40vh);
  }
}

@media (max-width: 560px) {
  .workspace-main {
    padding: 6px;
    gap: 6px;
  }
}
</style>
