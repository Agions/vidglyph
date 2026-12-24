<script setup lang="ts">
export type NavSection = 'workspace' | 'batch' | 'projects' | 'settings'

defineProps<{
  activeSection: NavSection
}>()

const emit = defineEmits<{
  (event: 'select', section: NavSection): void
  (event: 'openShortcuts'): void
}>()
</script>

<template>
  <aside
    class="nle-nav-rail"
    aria-label="主功能导航"
  >
    <!-- Brand Mark -->
    <div class="nle-nav-brand" title="VidGlyph · 字映">
      <div class="nle-logo-shell">
        <img src="/logo.svg" alt="VidGlyph" class="nle-logo-img" />
      </div>
      <span class="nle-brand-label">字映</span>
    </div>

    <!-- Primary Nav Items -->
    <nav class="nle-nav-group" aria-label="工作区视图">
      <button
        type="button"
        class="nle-nav-item"
        :class="{ 'is-active': activeSection === 'workspace' }"
        :aria-current="activeSection === 'workspace' ? 'page' : undefined"
        title="字幕提取与校对工作台 (⌘1)"
        @click="emit('select', 'workspace')"
      >
        <svg class="nle-nav-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.75" d="M4 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM14 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1V5zM4 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1v-4zM14 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1v-4z" />
        </svg>
        <span class="nle-nav-text">工作台</span>
      </button>

      <button
        type="button"
        class="nle-nav-item"
        :class="{ 'is-active': activeSection === 'batch' }"
        title="批量处理队列 (⌘2)"
        @click="emit('select', 'batch')"
      >
        <svg class="nle-nav-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.75" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
        </svg>
        <span class="nle-nav-text">批量</span>
      </button>

      <button
        type="button"
        class="nle-nav-item"
        :class="{ 'is-active': activeSection === 'projects' }"
        title="本地工程管理 (⌘3)"
        @click="emit('select', 'projects')"
      >
        <svg class="nle-nav-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.75" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
        </svg>
        <span class="nle-nav-text">工程</span>
      </button>
    </nav>

    <!-- Bottom Utility Nav -->
    <div class="nle-nav-footer">
      <button
        type="button"
        class="nle-nav-item"
        title="快捷键速查 (⌘/)"
        @click="emit('openShortcuts')"
      >
        <svg class="nle-nav-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.75" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <span class="nle-nav-text">快捷键</span>
      </button>

      <button
        type="button"
        class="nle-nav-item"
        :class="{ 'is-active': activeSection === 'settings' }"
        title="设置与密钥管理 (⌘,)"
        @click="emit('select', 'settings')"
      >
        <svg class="nle-nav-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.75" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" />
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.75" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
        </svg>
        <span class="nle-nav-text">设置</span>
      </button>
    </div>
  </aside>
</template>

<style lang="scss" scoped>
.nle-nav-rail {
  width: 78px;
  flex-shrink: 0;
  height: 100%;
  background: linear-gradient(180deg, #0c0e15 0%, #090b10 100%);
  border-right: 1px solid rgba(255, 255, 255, 0.06);
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 40px 8px 14px;
  gap: 18px;
  user-select: none;
  z-index: 45;
  --wails-draggable: drag;
}

.nle-nav-brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding-bottom: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
  width: 100%;
}

.nle-logo-shell {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.2s ease, filter 0.2s ease;

  &:hover {
    transform: translateY(-1px) scale(1.03);
    filter: drop-shadow(0 4px 12px rgba(56, 189, 248, 0.35));
  }
}

.nle-logo-img {
  width: 40px;
  height: 40px;
  display: block;
}

.nle-brand-label {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.12em;
  color: #cbd5e1;
}

.nle-nav-group {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  width: 100%;
  flex: 1;
}

.nle-nav-footer {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  padding-top: 10px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.nle-nav-item {
  position: relative;
  width: 52px;
  padding: 9px 4px;
  border-radius: 10px;
  border: 1px solid transparent;
  background: transparent;
  color: $text-muted;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 5px;
  cursor: pointer;
  --wails-draggable: no-drag;
  transition: all 0.18s cubic-bezier(0.2, 0.8, 0.2, 1);

  &:hover {
    color: $text-primary;
    background: rgba(255, 255, 255, 0.05);
    border-color: rgba(255, 255, 255, 0.06);
  }

  &.is-active {
    color: #38bdf8;
    background: linear-gradient(180deg, rgba(56, 189, 248, 0.16) 0%, rgba(56, 189, 248, 0.08) 100%);
    border-color: rgba(56, 189, 248, 0.34);
    box-shadow: 0 4px 14px rgba(56, 189, 248, 0.12), inset 0 1px 0 rgba(255, 255, 255, 0.08);

    &::before {
      content: '';
      position: absolute;
      left: -8px;
      top: 10px;
      bottom: 10px;
      width: 3px;
      border-radius: 0 4px 4px 0;
      background: linear-gradient(180deg, #38bdf8, #818cf8);
      box-shadow: 0 0 8px rgba(56, 189, 248, 0.65);
    }
  }
}

.nle-nav-icon {
  width: 18px;
  height: 18px;
}

.nle-nav-text {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.02em;
  line-height: 1;
}
</style>
