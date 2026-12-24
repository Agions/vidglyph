<script setup lang="ts">
import { nextTick, onUnmounted, ref, watch } from 'vue'
import { useConfirm } from '@/composables/useConfirm'

const { state, accept, cancel } = useConfirm()
const confirmBtnRef = ref<HTMLButtonElement | null>(null)

function onKeydown(e: KeyboardEvent) {
  if (!state.value.isOpen) return
  if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    cancel()
  } else if (e.key === 'Enter' && (e.target === confirmBtnRef.value || e.target === document.body)) {
    e.preventDefault()
    e.stopPropagation()
    accept()
  }
}

watch(
  () => state.value.isOpen,
  async (open) => {
    if (open) {
      window.addEventListener('keydown', onKeydown, true)
      await nextTick()
      confirmBtnRef.value?.focus()
    } else {
      window.removeEventListener('keydown', onKeydown, true)
    }
  },
)

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown, true)
})
</script>

<template>
  <Teleport to="body">
    <Transition name="vg-confirm">
      <div
        v-if="state.isOpen"
        class="vg-confirm-backdrop"
        role="alertdialog"
        aria-modal="true"
        :aria-labelledby="'vg-confirm-title'"
        :aria-describedby="'vg-confirm-desc'"
        @click.self="cancel"
      >
        <div class="vg-confirm-card" @click.stop>
          <div class="vg-confirm-header">
            <div class="vg-confirm-icon" :class="`is-${state.variant || 'default'}`">
              <svg v-if="state.variant === 'danger'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
              <svg v-else-if="state.variant === 'warning'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <div class="vg-confirm-copy">
              <h3 id="vg-confirm-title" class="vg-confirm-title">{{ state.title }}</h3>
              <p id="vg-confirm-desc" class="vg-confirm-message">{{ state.message }}</p>
            </div>
          </div>

          <div class="vg-confirm-actions">
            <button
              type="button"
              class="vg-confirm-btn is-cancel"
              @click="cancel"
            >
              {{ state.cancelText || '取消' }}
            </button>
            <button
              ref="confirmBtnRef"
              type="button"
              class="vg-confirm-btn"
              :class="`is-${state.variant || 'default'}`"
              @click="accept"
            >
              {{ state.confirmText || '确定' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style lang="scss" scoped>
.vg-confirm-backdrop {
  position: fixed;
  inset: 0;
  z-index: 9500;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(5, 7, 12, 0.72);
  backdrop-filter: blur(8px);
}

.vg-confirm-card {
  width: 100%;
  max-width: 420px;
  padding: 20px 22px 18px;
  border-radius: 14px;
  background: linear-gradient(180deg, #171b28 0%, #10131d 100%);
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.65), inset 0 1px 0 rgba(255, 255, 255, 0.08);
  color: $text-primary;
}

.vg-confirm-header {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.vg-confirm-icon {
  flex-shrink: 0;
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

  &.is-default {
    background: rgba(56, 189, 248, 0.14);
    border: 1px solid rgba(56, 189, 248, 0.35);
    color: #38bdf8;
  }

  &.is-warning {
    background: rgba(245, 158, 11, 0.14);
    border: 1px solid rgba(245, 158, 11, 0.35);
    color: #fbbf24;
  }

  &.is-danger {
    background: rgba(244, 63, 94, 0.14);
    border: 1px solid rgba(244, 63, 94, 0.38);
    color: #fb7185;
  }
}

.vg-confirm-copy {
  flex: 1;
  min-width: 0;
}

.vg-confirm-title {
  font-size: 14.5px;
  font-weight: 700;
  color: #f8fafc;
  line-height: 1.35;
}

.vg-confirm-message {
  margin-top: 6px;
  font-size: 12.5px;
  color: #9aa5b8;
  line-height: 1.55;
  word-break: break-word;
}

.vg-confirm-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 20px;
}

.vg-confirm-btn {
  padding: 7px 16px;
  border-radius: 8px;
  font-size: 12.5px;
  font-weight: 600;
  border: 1px solid transparent;
  cursor: pointer;
  transition: transform var(--motion-instant) ease, background var(--motion-fast) ease, border-color var(--motion-fast) ease;

  &:active {
    transform: scale(0.97);
  }

  &.is-cancel {
    background: rgba(255, 255, 255, 0.05);
    border-color: rgba(255, 255, 255, 0.1);
    color: #cbd5e1;

    &:hover {
      background: rgba(255, 255, 255, 0.1);
      color: #ffffff;
    }
  }

  &.is-default {
    background: linear-gradient(180deg, #0ea5e9 0%, #0284c7 100%);
    border-color: rgba(56, 189, 248, 0.45);
    color: #ffffff;

    &:hover {
      filter: brightness(1.08);
    }
  }

  &.is-warning {
    background: linear-gradient(180deg, #f59e0b 0%, #d97706 100%);
    border-color: rgba(251, 191, 36, 0.45);
    color: #0b0e15;

    &:hover {
      filter: brightness(1.08);
    }
  }

  &.is-danger {
    background: linear-gradient(180deg, #f43f5e 0%, #e11d48 100%);
    border-color: rgba(251, 113, 133, 0.5);
    color: #ffffff;

    &:hover {
      filter: brightness(1.08);
    }
  }
}

.vg-confirm-enter-active {
  transition: opacity var(--motion-normal) var(--ease-out-expo);

  .vg-confirm-card {
    transition: transform var(--motion-normal) var(--ease-spring), opacity var(--motion-normal) var(--ease-out-expo);
  }
}

.vg-confirm-leave-active {
  transition: opacity var(--motion-fast) ease;

  .vg-confirm-card {
    transition: transform var(--motion-fast) ease, opacity var(--motion-fast) ease;
  }
}

.vg-confirm-enter-from,
.vg-confirm-leave-to {
  opacity: 0;

  .vg-confirm-card {
    opacity: 0;
    transform: scale(0.95) translateY(6px);
  }
}
</style>
