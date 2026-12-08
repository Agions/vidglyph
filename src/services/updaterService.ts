/**
 * @file updaterService.ts
 * @description 自动更新检测服务（基于 GitHub Releases API 比对最新版本）。
 */

import { logger } from '../utils/logger';

export interface DownloadEvent {
  event: 'Started' | 'Progress' | 'Finished';
  data?: { contentLength?: number; chunkLength?: number };
}

export interface UpdateHandle {
  downloadAndInstall(onEvent?: (event: DownloadEvent) => void): Promise<void>;
}

interface GitHubRelease {
  tag_name?: string;
  body?: string;
  published_at?: string;
}

export interface UpdateInfo {
  available: boolean;
  version?: string;
  currentVersion: string;
  notes?: string;
  pubDate?: string;
  rawUpdateObj?: UpdateHandle;
}

export class UpdaterService {
  public static readonly CURRENT_VERSION = '0.0.1';

  /** 检查是否有可用的新版本发布 */
  public static async check(): Promise<UpdateInfo> {
    const info: UpdateInfo = {
      available: false,
      currentVersion: this.CURRENT_VERSION,
    };

    // 通过 GitHub Releases API 检查最新版本
    try {
      const response = await fetch('https://api.github.com/repos/Agions/VidGlyph/releases/latest');
      if (response.ok) {
        const data = await response.json() as GitHubRelease;
        const latestTag = data.tag_name ? data.tag_name.replace(/^v/, '') : '';
        if (latestTag && this.compareVersions(latestTag, this.CURRENT_VERSION) > 0) {
          info.available = true;
          info.version = latestTag;
          info.notes = data.body || 'VidGlyph · 字映 视频字幕光学解析工坊版本更新。';
          info.pubDate = data.published_at;
        }
      }
    } catch (e) {
      logger.warn('UpdaterService', 'GitHub API 版本检测跳过', e);
    }

    return info;
  }

  /** 执行自动下载安装并重启应用 */
  public static async installUpdate(
    updateObj: UpdateHandle | undefined,
    onProgress?: (downloaded: number, total: number) => void
  ): Promise<boolean> {
    if (updateObj && typeof updateObj.downloadAndInstall === 'function') {
      try {
        let downloaded = 0;
        let total = 0;
        await updateObj.downloadAndInstall((event: DownloadEvent) => {
          if (event.event === 'Started') {
            total = event.data?.contentLength || 0;
          } else if (event.event === 'Progress') {
            downloaded += event.data?.chunkLength || 0;
            onProgress?.(downloaded, total);
          }
        });
        return true;
      } catch (err) {
        logger.error('UpdaterService', 'Tauri 自动更新下载安装失败', err);
        throw err;
      }
    } else {
      // 网页模式直接跳转 GitHub Release 最新下载页面
      window.open('https://github.com/Agions/VidGlyph/releases/latest', '_blank');
      return false;
    }
  }

  /** 比较语义化版本号 (e.g. "0.0.2" vs "0.0.1") */
  private static compareVersions(v1: string, v2: string): number {
    const parts1 = v1.split('.').map(Number);
    const parts2 = v2.split('.').map(Number);
    const maxLen = Math.max(parts1.length, parts2.length);

    for (let i = 0; i < maxLen; i++) {
      const p1 = parts1[i] || 0;
      const p2 = parts2[i] || 0;
      if (p1 > p2) return 1;
      if (p1 < p2) return -1;
    }
    return 0;
  }
}
