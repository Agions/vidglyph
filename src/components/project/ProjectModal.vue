<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useProjectStore, useSubtitleStore } from '@/stores'
import { useNotification } from '@/composables/useNotification'
import { useConfirm } from '@/composables/useConfirm'
import { NativeBridge } from '@/services'
import { formatTimecode } from '@/utils/subtitle-format'

const props = defineProps<{
  isOpen: boolean
  asPage?: boolean
}>()

const emit = defineEmits<{
  (event: 'close'): void
}>()

const projectStore = useProjectStore()
const subtitleStore = useSubtitleStore()
const notifications = useNotification()
const { confirm } = useConfirm()

const newProjectName = ref('')
const searchQuery = ref('')

const filteredProjects = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return projectStore.projectsList
  return projectStore.projectsList.filter(
    (p) => p.name.toLowerCase().includes(q) || p.videoPath.toLowerCase().includes(q),
  )
})

watch(
  () => props.isOpen,
  (val) => {
    if (val) {
      newProjectName.value = subtitleStore.videoFileName
        ? `${subtitleStore.videoFileName.replace(/\.[^/.]+$/, '')}_字幕工程`
        : ''
      searchQuery.value = ''
      void projectStore.refreshProjectsList()
    }
  },
  { immediate: true },
)

async function onSaveCurrent() {
  try {
    const id = await projectStore.saveCurrentProject(newProjectName.value)
    if (id) {
      notifications.success(`工程 [${projectStore.currentProjectName}] 已保存到本地工程库`)
    }
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    notifications.error(`保存失败：${msg}`)
  }
}

async function onLoadProject(projectId: string) {
  try {
    await projectStore.loadProject(projectId)
    notifications.success(`已载入工程 [${projectStore.currentProjectName}]`)
    emit('close')
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    notifications.error(`载入失败：${msg}`)
  }
}

async function onDeleteProject(projectId: string, name: string) {
  const accepted = await confirm({
    title: '删除工程确认',
    message: `确定要删除工程「${name}」及其全部字幕记录吗？此操作无法撤销。`,
    confirmText: '确认删除',
    cancelText: '取消',
    variant: 'danger',
  })
  if (!accepted) return
  try {
    await projectStore.deleteProject(projectId)
    notifications.info(`已删除工程 [${name}]`)
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    notifications.error('删除工程失败', { detail: msg })
  }
}

async function onExportBundle(projectId: string, defaultName: string) {
  try {
    const defaultFile = `${defaultName.replace(/\s+/g, '_')}.vidglyph`
    const path = await NativeBridge.saveSubtitlesDialog('', defaultFile, 'vidglyph')
    if (!path) return
    await projectStore.exportBundle(path, projectId)
    notifications.success(`已导出工程包至: ${path}`)
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    notifications.error(`导出失败：${msg}`)
  }
}

function onBackdropClick(e: MouseEvent) {
  if (!props.asPage && e.target === e.currentTarget) emit('close')
}

function onKeydown(e: KeyboardEvent) {
  if (!props.asPage && e.key === 'Escape') emit('close')
}
</script>

