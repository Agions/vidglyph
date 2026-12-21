<template>
  <div
    v-if="isOpen"
    :class="asPage ? 'flex-1 min-h-0 w-full h-full flex flex-col overflow-hidden select-none' : 'fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm p-4 select-none'"
    @click.self="!asPage && $emit('close')"
  >
    <div
      ref="dialogRef"
      :class="asPage ? 'flex-1 min-h-0 w-full h-full flex flex-col overflow-hidden bg-transparent' : 'nle-modal-dialog w-full max-w-lg overflow-hidden flex flex-col animate-in fade-in zoom-in-95 duration-150'"
      :role="asPage ? undefined : 'dialog'"
      :aria-modal="asPage ? undefined : 'true'"
      aria-labelledby="settings-title"
      tabindex="-1"
    >
      <!-- Header -->
      <header
        :class="asPage
          ? 'flex items-center justify-between px-7 py-4 border-b border-white/[0.07] bg-[#111520]/90 shrink-0'
          : 'nle-modal-header flex items-center justify-between px-6 py-4 shrink-0'"
      >
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-emerald-500/15 border border-emerald-500/35 flex items-center justify-center text-emerald-400 shrink-0">
            <svg class="w-4.5 h-4.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/>
            </svg>
          </div>
          <div>
            <h2 id="settings-title" class="text-sm font-bold text-slate-100">
              全局设置与安全密钥管理
            </h2>
            <p v-if="asPage" class="text-[11px] text-slate-400 mt-0.5">
              配置云端视觉模型凭据、默认光学提取参数与版本更新
            </p>
          </div>
        </div>

        <div v-if="asPage" class="flex items-center gap-2.5">
          <button
            class="px-3.5 py-2 text-xs bg-rose-950/70 hover:bg-rose-900/90 border border-rose-800/70 text-rose-300 rounded-lg transition cursor-pointer"
            @click="onClearCredentials"
          >
            抹除所有密钥
          </button>
          <button
            class="px-4 py-2 text-xs bg-emerald-600 hover:bg-emerald-500 text-white font-semibold rounded-lg shadow-lg shadow-emerald-950/50 transition cursor-pointer"
            @click="onSave"
          >
            保存并应用
          </button>
        </div>

        <button v-else class="text-slate-400 hover:text-white transition cursor-pointer" aria-label="关闭设置" title="关闭设置" @click="$emit('close')">
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
        </button>
      </header>

      <!-- Body -->
      <div :class="asPage ? 'flex-1 min-h-0 overflow-y-auto px-7 py-6 text-xs text-slate-300' : 'p-6 space-y-5 text-xs text-slate-300'">
        <div :class="asPage ? 'max-w-5xl mx-auto grid grid-cols-1 lg:grid-cols-2 gap-5 items-start' : 'space-y-5'">
          <!-- Left Column: Credentials + Updates -->
          <div class="space-y-5">
            <section class="p-5 bg-[#121622]/90 border border-white/[0.07] rounded-2xl space-y-4">
              <div class="flex items-center justify-between border-b border-white/[0.06] pb-3">
                <h3 class="text-xs font-bold text-slate-100">云端 AI 与凭据安全</h3>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-emerald-500/10 text-emerald-300 border border-emerald-500/25">
                  系统钥匙串优先
                </span>
              </div>

              <!-- 云端 API Key -->
              <div class="space-y-1.5">
                <label class="font-semibold text-slate-200 block">云端 API Key (Gemini / OpenAI Vision)</label>
                <input
                  v-model="tempApiKey"
                  type="password"
                  placeholder="输入您的 API Key"
                  class="w-full bg-slate-950/90 border border-slate-800 focus:border-emerald-500 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none transition font-mono"
                />
                <p class="text-[11px] text-slate-500 leading-relaxed">
                  桌面端优先存入操作系统安全钥匙串（Keychain / Credential Manager），不会明文落盘。
                </p>
              </div>

              <!-- Custom Cloud Endpoint -->
              <div class="space-y-1.5">
                <label class="font-semibold text-slate-200 block">云端 API Endpoint URL</label>
                <input
                  v-model="tempEndpoint"
                  type="text"
                  placeholder="https://..."
                  class="w-full bg-slate-950/90 border border-slate-800 focus:border-emerald-500 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none transition font-mono"
                />
              </div>
            </section>

            <!-- 软件版本与自动检查更新 -->
            <section class="p-5 bg-[#121622]/90 border border-white/[0.07] rounded-2xl flex items-center justify-between gap-4">
              <div>
                <span class="font-bold text-slate-100 block">软件版本与更新</span>
                <span class="text-[11px] text-slate-400 font-mono mt-1 block">
                  VidGlyph Desktop v{{ UpdaterService.CURRENT_VERSION }}
                </span>
              </div>
              <button
                :disabled="isCheckingUpdate"
                class="px-3.5 py-2 text-xs bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-slate-200 border border-slate-700 rounded-lg transition flex items-center gap-1.5 cursor-pointer shrink-0"
                @click="onCheckForUpdates"
              >
                <svg class="w-3.5 h-3.5 stroke-current" fill="none" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                </svg>
                <span>{{ isCheckingUpdate ? '检测中...' : '检查更新' }}</span>
              </button>
            </section>
          </div>

          <!-- Right Column: Extraction Parameters -->
          <section class="p-5 bg-[#121622]/90 border border-white/[0.07] rounded-2xl space-y-4">
            <div class="flex items-center justify-between border-b border-white/[0.06] pb-3">
              <h3 class="text-xs font-bold text-slate-100">默认提取参数</h3>
              <button
                class="text-[11px] text-teal-300 hover:text-teal-200 transition cursor-pointer"
                @click="onResetExtractionConfig"
              >
                恢复默认
              </button>
            </div>

            <div class="grid grid-cols-2 gap-3.5">
              <label class="space-y-1.5">
                <span class="text-[11px] text-slate-400 block">识别语言</span>
                <select
                  v-model="configDraft.language"
                  class="w-full bg-slate-950/90 border border-slate-800 focus:border-emerald-500 rounded-lg px-2.5 py-2 text-slate-100 text-xs focus:outline-none"
                >
                  <option v-for="lang in supportedLanguages" :key="lang.value" :value="lang.value">
                    {{ lang.label }}
                  </option>
                </select>
              </label>

              <label class="space-y-1.5">
                <span class="text-[11px] text-slate-400 block">采样间隔（秒）</span>
                <input
                  v-model.number="configDraft.sampleInterval"
                  type="number"
                  :min="MIN_SAMPLE_INTERVAL"
                  :max="MAX_SAMPLE_INTERVAL"
                  step="0.5"
                  class="w-full bg-slate-950/90 border border-slate-800 focus:border-emerald-500 rounded-lg px-2.5 py-2 text-slate-100 text-xs focus:outline-none font-mono"
                />
              </label>

              <label class="space-y-1.5">
                <span class="text-[11px] text-slate-400 block">起始时间（秒）</span>
                <input
                  v-model.number="configDraft.startTime"
                  type="number"
                  min="0"
                  step="1"
                  class="w-full bg-slate-950/90 border border-slate-800 focus:border-emerald-500 rounded-lg px-2.5 py-2 text-slate-100 text-xs focus:outline-none font-mono"
                />
              </label>

              <label class="space-y-1.5">
                <span class="text-[11px] text-slate-400 block">结束时间（留空 = 到片尾）</span>
                <input
                  :value="configDraft.endTime ?? ''"
                  type="number"
                  min="0"
                  step="1"
                  placeholder="到片尾"
                  class="w-full bg-slate-950/90 border border-slate-800 focus:border-emerald-500 rounded-lg px-2.5 py-2 text-slate-100 text-xs focus:outline-none font-mono"
                  @input="onEndTimeInput"
                />
              </label>

              <label class="space-y-2 col-span-2 pt-1">
                <div class="flex items-center justify-between text-[11px] text-slate-400">
                  <span>最低置信度阈值（低于该值的识别结果会被丢弃）</span>
                  <span class="font-mono text-emerald-300 font-semibold">{{ configDraft.minConfidence }}%</span>
                </div>
                <input
                  v-model.number="configDraft.minConfidence"
                  type="range"
                  min="0"
                  max="95"
                  step="5"
                  class="w-full accent-emerald-500"
                />
              </label>
            </div>

            <label class="flex items-center gap-2.5 text-[11px] text-slate-300 pt-1 cursor-pointer">
              <input v-model="configDraft.preprocessDenoise" type="checkbox" class="accent-emerald-500" />
              本地引擎启用帧预处理降噪（提升低对比度字幕识别率，耗时略增）
            </label>

            <p v-if="configErrors.length > 0" class="text-[11px] text-rose-400 pt-1">
              {{ configErrors[0] }}
            </p>
            <p v-else class="text-[11px] text-slate-500 pt-1">
              当前配置合法，保存后对后续提取任务生效。
            </p>
          </section>
        </div>
      </div>

      <!-- Modal-only Footer -->
      <div v-if="!asPage" class="px-6 py-3.5 bg-slate-950 border-t border-slate-800 flex items-center justify-between shrink-0">
        <button
          class="px-3 py-1.5 text-xs bg-rose-950/80 hover:bg-rose-900 border border-rose-800 text-rose-300 rounded-lg transition cursor-pointer"
          @click="onClearCredentials"
        >
          抹除所有密钥
        </button>

        <div class="flex items-center gap-3">
          <button
            class="px-4 py-1.5 text-xs bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg transition cursor-pointer"
            @click="$emit('close')"
          >
            取消
          </button>
          <button
            class="px-4 py-1.5 text-xs bg-emerald-600 hover:bg-emerald-500 text-white font-semibold rounded-lg shadow transition cursor-pointer"
            @click="onSave"
          >
            保存并应用
          </button>
        </div>
      </div>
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
