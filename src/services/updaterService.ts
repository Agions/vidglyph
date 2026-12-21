/**
 * @file updaterService.ts
 * @description 自动更新检测服务（基于 GitHub Releases API 比对最新版本）。
 */

import { logger } from '../utils/logger';

interface GitHubRelease {
  tag_name?: string;
  body?: string;
  published_at?: string;
  html_url?: string;
}

export interface UpdateInfo {
  available: boolean;
  version?: string;
  currentVersion: string;
  notes?: string;
  pubDate?: string;
  releaseUrl?: string;
}

const DEFAULT_RELEASES_URL = 'https://github.com/Agions/VidGlyph/releases/latest';

export class UpdaterService {
  public static readonly CURRENT_VERSION = '0.0.2';

  /** 检查是否有可用的新版本发布 */
  public static async check(): Promise<UpdateInfo> {
    const info: UpdateInfo = {
      available: false,
      currentVersion: this.CURRENT_VERSION,
      releaseUrl: DEFAULT_RELEASES_URL,
    };

    try {
      const response = await fetch('https://api.github.com/repos/Agions/VidGlyph/releases/latest');
      if (response.ok) {
        const data = (await response.json()) as GitHubRelease;
        const latestTag = data.tag_name ? data.tag_name.replace(/^v/, '') : '';
        if (latestTag && this.compareVersions(latestTag, this.CURRENT_VERSION) > 0) {
          info.available = true;
          info.version = latestTag;
          info.notes = data.body || 'VidGlyph · 字映 视频字幕光学解析工坊版本更新。';
          info.pubDate = data.published_at;
          info.releaseUrl = data.html_url || DEFAULT_RELEASES_URL;
        }
      }
    } catch (e) {
      logger.warn('UpdaterService', 'GitHub API 版本检测跳过', e);
    }

    return info;
  }

  /** 打开对应的 GitHub Release 下载页面 */
  public static openReleasePage(info?: UpdateInfo | null): void {
    window.open(info?.releaseUrl || DEFAULT_RELEASES_URL, '_blank', 'noopener,noreferrer');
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
