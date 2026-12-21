<script setup lang="ts">
import { computed, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { NativeBridge } from '@/services'
import { useBatchStore } from '@/stores'
import { useNotification } from '@/composables/useNotification'

const props = defineProps<{
  isOpen: boolean
  asPage?: boolean
}>()

const emit = defineEmits<{
  (event: 'close'): void
}>()

const notifications = useNotification()
const batchStore = useBatchStore()
const {
  queue: batchQueue,
  isRunning: isRunningBatch,
  selectedLanguage,
  sampleInterval,
} = storeToRefs(batchStore)

const completedCount = computed(() => batchQueue.value.filter((i) => i.status === 'completed').length)
const processingCount = computed(() => batchQueue.value.filter((i) => i.status === 'processing').length)
const totalSubtitles = computed(() => batchQueue.value.reduce((acc, i) => acc + (i.subtitlesCount || 0), 0))

async function onAddVideos() {
  const selected = await NativeBridge.openVideoFileDialog()
  if (!selected) return

  if (!batchStore.addItem(selected)) {
    notifications.warn('该视频已在批量队列中')
  }
}

function onRemoveItem(id: string) {
  if (!batchStore.removeItem(id)) {
    notifications.warn('批量任务执行中，无法移除')
  }
}

function onClearQueue() {
  batchStore.clearQueue()
}

function startBatchProcessing() {
  void batchStore.startBatch(notifications)
}

function cancelBatchProcessing() {
  batchStore.cancelBatch()
}

function onBackdropClick(e: MouseEvent) {
  if (!props.asPage && e.target === e.currentTarget && !isRunningBatch.value) {
    emit('close')
  }
}

watch(
  () => props.isOpen,
  (val) => {
    if (val) {
      void batchStore.loadPersistedQueue()
    }
  },
  { immediate: true },
)
</script>

<template>
  <div
    v-if="isOpen"
    :class="asPage ? 'vg-batch-page' : 'vg-modal-backdrop'"
    :role="asPage ? undefined : 'dialog'"
    :aria-modal="asPage ? undefined : 'true'"
    aria-labelledby="batch-modal-title"
    @click="onBackdropClick"
  >
    <div class="vg-batch-shell" :class="{ 'is-page': asPage }" @click.stop>
      <!-- Header -->
      <header class="vg-modal-head">
        <div class="vg-head-title-group">
          <div class="vg-head-icon is-sky">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
            </svg>
          </div>
          <div>
            <h2 id="batch-modal-title" class="vg-head-title">批量视频生产线</h2>
            <p class="vg-head-sub">多视频队列硬件加速调度 · 无人值守硬字幕流式提取</p>
          </div>
        </div>

        <button
          v-if="!asPage"
          type="button"
          :disabled="isRunningBatch"
          class="vg-close-btn"
          title="关闭"
          @click="emit('close')"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </header>

      <!-- KPI Metrics Strip -->
      <div class="vg-kpi-grid">
        <div class="vg-kpi-card">
          <span class="vg-kpi-label">队列视频</span>
          <span class="vg-kpi-value">{{ batchQueue.length }}</span>
        </div>
        <div class="vg-kpi-card">
          <span class="vg-kpi-label">提取中</span>
          <span class="vg-kpi-value is-sky">{{ processingCount }}</span>
        </div>
        <div class="vg-kpi-card">
          <span class="vg-kpi-label">已完成</span>
          <span class="vg-kpi-value is-emerald">{{ completedCount }}</span>
        </div>
        <div class="vg-kpi-card">
          <span class="vg-kpi-label">累计字幕条数</span>
          <span class="vg-kpi-value is-indigo">{{ totalSubtitles }}</span>
        </div>
      </div>

      <!-- Controls Bar -->
      <div class="vg-toolbar">
        <div class="vg-toolbar-left">
          <button
            type="button"
            :disabled="isRunningBatch"
            class="vg-btn vg-btn-sky"
            @click="onAddVideos"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
            </svg>
            <span>添加视频</span>
          </button>

          <div class="vg-control-pill">
            <span class="vg-control-label">采样</span>
            <select
              v-model.number="sampleInterval"
              :disabled="isRunningBatch"
              class="vg-select"
            >
              <option :value="0.5">0.5s 精细</option>
              <option :value="1.0">1.0s 标准</option>
              <option :value="2.0">2.0s 极速</option>
            </select>
          </div>

          <div class="vg-control-pill">
            <span class="vg-control-label">语言</span>
            <select
              v-model="selectedLanguage"
              :disabled="isRunningBatch"
              class="vg-select"
            >
              <option value="ch">中英混排</option>
              <option value="en">English</option>
              <option value="ja">日本語</option>
            </select>
          </div>
        </div>

        <div class="vg-toolbar-right">
          <button
            type="button"
            :disabled="isRunningBatch || batchQueue.length === 0"
            class="vg-btn vg-btn-ghost"
            @click="onClearQueue"
          >
            清空队列
          </button>

          <button
            v-if="!isRunningBatch"
            type="button"
            :disabled="batchQueue.length === 0"
            class="vg-btn vg-btn-emerald"
            @click="startBatchProcessing"
          >
            <svg viewBox="0 0 24 24" fill="currentColor">
              <path d="M8 5v14l11-7z" />
            </svg>
            <span>启动流水线 ({{ batchQueue.length }})</span>
          </button>
          <button
            v-else
            type="button"
            class="vg-btn vg-btn-rose"
            @click="cancelBatchProcessing"
          >
            <span>停止流水线</span>
          </button>
        </div>
      </div>

      <!-- Queue List Body -->
      <div class="vg-queue-body">
        <div v-if="batchQueue.length === 0" class="vg-empty-state">
          <div class="vg-empty-emblem is-sky">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.6" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
            </svg>
          </div>
          <p class="vg-empty-title">批量作业队列为空</p>
          <p class="vg-empty-sub">添加多个本地视频文件，Go 原生管道将自动排队完成硬字幕光学提取</p>
          <button type="button" class="vg-btn vg-btn-sky" @click="onAddVideos">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
            </svg>
            <span>选择视频加入队列</span>
          </button>
        </div>

        <div
          v-for="(item, idx) in batchQueue"
          :key="item.id"
          class="vg-task-card"
          :class="`is-${item.status}`"
        >
          <div class="vg-task-top">
            <div class="vg-task-info">
              <div class="vg-task-title-row">
                <span class="vg-task-index">#{{ String(idx + 1).padStart(2, '0') }}</span>
                <span class="vg-task-name">{{ item.name }}</span>
                <span class="vg-status-badge" :class="`is-${item.status}`">
                  <span class="vg-status-dot"></span>
                  {{
                    item.status === 'completed'
                      ? '已完成'
                      : item.status === 'processing'
                        ? '提取中'
                        : item.status === 'failed'
                          ? '失败'
                          : '排队中'
                  }}
                </span>
              </div>
              <p class="vg-task-path" :title="item.path">{{ item.path }}</p>
            </div>

            <div class="vg-task-actions">
              <span v-if="item.subtitlesCount > 0" class="vg-sub-count">
                {{ item.subtitlesCount }} 条字幕
              </span>
              <span class="vg-pct-label">{{ Math.round(item.progress) }}%</span>
              <button
                v-if="!isRunningBatch"
                type="button"
                class="vg-icon-del"
                title="移出队列"
                @click="onRemoveItem(item.id)"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          </div>

          <div class="vg-progress-track">
            <div
              class="vg-progress-fill"
              :class="`is-${item.status}`"
              :style="{ width: `${Math.min(100, Math.max(0, item.progress))}%` }"
            ></div>
          </div>
        </div>
      </div>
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

.vg-batch-page {
  flex: 1;
  min-height: 0;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.vg-batch-shell {
  width: 100%;
  max-width: 840px;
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

    .vg-modal-head {
      padding: 16px 28px;
    }

    .vg-kpi-grid,
    .vg-toolbar,
    .vg-queue-body {
      max-width: 1200px;
      width: 100%;
      margin-left: auto;
      margin-right: auto;
      padding-left: 28px;
      padding-right: 28px;
    }
  }
}

.vg-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 22px;
  background: radial-gradient(circle at 0% 0%, rgba(56, 189, 248, 0.1) 0%, transparent 50%), rgba(17, 21, 32, 0.9);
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

  &.is-sky {
    background: linear-gradient(135deg, rgba(56, 189, 248, 0.2), rgba(129, 140, 248, 0.16));
    border: 1px solid rgba(56, 189, 248, 0.38);
    color: #38bdf8;
    box-shadow: 0 0 18px rgba(56, 189, 248, 0.14);
  }
}

