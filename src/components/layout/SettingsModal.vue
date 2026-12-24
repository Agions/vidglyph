<template>
  <div
    v-if="isOpen"
    :class="asPage ? 'vg-settings-page' : 'vg-modal-backdrop'"
    @click.self="!asPage && $emit('close')"
  >
    <div
      ref="dialogRef"
      class="vg-settings-shell"
      :class="{ 'is-page': asPage }"
      :role="asPage ? undefined : 'dialog'"
      :aria-modal="asPage ? undefined : 'true'"
      aria-labelledby="settings-title"
      tabindex="-1"
    >
      <!-- Header -->
      <header class="vg-settings-head">
        <div class="vg-head-title-group">
          <div class="vg-head-icon">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/>
            </svg>
          </div>
          <div>
            <h2 id="settings-title" class="vg-head-title">设置</h2>
            <p class="vg-head-sub">管理识别参数、云端 AI 凭据与应用更新</p>
          </div>
        </div>

        <div v-if="asPage" class="vg-head-actions">
          <button
            type="button"
            class="vg-btn vg-btn-danger"
            @click="onClearCredentials"
          >
            清除密钥
          </button>
          <button
            type="button"
            class="vg-btn vg-btn-emerald"
            @click="onSave"
          >
            保存设置
          </button>
        </div>

        <button
          v-else
          type="button"
          class="vg-close-btn"
          aria-label="关闭设置"
          title="关闭设置"
          @click="$emit('close')"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
          </svg>
        </button>
      </header>

      <!-- Body -->
      <div class="vg-settings-body">
        <div class="vg-settings-grid">
          <!-- Left Column: Credentials + Updates -->
          <div class="vg-settings-col">
            <section class="vg-card">
              <div class="vg-card-head">
                <h3 class="vg-card-title">云端 AI 与凭据安全</h3>
                <span class="vg-badge-emerald">系统钥匙串优先</span>
              </div>

              <div class="vg-field">
                <label class="vg-label">云端 API Key (Gemini / OpenAI Vision)</label>
                <input
                  v-model="tempApiKey"
                  type="password"
                  placeholder="输入您的 API Key"
                  class="vg-input is-mono"
                />
                <p class="vg-hint">
                  桌面端优先保存至系统钥匙串（Keychain / 凭据管理器），不会以明文写入磁盘。
                </p>
              </div>

              <div class="vg-field">
                <label class="vg-label">云端 API Endpoint URL</label>
                <input
                  v-model="tempEndpoint"
                  type="text"
                  placeholder="https://..."
                  class="vg-input is-mono"
                />
              </div>
            </section>

            <section class="vg-card vg-version-card">
              <div>
                <h3 class="vg-card-title">软件版本与更新</h3>
                <p class="vg-version-meta">VidGlyph Desktop v{{ UpdaterService.CURRENT_VERSION }}</p>
              </div>
              <button
                type="button"
                :disabled="isCheckingUpdate"
                class="vg-btn vg-btn-secondary"
                @click="onCheckForUpdates"
              >
                <svg class="vg-btn-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                </svg>
                <span>{{ isCheckingUpdate ? '检测中...' : '检查更新' }}</span>
              </button>
            </section>
          </div>

          <!-- Right Column: Extraction Parameters -->
          <div class="vg-settings-col">
            <section class="vg-card">
              <div class="vg-card-head">
                <h3 class="vg-card-title">默认提取参数</h3>
                <button
                  type="button"
                  class="vg-link-btn"
                  @click="onResetExtractionConfig"
                >
                  恢复默认
                </button>
              </div>

              <div class="vg-params-grid">
                <label class="vg-field">
                  <span class="vg-label">识别语言</span>
                  <select v-model="configDraft.language" class="vg-input">
                    <option v-for="lang in supportedLanguages" :key="lang.value" :value="lang.value">
                      {{ lang.label }}
                    </option>
                  </select>
                </label>

                <label class="vg-field">
                  <span class="vg-label">采样间隔（秒）</span>
                  <input
                    v-model.number="configDraft.sampleInterval"
                    type="number"
                    :min="MIN_SAMPLE_INTERVAL"
                    :max="MAX_SAMPLE_INTERVAL"
                    step="0.5"
                    class="vg-input is-mono"
                  />
                </label>

                <label class="vg-field">
                  <span class="vg-label">起始时间（秒）</span>
                  <input
                    v-model.number="configDraft.startTime"
                    type="number"
                    min="0"
                    step="1"
                    class="vg-input is-mono"
                  />
                </label>

                <label class="vg-field">
                  <span class="vg-label">结束时间（留空 = 到片尾）</span>
                  <input
                    :value="configDraft.endTime ?? ''"
                    type="number"
                    min="0"
                    step="1"
                    placeholder="到片尾"
                    class="vg-input is-mono"
                    @input="onEndTimeInput"
                  />
                </label>

                <label class="vg-field is-span-2">
                  <div class="vg-range-head">
                    <span class="vg-label">最低置信度阈值（低于该值的识别结果会被丢弃）</span>
                    <span class="vg-range-val">{{ configDraft.minConfidence }}%</span>
                  </div>
                  <input
                    v-model.number="configDraft.minConfidence"
                    type="range"
                    min="0"
                    max="95"
                    step="5"
                    class="vg-range"
                  />
                </label>
              </div>

              <label class="vg-checkbox-row">
                <input v-model="configDraft.preprocessDenoise" type="checkbox" class="vg-checkbox" />
                <span>本地引擎启用帧预处理降噪（提升低对比度字幕识别率，耗时略增）</span>
              </label>

              <p v-if="configErrors.length > 0" class="vg-status-error">
                {{ configErrors[0] }}
              </p>
              <p v-else class="vg-hint">
                当前配置合法，保存后对后续提取任务生效。
              </p>
            </section>
          </div>
        </div>
      </div>

      <!-- Modal-only Footer -->
      <footer v-if="!asPage" class="vg-settings-foot">
        <button
          type="button"
          class="vg-btn vg-btn-danger"
          @click="onClearCredentials"
        >
          抹除所有密钥
        </button>

        <div class="vg-foot-actions">
          <button
            type="button"
            class="vg-btn vg-btn-secondary"
            @click="$emit('close')"
          >
            取消
          </button>
          <button
            type="button"
            class="vg-btn vg-btn-emerald"
            @click="onSave"
          >
            保存并应用
          </button>
        </div>
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useSecurityStore } from '../../stores';
import { useExtractionSettingsStore } from '../../stores';
import { UpdaterService } from '../../services';
import { useNotification } from '../../composables/useNotification';
import {
  MAX_SAMPLE_INTERVAL,
  MIN_SAMPLE_INTERVAL,
  SUPPORTED_LANGUAGES,
  validateExtractionOptions,
  type ExtractionOptions,
} from '../../core';