<template>
  <div
    v-if="isOpen"
    :class="asPage ? 'vg-project-page' : 'vg-modal-backdrop'"
    :role="asPage ? undefined : 'dialog'"
    :aria-modal="asPage ? undefined : 'true'"
    aria-labelledby="project-modal-title"
    @click="onBackdropClick"
    @keydown="onKeydown"
  >
    <div class="vg-project-shell" :class="{ 'is-page': asPage }" @click.stop>
      <!-- Header -->
      <header class="vg-modal-head">
        <div class="vg-head-title-group">
          <div class="vg-head-icon is-emerald">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
            </svg>
          </div>
          <div>
            <h2 id="project-modal-title" class="vg-head-title">工程管理</h2>
            <p class="vg-head-sub">保存工程快照，支持导出 .vidglyph 工程包跨设备继续编辑</p>
          </div>
        </div>

        <button
          v-if="!asPage"
          type="button"
          class="vg-close-btn"
          title="关闭"
          @click="emit('close')"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </header>

      <!-- Save & Search Bar -->
      <div class="vg-action-deck">
        <div class="vg-save-group">
          <input
            v-model="newProjectName"
            type="text"
            placeholder="输入当前工作区工程名称..."
            class="vg-input"
          />
          <button
            type="button"
            :disabled="projectStore.isSaving || (!subtitleStore.videoPath && !subtitleStore.videoUrl)"
            class="vg-btn vg-btn-emerald"
            @click="onSaveCurrent"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7H5a2 2 0 00-2 2v9a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-3m-1 4l-3 3m0 0l-3-3m3 3V4" />
            </svg>
            <span>{{ projectStore.isSaving ? '保存中...' : '保存当前工作区' }}</span>
          </button>
        </div>

        <div class="vg-search-box">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M10.5 18a7.5 7.5 0 100-15 7.5 7.5 0 000 15z" />
          </svg>
          <input
            v-model="searchQuery"
            type="text"
            placeholder="筛选工程名或路径..."
            class="vg-search-input"
          />
        </div>
      </div>

      <!-- Project Cards Grid -->
      <div class="vg-project-body">
        <div v-if="projectStore.isLoading" class="vg-loading-state">
          正在读取本地工程库...
        </div>

        <div v-else-if="filteredProjects.length === 0" class="vg-empty-state">
          <div class="vg-empty-emblem is-emerald">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.6" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
            </svg>
          </div>
          <p class="vg-empty-title">
            {{ searchQuery ? '未找到匹配的工程记录' : '工程库暂无已保存项目' }}
          </p>
          <p class="vg-empty-sub">
            {{ searchQuery ? '尝试更换关键词或清空搜索' : '在工作台导入视频并框选字幕区域后，可在此保存工程进度' }}
          </p>
        </div>

        <div v-else class="vg-project-grid">
          <article
            v-for="p in filteredProjects"
            :key="p.id"
            class="vg-project-card"
            :class="{ 'is-current': projectStore.currentProjectId === p.id }"
          >
            <div class="vg-card-top">
              <div class="vg-card-title-row">
                <h3 class="vg-card-title" :title="p.name">{{ p.name }}</h3>
                <span v-if="projectStore.currentProjectId === p.id" class="vg-current-pill">
                  当前工程
                </span>
              </div>
              <p class="vg-card-path" :title="p.videoPath">{{ p.videoPath }}</p>
            </div>

            <div class="vg-meta-pills">
              <span class="vg-meta-pill">{{ formatTimecode(p.durationMs) }}</span>
              <span class="vg-meta-pill">{{ p.width }}×{{ p.height }}</span>
              <span class="vg-meta-pill">{{ new Date(p.updatedAt).toLocaleDateString() }}</span>
            </div>

            <div class="vg-card-actions">
              <button
                type="button"
                class="vg-card-btn is-primary"
                @click="onLoadProject(p.id)"
              >
                载入工作区
              </button>
              <button
                type="button"
                class="vg-card-btn"
                title="导出为独立 .vidglyph 工程包"
                @click="onExportBundle(p.id, p.name)"
              >
                导出包
              </button>
              <button
                type="button"
                class="vg-card-btn is-danger"
                title="删除工程"
                @click="onDeleteProject(p.id, p.name)"
              >
                删除
              </button>
            </div>
          </article>
        </div>
      </div>

      <!-- Footer -->
      <footer class="vg-modal-foot">
        <span class="vg-foot-meta">
          共 {{ projectStore.projectsList.length }} 个工程
          <template v-if="searchQuery"> · 匹配 {{ filteredProjects.length }} 个</template>
        </span>
        <button v-if="!asPage" type="button" class="vg-btn vg-btn-ghost" @click="emit('close')">
          关闭
        </button>
      </footer>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.vg-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(5, 7, 12, 0.76);
  backdrop-filter: blur(10px);
}

