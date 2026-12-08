<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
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
import { useSubtitleStore } from './stores'
import { useWorkspaceController } from './composables/useWorkspaceController'
import { useAutoRoi } from './composables/useAutoRoi'
import { useNotification } from './composables/useNotification'

const subtitleStore = useSubtitleStore()
const videoPlayerRef = ref<InstanceType<typeof VideoPlayer> | null>(null)
const topToolbarRef = ref<InstanceType<typeof TopToolbar> | null>(null)
const notifications = useNotification()
const isProjectsOpen = ref(false)
const isBatchOpen = ref(false)

const {
  isSettingsOpen,
  isUpdateOpen,
  currentUpdateInfo,
  startExtraction,
  cancelExtraction,
  handleUpdateFound,
} = useWorkspaceController()
const { isDetecting, detect } = useAutoRoi()

const activeNavSection = computed<NavSection>(() => {
  if (isSettingsOpen.value) return 'settings'
  if (isBatchOpen.value) return 'batch'
  if (isProjectsOpen.value) return 'projects'
  return 'workspace'
})

function handleNavSelect(section: NavSection) {
  if (section === 'workspace') {
    isProjectsOpen.value = false
    isBatchOpen.value = false
    isSettingsOpen.value = false
  } else if (section === 'batch') {
    isBatchOpen.value = true
  } else if (section === 'projects') {
    isProjectsOpen.value = true
  } else if (section === 'settings') {
    isSettingsOpen.value = true
  }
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

/** 全局剪辑台快捷键：Cmd/Ctrl+O 导入，Cmd/Ctrl+E 开始/停止提取，Space 播放/暂停 */
function onGlobalKeydown(e: KeyboardEvent) {
  const target = e.target as HTMLElement | null
  const isEditing =
    target?.tagName === 'INPUT' ||
    target?.tagName === 'TEXTAREA' ||
    target?.tagName === 'SELECT' ||
    target?.isContentEditable

  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'o') {
    e.preventDefault()
    topToolbarRef.value?.triggerImport()
    return
  }

  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'e') {
    e.preventDefault()
    if (subtitleStore.isExtracting) cancelExtraction()
    else handleStartExtraction()
    return
  }

  if (isEditing) return

  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'z') {
    e.preventDefault()
    if (e.shiftKey) {
      if (subtitleStore.redo()) notifications.info('已重做上一步字幕编辑')
    } else {
      if (subtitleStore.undo()) notifications.info('已撤销上一步字幕编辑')
    }
    return
  }

  if (e.code === 'Space' && (subtitleStore.videoUrl || subtitleStore.videoPoster)) {
    e.preventDefault()
    videoPlayerRef.value?.togglePlay()
  }
}

onMounted(() => window.addEventListener('keydown', onGlobalKeydown))
onUnmounted(() => window.removeEventListener('keydown', onGlobalKeydown))
</script>

<template>
  <div class="vidglyph-studio-shell">
    <!-- 左侧精简导航栏 -->
    <LeftNavRail
      :active-section="activeNavSection"
      @select="handleNavSelect"
    />

    <!-- 右侧主工作区列 -->
    <div class="vidglyph-studio-body">
      <TopToolbar
        ref="topToolbarRef"
        :is-detecting-roi="isDetecting"
        @start-extraction="handleStartExtraction"
        @cancel-extraction="cancelExtraction"
        @open-settings="isSettingsOpen = true"
        @open-projects="isProjectsOpen = true"
        @open-batch="isBatchOpen = true"
        @auto-roi="handleAutoRoi"
      />

      <main class="workspace-main" aria-label="字幕提取工作台">
        <!-- 上部三区核心：中央视频预览 + 右侧字幕检查器 -->
        <div class="workspace-upper">
          <section class="workspace-preview" aria-label="视频预览与区域选择">
            <VideoPlayer ref="videoPlayerRef" />
          </section>
          <aside class="workspace-results" aria-label="字幕识别结果">
            <SubtitleTimelineList @open-settings="isSettingsOpen = true" />
          </aside>
        </div>

        <!-- 底部贯穿式多轨波形与字幕块时间轴 -->
        <section class="workspace-timeline-dock" aria-label="多轨音频波形与字幕时间轴">
          <WaveformTimeline />
        </section>
      </main>
    </div>

    <SettingsModal
      :is-open="isSettingsOpen"
      @close="isSettingsOpen = false"
      @update-found="handleUpdateFound"
    />
    <ProjectModal
      :is-open="isProjectsOpen"
      @close="isProjectsOpen = false"
    />
    <BatchWorkspaceModal
      :is-open="isBatchOpen"
      @close="isBatchOpen = false"
    />
    <UpdateModal
      :is-open="isUpdateOpen"
      :update-info="currentUpdateInfo"
      @close="isUpdateOpen = false"
    />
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