const props = defineProps<{ isOpen: boolean; asPage?: boolean }>();
const emit = defineEmits(['close', 'saved', 'updateFound']);

const securityStore = useSecurityStore();
const extractionSettings = useExtractionSettingsStore();

const tempApiKey = ref('');
const tempEndpoint = ref('');
const isCheckingUpdate = ref(false);
const dialogRef = ref<HTMLElement | null>(null);
const notifications = useNotification();

const supportedLanguages = SUPPORTED_LANGUAGES;
const configDraft = ref<ExtractionOptions>({ ...extractionSettings.options });
/** 草稿态校验：用户编辑时即时反馈，未通过则阻止保存 */
const configValidation = computed(() => validateExtractionOptions(configDraft.value, null));
const configErrors = computed(() => configValidation.value.errors);

watch(
  () => props.isOpen,
  (open) => {
    if (open) {
      tempApiKey.value = securityStore.apiKey;
      tempEndpoint.value = securityStore.cloudEndpoint;
      configDraft.value = { ...extractionSettings.options };
      if (!props.asPage) {
        void nextTick(() => dialogRef.value?.focus());
      }
    }
  },
  { immediate: true }
);

/** 结束时间为空表示「直到片尾」，此时写入 null 而非 0 */
function onEndTimeInput(event: Event) {
  const raw = (event.target as HTMLInputElement).value.trim();
  if (raw === '') {
    configDraft.value.endTime = null;
    return;
  }
  const parsed = Number(raw);
  configDraft.value.endTime = Number.isFinite(parsed) ? parsed : null;
}

function onResetExtractionConfig() {
  extractionSettings.reset();
  configDraft.value = { ...extractionSettings.options };
  notifications.info('提取参数已恢复默认值');
}

function onSave() {
  if (!configValidation.value.valid) {
    notifications.error(configErrors.value[0] ?? '提取参数不合法');
    return;
  }
  securityStore.saveApiKey(tempApiKey.value, tempEndpoint.value);
  extractionSettings.replace(configValidation.value.options);
  emit('saved');
  notifications.success('设置已保存');
  if (!props.asPage) {
    emit('close');
  }
}

function onClearCredentials() {
  securityStore.clearCredentials();
  tempApiKey.value = '';
  emit('saved');
  notifications.success('已抹除本地密钥');
}

async function onCheckForUpdates() {
  isCheckingUpdate.value = true;
  try {
    const info = await UpdaterService.check();
    if (info.available) {
      emit('updateFound', info);
      emit('close');
    } else {
      notifications.success(`当前已是最新版本 v${info.currentVersion}`);
    }
  } catch {
    notifications.error('检测版本更新失败，请检查网络连接');
  } finally {
    isCheckingUpdate.value = false;
  }
}

function onKeydown(event: KeyboardEvent) {
  if (!props.asPage && props.isOpen && event.key === 'Escape') emit('close');
}

onMounted(() => document.addEventListener('keydown', onKeydown));
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown));
</script>