.vg-project-page {
  flex: 1;
  min-height: 0;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.vg-project-shell {
  width: 100%;
  max-width: 820px;
  max-height: 86vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: 16px;
  background: linear-gradient(180deg, #131722 0%, #0d1017 100%);
  border: 1px solid rgba(255, 255, 255, 0.09);
  box-shadow: 0 28px 72px rgba(0, 0, 0, 0.65), inset 0 1px 0 rgba(255, 255, 255, 0.07);
  color: $text-primary;

  &.is-page {
    flex: 1;
    max-width: none;
    max-height: none;
    height: 100%;
    border-radius: 0;
    border: none;
    box-shadow: none;
    background: transparent;

    .vg-modal-head,
    .vg-modal-foot {
      padding-left: 28px;
      padding-right: 28px;
    }

    .vg-action-deck,
    .vg-project-body {
      max-width: 1200px;
      width: 100%;
      margin-left: auto;
      margin-right: auto;
      padding-left: 28px;
      padding-right: 28px;
    }

    .vg-project-grid {
      grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    }
  }
}

.vg-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 22px;
  background: radial-gradient(circle at 0% 0%, rgba(16, 185, 129, 0.1) 0%, transparent 50%), rgba(17, 21, 32, 0.9);
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
}

.vg-head-title-group {
  display: flex;
  align-items: center;
  gap: 12px;
}

.vg-head-icon {
  width: 38px;
  height: 38px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;

  svg {
    width: 19px;
    height: 19px;
  }

  &.is-emerald {
    background: linear-gradient(135deg, rgba(16, 185, 129, 0.22), rgba(56, 189, 248, 0.14));
    border: 1px solid rgba(16, 185, 129, 0.4);
    color: #34d399;
    box-shadow: 0 0 18px rgba(16, 185, 129, 0.14);
  }
}

.vg-head-title {
  font-size: 15px;
  font-weight: 700;
  color: #f8fafc;
}

.vg-head-sub {
  font-size: 11.5px;
  color: #8b97ad;
  margin-top: 2px;
}

.vg-close-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: #8b97ad;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.16s ease;

  svg {
    width: 18px;
    height: 18px;
  }

  &:hover {
    color: #f8fafc;
    background: rgba(255, 255, 255, 0.07);
    border-color: rgba(255, 255, 255, 0.08);
  }
}

.vg-action-deck {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 14px 22px;
  background: rgba(12, 15, 22, 0.72);
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.vg-save-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 280px;
}

.vg-input {
  flex: 1;
  min-width: 0;
  padding: 7px 12px;
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #f1f5f9;
  font-size: 12px;
  outline: none;
  transition: border-color 0.16s ease, box-shadow 0.16s ease;

  &::placeholder {
    color: #64748b;
  }

  &:focus {
    border-color: rgba(16, 185, 129, 0.55);
    box-shadow: 0 0 0 3px rgba(16, 185, 129, 0.12);
  }
}

.vg-search-box {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 7px 11px;
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.08);
  width: 210px;

  svg {
    width: 14px;
    height: 14px;
    color: #64748b;
    flex-shrink: 0;
  }
}

.vg-search-input {
  flex: 1;
  min-width: 0;
  background: transparent;
  border: none;
  color: #e2e8f0;
  font-size: 12px;
  outline: none;

  &::placeholder {
    color: #64748b;
  }
}

.vg-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 14px;
  border-radius: 9px;
  font-size: 12px;
  font-weight: 600;
  border: 1px solid transparent;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.18s ease;

  svg {
    width: 14px;
    height: 14px;
  }

  &:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
}

