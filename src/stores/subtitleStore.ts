/**
 * @file subtitleStore.ts
 * @description 字幕列表、视频处理进度、模式切换与 ROI 选区全局状态 Store。
 */

import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { OCRItem, NormalizedROI } from '../services';
import { areSubtitlesMergeable } from '../utils/text';

export const useSubtitleStore = defineStore('subtitle', () => {
  // 当前模式: 'local' (离线硬字幕) | 'cloud' (API Key)
  const ocrMode = ref<'local' | 'cloud'>('local');

  // ROI 框选激活显示状态
  const isRoiActive = ref<boolean>(true);
  
  // 提取视频相关属性
  const videoUrl = ref<string>('');
  const videoPath = ref<string>('');
  const videoPoster = ref<string>('');
  const videoFileName = ref<string>('');
  const videoDuration = ref<number>(0);
  const videoWidth = ref<number>(0);
  const videoHeight = ref<number>(0);
  const currentTime = ref<number>(0);

  // 图像选区 ROI (0.0 ~ 1.0 归一化比例)
  const roi = ref<NormalizedROI>({
    x: 0.12,
    y: 0.72,
    width: 0.76,
    height: 0.18,
  });

  // 处理状态
  const isExtracting = ref<boolean>(false);
  const progressPercent = ref<number>(0);

  // 提取字幕列表结果
  const subtitles = ref<OCRItem[]>([]);

  // 选中的字幕 ID
  const selectedSubtitleId = ref<string | null>(null);

  // ─── 撤销 / 重做命令历史栈 (Command Snapshot Stack) ──────────────
  const MAX_HISTORY = 50;
  const undoStack = ref<OCRItem[][]>([]);
  const redoStack = ref<OCRItem[][]>([]);

  function cloneSubtitles(list: OCRItem[]): OCRItem[] {
    return list.map((item) => ({ ...item }));
  }

  function pushHistory() {
    undoStack.value.push(cloneSubtitles(subtitles.value));
    if (undoStack.value.length > MAX_HISTORY) {
      undoStack.value.shift();
    }
    redoStack.value = [];
  }

  const canUndo = computed(() => undoStack.value.length > 0);
  const canRedo = computed(() => redoStack.value.length > 0);

  function undo(): boolean {
    const prev = undoStack.value.pop();
    if (!prev) return false;
    redoStack.value.push(cloneSubtitles(subtitles.value));
    subtitles.value = prev;
    return true;
  }

  function redo(): boolean {
    const next = redoStack.value.pop();
    if (!next) return false;
    undoStack.value.push(cloneSubtitles(subtitles.value));
    subtitles.value = next;
    return true;
  }

  /** 添加新的字幕条目并自动去重/融合（支持模糊相似度与时序融合） */
  function addSubtitles(items: OCRItem[]) {
    for (const item of items) {
      if (!item.text || item.text.trim().length === 0) continue;
      
      const last = subtitles.value[subtitles.value.length - 1];
      if (last && areSubtitlesMergeable(last.text, item.text, last.endTime, item.startTime, 2000, 0.70)) {
        // 自动顺延字幕时间跨度并加权/合并置信度
        last.endTime = Math.max(last.endTime, item.endTime);
        last.confidence = Math.max(last.confidence, item.confidence);
        // 如果新文本更完整且相似度高，采纳较长文本
        if (item.text.trim().length > last.text.trim().length) {
          last.text = item.text.trim();
        }
      } else {
        subtitles.value.push({
          ...item,
          text: item.text.trim(),
        });
      }
    }
  }

  /** 更新某条字幕文本 */
  function updateSubtitleText(id: string, newText: string) {
    const target = subtitles.value.find((s) => s.id === id);
    if (target && target.text !== newText) {
      pushHistory();
      target.text = newText;
    }
  }

  /** 更新某条字幕时间戳（单位：毫秒） */
  function updateSubtitleTiming(id: string, startTimeMs: number, endTimeMs: number, recordHistory = true) {
    const target = subtitles.value.find((s) => s.id === id);
    if (!target) return;
    const nextStart = Math.max(0, Math.round(startTimeMs));
    const nextEnd = Math.max(nextStart + 100, Math.round(endTimeMs));
    if (target.startTime === nextStart && target.endTime === nextEnd) return;
    if (recordHistory) pushHistory();
    target.startTime = nextStart;
    target.endTime = nextEnd;
  }

  /** 删除某条字幕 */
  function removeSubtitle(id: string) {
    if (!subtitles.value.some((s) => s.id === id)) return;
    pushHistory();
    subtitles.value = subtitles.value.filter((s) => s.id !== id);
  }

  /** 清空当前字幕列表 */
  function clearSubtitles() {
    if (subtitles.value.length > 0) {
      pushHistory();
    }
    subtitles.value = [];
    progressPercent.value = 0;
  }

  /** 更新 ROI 选区 */
  function setROI(newRoi: NormalizedROI) {
    roi.value = { ...newRoi };
  }

  const subtitleCount = computed(() => subtitles.value.length);

  const storeObj = {
    ocrMode,
    isRoiActive,
    videoUrl,
    videoPath,
    videoPoster,
    videoFileName,
    videoDuration,
    videoWidth,
    videoHeight,
    currentTime,
    roi,
    isExtracting,
    progressPercent,
    subtitles,
    selectedSubtitleId,
    subtitleCount,
    canUndo,
    canRedo,
    undo,
    redo,
    addSubtitles,
    updateSubtitleText,
    updateSubtitleTiming,
    recordHistorySnapshot: pushHistory,
    removeSubtitle,
    clearSubtitles,
    setROI,
  };

  // 仅开发环境暴露调试句柄，生产构建不再挂载全局对象
  if (import.meta.env.DEV && typeof window !== 'undefined') {
    (window as Window & { __subtitleStore?: typeof storeObj }).__subtitleStore = storeObj;
  }

  return storeObj;
});
