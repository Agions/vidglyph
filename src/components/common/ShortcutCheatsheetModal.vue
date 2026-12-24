<script setup lang="ts">
import { onUnmounted, watch } from 'vue'

const props = defineProps<{ isOpen: boolean }>()
const emit = defineEmits<{ (event: 'close'): void }>()

const groups = [
  {
    title: '文件与导航',
    items: [
      { keys: ['⌘', 'O'], desc: '导入本地视频' },
      { keys: ['⌘', 'S'], desc: '保存当前工程' },
      { keys: ['⌘', 'E'], desc: '开始 / 停止字幕提取' },
      { keys: ['⌘', '⇧', 'E'], desc: '快速导出字幕' },
      { keys: ['⌘', '1 / 2 / 3 / 4'], desc: '切换 工作台 / 批量 / 工程 / 设置' },
      { keys: ['⌘', ','], desc: '打开设置' },
      { keys: ['⌘', '/'], desc: '打开 / 关闭本快捷键面板' },
    ],
  },
  {
    title: '播放与时间轴',
    items: [
      { keys: ['Space'], desc: '播放 / 暂停预览' },
      { keys: ['J / K / L'], desc: '减速 / 暂停 / 加速播放' },
      { keys: ['← / →'], desc: '后退 / 前进 1 秒（按住 Shift 为 0.1 秒）' },
      { keys: ['拖拽播放头'], desc: '实时 Scrubbing 定位视频帧' },
      { keys: ['拖拽字幕块边缘'], desc: '微调起止时间戳（支持磁吸）' },
    ],
  },
  {
    title: '字幕编辑',
    items: [
      { keys: ['⌘', 'Z'], desc: '撤销上一步编辑' },
      { keys: ['⌘', '⇧', 'Z'], desc: '重做上一步编辑' },
      { keys: ['Esc'], desc: '关闭弹窗 / 取消当前操作' },
    ],
  },
]

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' || ((e.metaKey || e.ctrlKey) && e.key === '/')) {
    e.preventDefault()
    emit('close')
  }
}

watch(
  () => props.isOpen,
  (open) => {
    if (open) window.addEventListener('keydown', onKeydown)
    else window.removeEventListener('keydown', onKeydown)
  },
  { immediate: true },
)

onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <Teleport to="body">
    <Transition name="vg-modal-fade">
      <div v-if="isOpen" class="vg-sc-backdrop" role="dialog" aria-modal="true" aria-label="快捷键速查" @click.self="emit('close')">
        <div class="vg-sc-card" @click.stop>
          <header class="vg-sc-head">
            <div>
              <h2 class="vg-sc-title">快捷键速查</h2>
              <p class="vg-sc-sub">Windows / Linux 请将 ⌘ 替换为 Ctrl</p>
            </div>
            <button type="button" class="vg-sc-close" aria-label="关闭" @click="emit('close')">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </header>

          <div class="vg-sc-body">
            <section v-for="group in groups" :key="group.title" class="vg-sc-group">
              <h3 class="vg-sc-group-title">{{ group.title }}</h3>
              <ul class="vg-sc-list">
                <li v-for="item in group.items" :key="item.desc" class="vg-sc-row">
                  <span class="vg-sc-desc">{{ item.desc }}</span>
                  <span class="vg-sc-keys">
                    <kbd v-for="k in item.keys" :key="k" class="vg-kbd">{{ k }}</kbd>
                  </span>
                </li>
              </ul>
            </section>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style lang="scss" scoped>
.vg-sc-backdrop {
  position: fixed;
  inset: 0;
  z-index: 9000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(5, 7, 12, 0.72);
  backdrop-filter: blur(8px);
}

.vg-sc-card {
  width: 100%;
  max-width: 540px;
  border-radius: 16px;
  background: linear-gradient(180deg, #161a26 0%, #0e1119 100%);
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow: 0 28px 72px rgba(0, 0, 0, 0.65), inset 0 1px 0 rgba(255, 255, 255, 0.07);
  overflow: hidden;
  color: $text-primary;
}

.vg-sc-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
}

.vg-sc-title {
  font-size: 15px;
  font-weight: 700;
  color: #f8fafc;
}

.vg-sc-sub {
  margin-top: 2px;
  font-size: 11px;
  color: #7c879d;
}

.vg-sc-close {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #8b97ad;
  cursor: pointer;

  svg {
    width: 17px;
    height: 17px;
  }

  &:hover {
    background: rgba(255, 255, 255, 0.08);
    color: #ffffff;
  }
}

.vg-sc-body {
  padding: 16px 20px 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-height: 70vh;
  overflow-y: auto;
}

.vg-sc-group-title {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: #38bdf8;
  margin-bottom: 8px;
}

.vg-sc-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.vg-sc-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 7px 10px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.05);
}

.vg-sc-desc {
  font-size: 12.5px;
  color: #cbd5e1;
}

.vg-sc-keys {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.vg-kbd {
  padding: 2px 7px;
  border-radius: 5px;
  background: rgba(255, 255, 255, 0.07);
  border: 1px solid rgba(255, 255, 255, 0.14);
  font-family: $font-mono;
  font-size: 10.5px;
  font-weight: 600;
  color: #e2e8f0;
}
</style>