<style lang="scss" scoped>
.vg-settings-page {
  flex: 1;
  min-height: 0;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  user-select: none;
}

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
  user-select: none;
}

.vg-settings-shell {
  width: 100%;
  max-width: 780px;
  max-height: 88vh;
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
  }
}

.vg-settings-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 28px;
  background: radial-gradient(circle at 0% 0%, rgba(16, 185, 129, 0.1) 0%, transparent 50%), rgba(17, 21, 32, 0.9);
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
  flex-shrink: 0;
  --wails-draggable: drag;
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
  flex-shrink: 0;
  background: linear-gradient(135deg, rgba(16, 185, 129, 0.22), rgba(56, 189, 248, 0.14));
  border: 1px solid rgba(16, 185, 129, 0.4);
  color: #34d399;
  box-shadow: 0 0 18px rgba(16, 185, 129, 0.14);

  svg {
    width: 19px;
    height: 19px;
  }
}

.vg-head-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: #f8fafc;
}

.vg-head-sub {
  margin: 3px 0 0;
  font-size: 11px;
  color: #94a3b8;
}

.vg-head-actions,
.vg-foot-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  --wails-draggable: no-drag;
}

.vg-close-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: 1px solid transparent;
  color: #94a3b8;
  cursor: pointer;

  svg {
    width: 18px;
    height: 18px;
  }

  &:hover {
    color: #f8fafc;
    background: rgba(255, 255, 255, 0.06);
  }
}

.vg-settings-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 24px 28px;
}

.vg-settings-grid {
  max-width: 1120px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  align-items: start;
}

@media (max-width: 860px) {
  .vg-settings-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

.vg-settings-col {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.vg-card {
  background: rgba(18, 22, 34, 0.92);
  border: 1px solid rgba(255, 255, 255, 0.07);
  border-radius: 14px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  box-shadow: 0 10px 28px rgba(0, 0, 0, 0.28), inset 0 1px 0 rgba(255, 255, 255, 0.04);
}

.vg-version-card {
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
}

.vg-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.vg-card-title {
  margin: 0;
  font-size: 13px;
  font-weight: 700;
  color: #f1f5f9;
}

.vg-badge-emerald {
  font-size: 10px;
  font-weight: 600;
  padding: 3px 9px;
  border-radius: 999px;
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.3);
  color: #6ee7b7;
}

.vg-field {
  display: flex;
  flex-direction: column;
  gap: 6px;

  &.is-span-2 {
    grid-column: span 2;
  }
}

.vg-label {
  font-size: 11px;
  font-weight: 600;
  color: #cbd5e1;
}

.vg-input {
  width: 100%;
  background: rgba(9, 11, 17, 0.9);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 9px;
  padding: 9px 12px;
  font-size: 12px;
  color: #f8fafc;
  outline: none;
  transition: border-color 0.15s ease;

  &.is-mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  }

  &:focus {
    border-color: #10b981;
  }
}

.vg-hint {
  margin: 0;
  font-size: 11px;
  line-height: 1.5;
  color: #64748b;
}

.vg-version-meta {
  margin: 4px 0 0;
  font-size: 11px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: #94a3b8;
}

.vg-params-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.vg-range-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.vg-range-val {
  font-size: 12px;
  font-weight: 700;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: #34d399;
}

.vg-range {
  width: 100%;
  accent-color: #10b981;
  cursor: pointer;
}

.vg-checkbox-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  color: #cbd5e1;
  cursor: pointer;
}

.vg-checkbox {
  accent-color: #10b981;
  cursor: pointer;
}

.vg-status-error {
  margin: 0;
  font-size: 11px;
  color: #fb7185;
}

.vg-link-btn {
  background: transparent;
  border: none;
  font-size: 11px;
  color: #2dd4bf;
  cursor: pointer;
  padding: 0;

  &:hover {
    color: #5eead4;
  }
}

.vg-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  border-radius: 9px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
  border: 1px solid transparent;

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
}

.vg-btn-icon {
  width: 14px;
  height: 14px;
}

.vg-btn-emerald {
  background: #059669;
  color: #ffffff;
  box-shadow: 0 4px 14px rgba(5, 150, 105, 0.3);

  &:hover:not(:disabled) {
    background: #10b981;
  }
}

.vg-btn-secondary {
  background: rgba(30, 41, 59, 0.85);
  border-color: rgba(255, 255, 255, 0.1);
  color: #e2e8f0;

  &:hover:not(:disabled) {
    background: rgba(51, 65, 85, 0.9);
  }
}

.vg-btn-danger {
  background: rgba(136, 19, 55, 0.55);
  border-color: rgba(244, 63, 94, 0.35);
  color: #fda4af;

  &:hover:not(:disabled) {
    background: rgba(159, 18, 57, 0.75);
  }
}

.vg-settings-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 24px;
  background: rgba(10, 12, 18, 0.95);
  border-top: 1px solid rgba(255, 255, 255, 0.07);
  flex-shrink: 0;
}
</style>
