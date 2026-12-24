<script setup lang="ts">
import { reactive } from 'vue'
import { useNotification, type Notification } from '@/composables/useNotification'

const { notifications, remove, pause, resume } = useNotification()
const expandedDetails = reactive<Record<number, boolean>>({})
const copiedId = reactive<Record<number, boolean>>({})

function getIcon(type: Notification['type']) {
  switch (type) {
    case 'success': return 'M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z'
    case 'error': return 'M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z'
    case 'warning': return 'M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z'
    case 'info': return 'M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z'
    default: return ''
  }
}

function toggleDetail(id: number) {
  expandedDetails[id] = !expandedDetails[id]
  if (expandedDetails[id]) pause(id)
}

async function copyDiagnostics(n: Notification) {
  const payload = n.detail ? `${n.message}\n${n.detail}` : n.message
  try {
    await navigator.clipboard.writeText(payload)
    copiedId[n.id] = true
    setTimeout(() => {
      copiedId[n.id] = false
    }, 1500)
  } catch {
    // ignore clipboard failures in restricted webviews
  }
}

function onActionClick(n: Notification) {
  n.action?.onClick()
  remove(n.id)
}
</script>

<template>
  <Teleport to="body">
    <div class="notification-container" role="region" aria-label="通知">
      <TransitionGroup name="notification">
        <div
          v-for="n in notifications"
          :key="n.id"
          :class="['notification', `notification-${n.type}`, { 'is-paused': n.paused }]"
          role="alert"
          :aria-live="n.type === 'error' ? 'assertive' : 'polite'"
          @mouseenter="pause(n.id)"
          @mouseleave="resume(n.id)"
        >
          <div
            v-if="n.duration > 0"
            class="notification-progress"
            :style="{ animationDuration: `${n.duration}ms` }"
          />

          <div class="notification-row">
            <svg class="notification-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path :d="getIcon(n.type)" stroke-linecap="round" stroke-linejoin="round" />
            </svg>

            <div class="notification-content">
              <div class="notification-title-line">
                <span class="notification-message">{{ n.message }}</span>
                <span v-if="n.count > 1" class="notification-count">×{{ n.count }}</span>
              </div>

              <div v-if="n.action || n.detail" class="notification-actions">
                <button
                  v-if="n.action"
                  type="button"
                  class="notification-action-btn"
                  @click="onActionClick(n)"
                >
                  {{ n.action.label }}
                </button>
                <button
                  v-if="n.detail"
                  type="button"
                  class="notification-meta-btn"
                  @click="toggleDetail(n.id)"
                >
                  {{ expandedDetails[n.id] ? '收起详情' : '查看详情' }}
                </button>
                <button
                  v-if="n.type === 'error'"
                  type="button"
                  class="notification-meta-btn"
                  @click="copyDiagnostics(n)"
                >
                  {{ copiedId[n.id] ? '已复制' : '复制错误' }}
                </button>
              </div>

              <pre v-if="n.detail && expandedDetails[n.id]" class="notification-detail">{{ n.detail }}</pre>
            </div>

            <button
              type="button"
              class="notification-close"
              aria-label="关闭通知"
              @click="remove(n.id)"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M6 18L18 6M6 6l12 12" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </button>
          </div>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped lang="scss">
.notification-container {
  position: fixed;
  top: 16px;
  right: 16px;
  z-index: 9999;
  display: flex;
  @include flex-column;
  gap: 10px;
  width: min(390px, calc(100vw - 32px));
  pointer-events: none;
}

.notification {
  position: relative;
  padding: 12px 12px 13px 16px;
  border-radius: 12px;
  background: rgba(20, 24, 35, 0.94);
  backdrop-filter: blur(14px);
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow:
    0 12px 32px rgba(0, 0, 0, 0.45),
    0 0 0 1px rgba(255, 255, 255, 0.04) inset;
  pointer-events: auto;
  font-size: 13px;
  color: var(--text-primary);
  overflow: hidden;

  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    width: 3px;
  }

  &.is-paused .notification-progress {
    animation-play-state: paused;
  }

  &.notification-success {
    &::before { background: $success; }
    .notification-icon { color: $success; }
    .notification-progress { background: linear-gradient(90deg, $success, rgba($success, 0.25)); }
  }

  &.notification-error {
    &::before { background: $error; }
    .notification-icon { color: $error; }
    .notification-progress { background: linear-gradient(90deg, $error, rgba($error, 0.25)); }
  }

  &.notification-warning {
    &::before { background: $warning; }
    .notification-icon { color: $warning; }
    .notification-progress { background: linear-gradient(90deg, $warning, rgba($warning, 0.25)); }
  }

  &.notification-info {
    &::before { background: $info; }
    .notification-icon { color: $info; }
    .notification-progress { background: linear-gradient(90deg, $info, rgba($info, 0.25)); }
  }
}

.notification-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.notification-progress {
  position: absolute;
  bottom: 0;
  left: 0;
  height: 2px;
  width: 100%;
  transform-origin: left;
  animation: progress-shrink linear forwards;
}

@keyframes progress-shrink {
  from { transform: scaleX(1); }
  to { transform: scaleX(0); }
}

.notification-icon {
  flex-shrink: 0;
  width: 18px;
  height: 18px;
  margin-top: 1px;
}

.notification-content {
  flex: 1;
  min-width: 0;
}

.notification-title-line {
  display: flex;
  align-items: flex-start;
  gap: 6px;
}

.notification-message {
  flex: 1;
  word-break: break-word;
  line-height: 1.45;
  color: #f1f5f9;
}

.notification-count {
  flex-shrink: 0;
  padding: 1px 6px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.1);
  font-family: $font-mono;
  font-size: 10px;
  color: #cbd5e1;
}

.notification-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 7px;
}

.notification-action-btn {
  padding: 3px 9px;
  border-radius: 6px;
  background: rgba(56, 189, 248, 0.16);
  border: 1px solid rgba(56, 189, 248, 0.4);
  color: #7dd3fc;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;

  &:hover {
    background: rgba(56, 189, 248, 0.28);
    color: #ffffff;
  }
}

.notification-meta-btn {
  font-size: 11px;
  color: #94a3b8;
  text-decoration: underline;
  text-underline-offset: 2px;
  cursor: pointer;

  &:hover {
    color: #e2e8f0;
  }
}

.notification-detail {
  margin-top: 7px;
  padding: 8px 10px;
  border-radius: 7px;
  background: rgba(9, 11, 16, 0.8);
  border: 1px solid rgba(255, 255, 255, 0.08);
  color: #cbd5e1;
  font-family: $font-mono;
  font-size: 11px;
  line-height: 1.45;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 140px;
  overflow-y: auto;
}

.notification-close {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: transparent;
  border: none;
  color: var(--text-muted);
  cursor: pointer;

  svg {
    width: 14px;
    height: 14px;
  }

  &:hover {
    background: rgba(255, 255, 255, 0.08);
    color: var(--text-primary);
  }
}

.notification-enter-active {
  animation: notification-in var(--motion-normal) var(--ease-out-expo);
}

.notification-leave-active {
  animation: notification-out var(--motion-fast) ease forwards;
}

@keyframes notification-in {
  from {
    opacity: 0;
    transform: translateX(24px) scale(0.96);
  }
  to {
    opacity: 1;
    transform: translateX(0) scale(1);
  }
}

@keyframes notification-out {
  from {
    opacity: 1;
    transform: translateX(0) scale(1);
  }
  to {
    opacity: 0;
    transform: translateX(20px) scale(0.96);
  }
}
</style>