.vg-head-title {
  font-size: 15px;
  font-weight: 700;
  color: #f8fafc;
  letter-spacing: 0.01em;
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

  &:hover:not(:disabled) {
    color: #f8fafc;
    background: rgba(255, 255, 255, 0.07);
    border-color: rgba(255, 255, 255, 0.08);
  }

  &:disabled {
    opacity: 0.35;
    cursor: not-allowed;
  }
}

.vg-kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  padding: 14px 22px;
  background: rgba(10, 12, 18, 0.55);
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.vg-kpi-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 14px;
  border-radius: 10px;
  background: rgba(22, 26, 38, 0.65);
  border: 1px solid rgba(255, 255, 255, 0.06);
}

.vg-kpi-label {
  font-size: 11px;
  color: #7c879d;
}

.vg-kpi-value {
  font-family: $font-mono;
  font-size: 18px;
  font-weight: 700;
  color: #f1f5f9;

  &.is-sky { color: #38bdf8; }
  &.is-emerald { color: #34d399; }
  &.is-indigo { color: #a5b4fc; }
}

.vg-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 22px;
  background: rgba(15, 18, 27, 0.85);
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.vg-toolbar-left,
.vg-toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.vg-control-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.vg-control-label {
  font-size: 11px;
  color: #7c879d;
}

.vg-select {
  background: transparent;
  border: none;
  color: #e2e8f0;
  font-size: 12px;
  font-family: $font-mono;
  outline: none;
  cursor: pointer;

  option {
    background: #131722;
    color: #e2e8f0;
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

.vg-btn-sky {
  background: linear-gradient(180deg, rgba(56, 189, 248, 0.22) 0%, rgba(14, 165, 233, 0.16) 100%);
  border-color: rgba(56, 189, 248, 0.45);
  color: #e0f2fe;

  &:hover:not(:disabled) {
    background: linear-gradient(180deg, rgba(56, 189, 248, 0.32) 0%, rgba(14, 165, 233, 0.24) 100%);
    box-shadow: 0 0 18px rgba(56, 189, 248, 0.2);
  }
}

.vg-btn-emerald {
  background: linear-gradient(180deg, #10b981 0%, #059669 100%);
  border-color: rgba(52, 211, 153, 0.5);
  color: #ffffff;
  box-shadow: 0 4px 14px rgba(16, 185, 129, 0.25);

  &:hover:not(:disabled) {
    filter: brightness(1.08);
    box-shadow: 0 6px 20px rgba(16, 185, 129, 0.35);
  }
}

.vg-btn-rose {
  background: linear-gradient(180deg, #f43f5e 0%, #e11d48 100%);
  border-color: rgba(251, 113, 133, 0.5);
  color: #ffffff;
}

.vg-btn-ghost {
  background: rgba(255, 255, 255, 0.04);
  border-color: rgba(255, 255, 255, 0.08);
  color: #94a3b8;

  &:hover:not(:disabled) {
    color: #f8fafc;
    background: rgba(255, 255, 255, 0.08);
  }
}

.vg-queue-body {
  flex: 1;
  overflow-y: auto;
  padding: 20px 22px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 280px;
}

.vg-empty-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 44px 24px;
  border-radius: 14px;
  border: 1px dashed rgba(255, 255, 255, 0.1);
  background: radial-gradient(circle at 50% 40%, rgba(56, 189, 248, 0.06) 0%, transparent 60%);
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

  &.is-sky {
    background: rgba(56, 189, 248, 0.12);
    border: 1px solid rgba(56, 189, 248, 0.28);
    color: #38bdf8;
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
  margin-bottom: 4px;
}

.vg-task-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  border-radius: 12px;
  background: rgba(22, 26, 38, 0.78);
  border: 1px solid rgba(255, 255, 255, 0.07);
  transition: border-color 0.18s ease, background 0.18s ease;

  &:hover {
    border-color: rgba(255, 255, 255, 0.14);
    background: rgba(27, 32, 46, 0.88);
  }

  &.is-processing {
    border-color: rgba(56, 189, 248, 0.45);
    box-shadow: 0 0 18px rgba(56, 189, 248, 0.08);
  }

  &.is-completed {
    border-color: rgba(16, 185, 129, 0.32);
  }
}

.vg-task-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.vg-task-info {
  min-width: 0;
  flex: 1;
}

.vg-task-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.vg-task-index {
  font-family: $font-mono;
  font-size: 11px;
  color: #64748b;
}

.vg-task-name {
  font-size: 13px;
  font-weight: 600;
  color: #f1f5f9;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.vg-status-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 10px;
  font-family: $font-mono;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #94a3b8;
  background: rgba(255, 255, 255, 0.04);

  .vg-status-dot {
    width: 6px;
    height: 6px;
    border-radius: 999px;
    background: currentColor;
  }

  &.is-processing {
    color: #38bdf8;
    background: rgba(56, 189, 248, 0.14);
    border-color: rgba(56, 189, 248, 0.35);
  }

  &.is-completed {
    color: #34d399;
    background: rgba(16, 185, 129, 0.14);
    border-color: rgba(16, 185, 129, 0.35);
  }

  &.is-failed {
    color: #fb7185;
    background: rgba(244, 63, 94, 0.14);
    border-color: rgba(244, 63, 94, 0.35);
  }
}

.vg-task-path {
  font-family: $font-mono;
  font-size: 11px;
  color: #64748b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 4px;
}

.vg-task-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.vg-sub-count {
  font-family: $font-mono;
  font-size: 11px;
  color: #34d399;
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(16, 185, 129, 0.12);
}

.vg-pct-label {
  font-family: $font-mono;
  font-size: 11px;
  color: #94a3b8;
  min-width: 34px;
  text-align: right;
}

.vg-icon-del {
  width: 26px;
  height: 26px;
  border-radius: 7px;
  border: none;
  background: transparent;
  color: #64748b;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;

  svg {
    width: 14px;
    height: 14px;
  }

  &:hover {
    color: #fb7185;
    background: rgba(244, 63, 94, 0.12);
  }
}

.vg-progress-track {
  width: 100%;
  height: 5px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.06);
  overflow: hidden;
}

.vg-progress-fill {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #38bdf8, #818cf8);
  transition: width 0.25s ease;

  &.is-completed {
    background: linear-gradient(90deg, #10b981, #34d399);
  }

  &.is-failed {
    background: #f43f5e;
  }
}
</style>