.vg-btn-emerald {
  background: linear-gradient(180deg, #10b981 0%, #059669 100%);
  border-color: rgba(52, 211, 153, 0.5);
  color: #ffffff;
  box-shadow: 0 4px 14px rgba(16, 185, 129, 0.22);

  &:hover:not(:disabled) {
    filter: brightness(1.08);
  }
}

.vg-btn-ghost {
  background: rgba(255, 255, 255, 0.05);
  border-color: rgba(255, 255, 255, 0.09);
  color: #cbd5e1;

  &:hover {
    background: rgba(255, 255, 255, 0.1);
    color: #ffffff;
  }
}

.vg-project-body {
  flex: 1;
  overflow-y: auto;
  padding: 20px 22px;
  min-height: 280px;
}

.vg-loading-state {
  text-align: center;
  padding: 56px 0;
  font-size: 12px;
  color: #7c879d;
}

.vg-empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 48px 24px;
  border-radius: 14px;
  border: 1px dashed rgba(255, 255, 255, 0.1);
  background: radial-gradient(circle at 50% 40%, rgba(16, 185, 129, 0.06) 0%, transparent 60%);
  text-align: center;
}

.vg-empty-emblem {
  width: 56px;
  height: 56px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;

  svg {
    width: 26px;
    height: 26px;
  }

  &.is-emerald {
    background: rgba(16, 185, 129, 0.12);
    border: 1px solid rgba(16, 185, 129, 0.3);
    color: #34d399;
  }
}

.vg-empty-title {
  font-size: 14px;
  font-weight: 600;
  color: #e2e8f0;
}

.vg-empty-sub {
  font-size: 12px;
  color: #7c879d;
  max-width: 400px;
  line-height: 1.5;
}

.vg-project-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;

  @media (max-width: 680px) {
    grid-template-columns: 1fr;
  }
}

.vg-project-card {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 12px;
  padding: 16px;
  border-radius: 13px;
  background: rgba(22, 26, 38, 0.78);
  border: 1px solid rgba(255, 255, 255, 0.07);
  transition: transform 0.18s ease, border-color 0.18s ease, background 0.18s ease;

  &:hover {
    transform: translateY(-1px);
    background: rgba(26, 31, 45, 0.9);
    border-color: rgba(255, 255, 255, 0.15);
  }

  &.is-current {
    background: linear-gradient(180deg, rgba(16, 185, 129, 0.12) 0%, rgba(22, 26, 38, 0.85) 100%);
    border-color: rgba(16, 185, 129, 0.48);
    box-shadow: 0 0 20px rgba(16, 185, 129, 0.1);
  }
}

.vg-card-top {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.vg-card-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.vg-card-title {
  font-size: 13.5px;
  font-weight: 600;
  color: #f8fafc;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.vg-current-pill {
  flex-shrink: 0;
  font-family: $font-mono;
  font-size: 10px;
  padding: 2px 7px;
  border-radius: 999px;
  background: rgba(16, 185, 129, 0.18);
  border: 1px solid rgba(16, 185, 129, 0.4);
  color: #34d399;
}

.vg-card-path {
  font-family: $font-mono;
  font-size: 11px;
  color: #6b768c;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.vg-meta-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.vg-meta-pill {
  font-family: $font-mono;
  font-size: 10px;
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.07);
  color: #94a3b8;
}

.vg-card-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-top: 8px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.vg-card-btn {
  padding: 5px 10px;
  border-radius: 7px;
  font-size: 11.5px;
  font-weight: 500;
  border: 1px solid rgba(255, 255, 255, 0.09);
  background: rgba(255, 255, 255, 0.04);
  color: #cbd5e1;
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    background: rgba(255, 255, 255, 0.1);
    color: #ffffff;
  }

  &.is-primary {
    flex: 1;
    background: rgba(16, 185, 129, 0.16);
    border-color: rgba(16, 185, 129, 0.4);
    color: #6ee7b7;

    &:hover {
      background: rgba(16, 185, 129, 0.26);
      color: #ffffff;
    }
  }

  &.is-danger {
    color: #fb7185;
    border-color: rgba(244, 63, 94, 0.22);
    background: rgba(244, 63, 94, 0.06);

    &:hover {
      background: rgba(244, 63, 94, 0.18);
      border-color: rgba(244, 63, 94, 0.45);
    }
  }
}

.vg-modal-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 22px;
  background: rgba(10, 12, 18, 0.72);
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.vg-foot-meta {
  font-size: 11.5px;
  font-family: $font-mono;
  color: #7c879d;
}
</style>
